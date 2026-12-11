// Package client is the client library used by the benchmark, the tools, and
// the tests. Its API is identical in every mode. In causal mode a Session keeps
// the client's causal context — for each origin replica, the newest version
// the client has read or written — and sends it with every request, so that
// any replica it talks to can wait until the client's causal past is visible.
package client

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/hlc"
	kvpb "github.com/adhikareeprayush/kv-store/proto/kv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Cluster holds one connection per replica. Node i (1-based id) is Addrs[i-1].
type Cluster struct {
	Mode  string
	Addrs []string
	conns []*grpc.ClientConn
	kv    []kvpb.KVStoreClient
}

func Dial(mode string, addrs []string) (*Cluster, error) {
	c := &Cluster{Mode: mode, Addrs: addrs}
	for _, a := range addrs {
		conn, err := grpc.NewClient(a, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			c.Close()
			return nil, fmt.Errorf("dial %s: %w", a, err)
		}
		c.conns = append(c.conns, conn)
		c.kv = append(c.kv, kvpb.NewKVStoreClient(conn))
	}
	return c, nil
}

func (c *Cluster) Close() {
	for _, conn := range c.conns {
		_ = conn.Close()
	}
}

func (c *Cluster) N() int { return len(c.kv) }

// Session is a single client's sequential view of the store. Every request
// goes to the session's current replica; Move switches it to another one
// (the same client after a load balancer or a roaming device moved it). It is
// not safe for concurrent use: one goroutine per session, like one YCSB thread.
type Session struct {
	cl     *Cluster
	home   int
	rng    *rand.Rand
	causal bool
	ctx    map[uint32]hlc.Timestamp
}

// NewSession creates a session whose first replica is index home (0-based).
func (c *Cluster) NewSession(home int, seed int64) *Session {
	return &Session{
		cl: c, home: home % c.N(),
		rng:    rand.New(rand.NewSource(seed)),
		causal: c.Mode == "causal",
		ctx:    make(map[uint32]hlc.Timestamp),
	}
}

// Result describes the outcome of one operation.
type Result struct {
	Value    []byte
	Found    bool
	Version  hlc.Timestamp // version written, or version read (zero if none)
	ServedBy uint32        // node id of the replica that coordinated the request
}

// SetHome re-routes the session to replica idx, keeping its causal context.
func (s *Session) SetHome(idx int) { s.home = idx % s.cl.N() }

// Move re-routes the session to a replica other than its current one, chosen
// uniformly at random, keeping its causal context.
func (s *Session) Move() {
	if n := s.cl.N(); n > 1 {
		s.home = (s.home + 1 + s.rng.Intn(n-1)) % n
	}
}

// Home returns the index (0-based) of the session's current replica.
func (s *Session) Home() int { return s.home }

func (s *Session) target() int { return s.home }

func (s *Session) deps() []*kvpb.HLCTimestamp {
	if !s.causal || len(s.ctx) == 0 {
		return nil
	}
	out := make([]*kvpb.HLCTimestamp, 0, len(s.ctx))
	for _, ts := range s.ctx {
		out = append(out, toPB(ts))
	}
	return out
}

func (s *Session) observe(ts hlc.Timestamp) {
	if s.causal && !ts.IsZero() && ts.After(s.ctx[ts.Node]) {
		s.ctx[ts.Node] = ts
	}
}

func (s *Session) Put(ctx context.Context, key string, value []byte) (Result, error) {
	resp, err := s.cl.kv[s.target()].Put(ctx, &kvpb.PutRequest{Key: key, Value: value, Deps: s.deps()})
	if err != nil {
		return Result{}, err
	}
	v := fromPB(resp.Timestamp)
	s.observe(v)
	return Result{Version: v, ServedBy: resp.ServedBy}, nil
}

func (s *Session) Get(ctx context.Context, key string) (Result, error) {
	resp, err := s.cl.kv[s.target()].Get(ctx, &kvpb.GetRequest{Key: key, Deps: s.deps()})
	if err != nil {
		return Result{}, err
	}
	v := fromPB(resp.Timestamp)
	s.observe(v)
	return Result{Value: resp.Value, Found: resp.Found, Version: v, ServedBy: resp.ServedBy}, nil
}

func (s *Session) Delete(ctx context.Context, key string) (Result, error) {
	resp, err := s.cl.kv[s.target()].Delete(ctx, &kvpb.DeleteRequest{Key: key, Deps: s.deps()})
	if err != nil {
		return Result{}, err
	}
	v := fromPB(resp.Timestamp)
	s.observe(v)
	return Result{Version: v, ServedBy: resp.ServedBy}, nil
}

// WaitReady blocks until every replica answers a Get or the timeout expires.
func (c *Cluster) WaitReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for i, kv := range c.kv {
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			_, err := kv.Get(ctx, &kvpb.GetRequest{Key: "__ready__"})
			cancel()
			if err == nil {
				break
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("replica %s not ready: %w", c.Addrs[i], err)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	return nil
}

func toPB(ts hlc.Timestamp) *kvpb.HLCTimestamp {
	return &kvpb.HLCTimestamp{WallTime: ts.WallTime, Logical: ts.Logical, NodeId: ts.Node}
}

func fromPB(ts *kvpb.HLCTimestamp) hlc.Timestamp {
	if ts == nil {
		return hlc.Timestamp{}
	}
	return hlc.Timestamp{WallTime: ts.WallTime, Logical: ts.Logical, Node: ts.NodeId}
}
