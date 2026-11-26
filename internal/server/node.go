// Package server wires one replica together: store, HLC, protocol, peer
// connections (optionally through emulated links), gRPC services, and an admin
// HTTP endpoint used by the experiment runner.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/buffer"
	"github.com/adhikareeprayush/kv-store/internal/hlc"
	"github.com/adhikareeprayush/kv-store/internal/metrics"
	"github.com/adhikareeprayush/kv-store/internal/netem"
	"github.com/adhikareeprayush/kv-store/internal/replication"
	"github.com/adhikareeprayush/kv-store/internal/store"
	kvpb "github.com/adhikareeprayush/kv-store/proto/kv"
	repb "github.com/adhikareeprayush/kv-store/proto/replication"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// PeerWindow is the per-stream HTTP/2 flow-control window on inter-replica
// connections (both directions; see ServerOptions).
const PeerWindow = 4 << 20

// ServerOptions are the gRPC server options every replica should use.
func ServerOptions() []grpc.ServerOption {
	return []grpc.ServerOption{
		grpc.InitialWindowSize(PeerWindow),
		grpc.InitialConnWindowSize(4 * PeerWindow),
	}
}

type Config struct {
	ID    uint32
	Mode  string
	Peers map[uint32]string // peer id -> address (excluding self)
	// Links, when set for a peer, routes that connection through an emulated
	// link (delay, jitter, partitions). Peers without a link use plain TCP.
	Links map[uint32]*netem.Link
	Clock *hlc.Clock // optional; defaults to hlc.New(ID)
	// SampleEvery sets how often buffer and outbox depths are sampled.
	SampleEvery time.Duration
}

type Node struct {
	kvpb.UnimplementedKVStoreServer
	repb.UnimplementedReplicationServer

	cfg     Config
	Store   *store.Store
	Clock   *hlc.Clock
	Buffer  *buffer.Buffer
	Proto   replication.Protocol
	Metrics *metrics.Node

	peers []*replication.Peer
	conns []*grpc.ClientConn

	inMu sync.Mutex
	in   map[uint32]*inbound // per-origin stream state

	stop chan struct{}
	wg   sync.WaitGroup
}

func New(cfg Config) (*Node, error) {
	if cfg.Clock == nil {
		cfg.Clock = hlc.New(cfg.ID)
	}
	if cfg.SampleEvery == 0 {
		cfg.SampleEvery = 5 * time.Millisecond
	}
	n := &Node{
		cfg:     cfg,
		Store:   store.New(),
		Clock:   cfg.Clock,
		Metrics: metrics.NewNode(cfg.ID, cfg.Mode),
		in:      make(map[uint32]*inbound),
		stop:    make(chan struct{}),
	}

	ids := make([]uint32, 0, len(cfg.Peers))
	for id := range cfg.Peers {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		opts := []grpc.DialOption{
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithStatsHandler(metrics.PeerStats{M: n.Metrics}),
			// WAN-sized HTTP/2 flow-control windows: the 64 KB default is below the
			// bandwidth-delay product of a 100+ ms link and would add queueing delay
			// that real geo-replicated deployments tune away.
			grpc.WithInitialWindowSize(PeerWindow),
			grpc.WithInitialConnWindowSize(4 * PeerWindow),
		}
		if l := cfg.Links[id]; l != nil {
			opts = append(opts, grpc.WithContextDialer(l.Dialer()))
		}
		conn, err := grpc.NewClient(cfg.Peers[id], opts...)
		if err != nil {
			n.Close()
			return nil, fmt.Errorf("dial peer %d: %w", id, err)
		}
		n.conns = append(n.conns, conn)
		n.peers = append(n.peers, &replication.Peer{ID: id, Client: repb.NewReplicationClient(conn)})
	}

	if cfg.Mode == "causal" {
		n.Buffer = buffer.New(cfg.ID, n.Store)
		n.Buffer.OnApply = replication.CausalApplyHook(n.Metrics)
	}
	proto, err := replication.New(cfg.Mode, replication.Env{
		Self: cfg.ID, N: len(n.peers) + 1, Store: n.Store, Clock: n.Clock, Peers: n.peers, Metrics: n.Metrics,
	}, n.Buffer)
	if err != nil {
		n.Close()
		return nil, err
	}
	n.Proto = proto

	if cfg.Mode != "strong" {
		for _, p := range n.peers {
			p.Out = replication.NewOutbox(cfg.ID, p.ID, p.Client, n.Metrics)
			n.wg.Add(1)
			go func(o *replication.Outbox) { defer n.wg.Done(); o.Run() }(p.Out)
		}
	}
	n.wg.Add(1)
	go n.sample()
	return n, nil
}

// Register attaches the client and replication services to s.
func (n *Node) Register(s *grpc.Server) {
	kvpb.RegisterKVStoreServer(s, n)
	repb.RegisterReplicationServer(s, n)
}

func (n *Node) Close() {
	select {
	case <-n.stop:
		return
	default:
	}
	close(n.stop)
	for _, p := range n.peers {
		if p.Out != nil {
			p.Out.Close()
		}
	}
	for _, c := range n.conns {
		_ = c.Close()
	}
	n.wg.Wait()
}

func (n *Node) sample() {
	defer n.wg.Done()
	t := time.NewTicker(n.cfg.SampleEvery)
	defer t.Stop()
	for {
		select {
		case <-n.stop:
			return
		case <-t.C:
			if n.Buffer != nil {
				n.Metrics.ObserveBufferDepth(n.Buffer.Depth())
			}
			for _, p := range n.peers {
				if p.Out != nil {
					n.Metrics.OutboxDepth.Record(int64(p.Out.Pending()))
				}
			}
		}
	}
}

// ── client API ───────────────────────────────────────────────────────────────

func rpcError(err error) error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())
	case errors.Is(err, replication.ErrNoQuorum):
		return status.Error(codes.Unavailable, err.Error())
	}
	return status.Error(codes.Internal, err.Error())
}

func (n *Node) Put(ctx context.Context, req *kvpb.PutRequest) (*kvpb.PutResponse, error) {
	n.Metrics.ClientPuts.Add(1)
	ts, err := n.Proto.Write(ctx, req.Key, req.Value, false, kvDeps(req.Deps))
	if err != nil {
		n.Metrics.ClientErrors.Add(1)
		return nil, rpcError(err)
	}
	return &kvpb.PutResponse{Timestamp: kvTS(ts), ServedBy: n.cfg.ID}, nil
}

func (n *Node) Get(ctx context.Context, req *kvpb.GetRequest) (*kvpb.GetResponse, error) {
	n.Metrics.ClientGets.Add(1)
	v, ok, err := n.Proto.Read(ctx, req.Key, kvDeps(req.Deps))
	if err != nil {
		n.Metrics.ClientErrors.Add(1)
		return nil, rpcError(err)
	}
	resp := &kvpb.GetResponse{ServedBy: n.cfg.ID}
	if ok {
		resp.Timestamp = kvTS(v.Version) // tombstones report their version too
		if !v.Deleted {
			resp.Found = true
			resp.Value = v.Data
		}
	}
	return resp, nil
}

func (n *Node) Delete(ctx context.Context, req *kvpb.DeleteRequest) (*kvpb.DeleteResponse, error) {
	n.Metrics.ClientDeletes.Add(1)
	ts, err := n.Proto.Write(ctx, req.Key, nil, true, kvDeps(req.Deps))
	if err != nil {
		n.Metrics.ClientErrors.Add(1)
		return nil, rpcError(err)
	}
	return &kvpb.DeleteResponse{Timestamp: kvTS(ts), ServedBy: n.cfg.ID}, nil
}

// ── replication API ──────────────────────────────────────────────────────────

// inbound tracks the last sequence number delivered from one origin. Its lock
// also serialises delivery if a reconnecting origin briefly has two streams.
type inbound struct {
	mu      sync.Mutex
	lastSeq uint64
}

func (n *Node) inbound(origin uint32) *inbound {
	n.inMu.Lock()
	defer n.inMu.Unlock()
	in := n.in[origin]
	if in == nil {
		in = &inbound{}
		n.in[origin] = in
	}
	return in
}

// Stream receives an origin's FIFO update stream. Sequence numbers make
// redelivery after a reconnect idempotent.
func (n *Node) Stream(stream repb.Replication_StreamServer) error {
	for {
		b, err := stream.Recv()
		if err != nil {
			return nil
		}
		origin := b.Origin
		in := n.inbound(origin)
		in.mu.Lock()
		last := in.lastSeq
		first, updates := b.FirstSeq, b.Updates
		if first > last+1 {
			in.mu.Unlock()
			return status.Errorf(codes.DataLoss, "gap in stream from %d: have %d, got %d", origin, last, first)
		}
		if skip := last + 1 - first; skip > 0 {
			updates = updates[min(int(skip), len(updates)):]
		}
		if len(updates) > 0 {
			n.Proto.Deliver(origin, updates)
			last += uint64(len(updates))
			in.lastSeq = last
		}
		in.mu.Unlock()
		if err := stream.Send(&repb.Ack{Seq: last}); err != nil {
			return nil
		}
	}
}

func (n *Node) QuorumRead(_ context.Context, req *repb.QuorumReadRequest) (*repb.QuorumReadResponse, error) {
	v, ok := n.Store.Lookup(req.Key)
	if !ok {
		return &repb.QuorumReadResponse{}, nil
	}
	return &repb.QuorumReadResponse{Exists: true, Value: v.Data, Deleted: v.Deleted, Version: replication.ToPB(v.Version)}, nil
}

func (n *Node) QuorumWrite(_ context.Context, req *repb.QuorumWriteRequest) (*repb.QuorumWriteResponse, error) {
	version := replication.FromPB(req.Version)
	_ = n.Clock.Observe(version)
	applied := n.Store.Apply(req.Key, store.Value{Data: req.Value, Deleted: req.Deleted, Version: version})
	return &repb.QuorumWriteResponse{Applied: applied}, nil
}

// ── admin HTTP ───────────────────────────────────────────────────────────────

// AdminHandler serves:
//
//	GET  /healthz                 liveness
//	GET  /metrics                 metrics snapshot (JSON)
//	POST /metrics/reset           zero all metrics
//	GET  /state?prefix=p          versions of keys with prefix (convergence checks)
//	POST /partition?peers=2,3     block the links to those peers
//	POST /heal                    unblock every link
func (n *Node) AdminHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, n.Metrics.Snapshot())
	})
	mux.HandleFunc("/metrics/reset", func(w http.ResponseWriter, r *http.Request) {
		n.Metrics.Reset()
		_, _ = w.Write([]byte("reset\n"))
	})
	mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		vs := n.Store.Versions(r.URL.Query().Get("prefix"))
		out := make(map[string]string, len(vs))
		for k, v := range vs {
			out[k] = v.String()
		}
		writeJSON(w, out)
	})
	mux.HandleFunc("/partition", func(w http.ResponseWriter, r *http.Request) {
		ids, err := parseIDs(r.URL.Query().Get("peers"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		for _, id := range ids {
			l := n.cfg.Links[id]
			if l == nil {
				http.Error(w, fmt.Sprintf("peer %d has no emulated link (start with --netem)", id), http.StatusBadRequest)
				return
			}
			l.Block()
		}
		_, _ = fmt.Fprintf(w, "blocked %v\n", ids)
	})
	mux.HandleFunc("/heal", func(w http.ResponseWriter, _ *http.Request) {
		for _, l := range n.cfg.Links {
			l.Unblock()
		}
		_, _ = w.Write([]byte("healed\n"))
	})
	return mux
}

func parseIDs(raw string) ([]uint32, error) {
	var ids []uint32
	for _, f := range strings.Split(raw, ",") {
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		v, err := strconv.ParseUint(f, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("bad peer id %q", f)
		}
		ids = append(ids, uint32(v))
	}
	return ids, nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", " ")
	_ = enc.Encode(v)
}

func kvTS(ts hlc.Timestamp) *kvpb.HLCTimestamp {
	return &kvpb.HLCTimestamp{WallTime: ts.WallTime, Logical: ts.Logical, NodeId: ts.Node}
}

func kvDeps(deps []*kvpb.HLCTimestamp) []hlc.Timestamp {
	if len(deps) == 0 {
		return nil
	}
	out := make([]hlc.Timestamp, 0, len(deps))
	for _, d := range deps {
		if d != nil {
			out = append(out, hlc.Timestamp{WallTime: d.WallTime, Logical: d.Logical, Node: d.NodeId})
		}
	}
	return out
}
