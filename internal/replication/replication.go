// Package replication implements the three consistency protocols. They share
// the store, the HLC, the gRPC transport, and the client API; they differ only
// in what a replica does on a client read or write and which messages it sends:
//
//	eventual  write locally, stream the update to peers (FIFO, async); read locally
//	causal    as eventual, plus a dependency vector per update, a causal delivery
//	          buffer at receivers, and a wait for the client's causal context
//	strong    multi-writer ABD majority register: two-phase quorum writes,
//	          quorum reads with write-back — linearizable
package replication

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/buffer"
	"github.com/adhikareeprayush/kv-store/internal/hlc"
	"github.com/adhikareeprayush/kv-store/internal/metrics"
	"github.com/adhikareeprayush/kv-store/internal/store"
	pb "github.com/adhikareeprayush/kv-store/proto/replication"
)

var Modes = []string{"eventual", "causal", "strong"}

// ErrNoQuorum is returned when a strong-mode operation cannot reach a majority.
var ErrNoQuorum = errors.New("replication: quorum not reached")

// Protocol is the per-mode behaviour behind the client API.
type Protocol interface {
	// Write installs a value (or tombstone) and returns its version. deps is the
	// client's causal context (ignored outside causal mode).
	Write(ctx context.Context, key string, data []byte, deleted bool, deps []hlc.Timestamp) (hlc.Timestamp, error)
	// Read returns the stored version of key, including tombstones.
	Read(ctx context.Context, key string, deps []hlc.Timestamp) (store.Value, bool, error)
	// Deliver applies a batch of updates streamed from origin, in order.
	Deliver(origin uint32, updates []*pb.Update)
}

// Peer is one remote replica.
type Peer struct {
	ID     uint32
	Client pb.ReplicationClient
	Out    *Outbox // eventual and causal only
}

// Env is the state shared by every protocol on one node.
type Env struct {
	Self    uint32
	N       int // cluster size, including self
	Store   *store.Store
	Clock   *hlc.Clock
	Peers   []*Peer
	Metrics *metrics.Node
}

func New(mode string, env Env, buf *buffer.Buffer) (Protocol, error) {
	switch mode {
	case "eventual":
		return &Eventual{env: env}, nil
	case "causal":
		if buf == nil {
			return nil, errors.New("replication: causal mode needs a buffer")
		}
		return &Causal{env: env, buf: buf}, nil
	case "strong":
		return &Strong{env: env, BackgroundTimeout: 30 * time.Second}, nil
	}
	return nil, fmt.Errorf("replication: unknown mode %q", mode)
}

// ── Eventual ─────────────────────────────────────────────────────────────────

type Eventual struct {
	env Env
	// seq serialises timestamp generation with enqueueing so that each link
	// carries an origin's updates in timestamp order (shared with Causal).
	seq sync.Mutex
}

func (e *Eventual) Write(_ context.Context, key string, data []byte, deleted bool, _ []hlc.Timestamp) (hlc.Timestamp, error) {
	e.seq.Lock()
	defer e.seq.Unlock()
	ts, err := e.env.Clock.Send()
	if err != nil {
		return hlc.Timestamp{}, err
	}
	e.env.Store.Apply(key, store.Value{Data: data, Version: ts, Deleted: deleted})
	broadcast(e.env, &pb.Update{Key: key, Value: data, Deleted: deleted, Version: ToPB(ts)})
	return ts, nil
}

func (e *Eventual) Read(_ context.Context, key string, _ []hlc.Timestamp) (store.Value, bool, error) {
	v, ok := e.env.Store.Lookup(key)
	return v, ok, nil
}

func (e *Eventual) Deliver(_ uint32, updates []*pb.Update) {
	for _, u := range updates {
		val := valueFromPB(u)
		_ = e.env.Clock.Observe(val.Version)
		applied := e.env.Store.Apply(u.Key, val)
		recordApply(e.env.Metrics, val.Version, applied)
	}
}

// ── Causal ───────────────────────────────────────────────────────────────────

type Causal struct {
	env Env
	buf *buffer.Buffer
	seq sync.Mutex
}

func (c *Causal) wait(ctx context.Context, deps []hlc.Timestamp) error {
	if len(deps) == 0 || c.buf.Covers(deps) {
		return nil
	}
	start := time.Now()
	err := c.buf.Wait(ctx, deps)
	c.env.Metrics.SessionWait.Record(time.Since(start).Nanoseconds())
	return err
}

func (c *Causal) Write(ctx context.Context, key string, data []byte, deleted bool, deps []hlc.Timestamp) (hlc.Timestamp, error) {
	// A client that moved replicas waits until its causal past is visible here.
	if err := c.wait(ctx, deps); err != nil {
		return hlc.Timestamp{}, err
	}
	c.seq.Lock()
	defer c.seq.Unlock()
	for _, d := range deps {
		_ = c.env.Clock.Observe(d) // the new version must exceed everything it depends on
	}
	ts, err := c.env.Clock.Send()
	if err != nil {
		return hlc.Timestamp{}, err
	}
	val := store.Value{Data: data, Version: ts, Deleted: deleted}
	c.buf.ApplyLocal(key, val)
	u := &pb.Update{Key: key, Value: data, Deleted: deleted, Version: ToPB(ts), Deps: depsToPB(deps)}
	c.env.Metrics.DepEntriesSent.Add(uint64(len(deps) * len(c.env.Peers)))
	broadcast(c.env, u)
	return ts, nil
}

func (c *Causal) Read(ctx context.Context, key string, deps []hlc.Timestamp) (store.Value, bool, error) {
	if err := c.wait(ctx, deps); err != nil {
		return store.Value{}, false, err
	}
	v, ok := c.env.Store.Lookup(key)
	return v, ok, nil
}

func (c *Causal) Deliver(origin uint32, updates []*pb.Update) {
	for _, u := range updates {
		val := valueFromPB(u)
		_ = c.env.Clock.Observe(val.Version)
		c.env.Metrics.UpdatesReceived.Add(1)
		c.buf.Deliver(origin, buffer.Update{Key: u.Key, Value: val, Deps: DepsFromPB(u.Deps)})
	}
}

// CausalApplyHook records visibility latency and buffering time; install it as
// the buffer's OnApply.
func CausalApplyHook(m *metrics.Node) buffer.ApplyHook {
	return func(_ uint32, u buffer.Update, arrived time.Time, waited bool) {
		now := time.Now()
		m.Visibility.Record(now.UnixNano() - u.Value.Version.WallTime)
		if waited {
			m.BufferWait.Record(now.Sub(arrived).Nanoseconds())
		} else {
			m.BufferWait.Record(0)
		}
		m.UpdatesApplied.Add(1)
	}
}

// ── Strong (multi-writer ABD) ────────────────────────────────────────────────

// Strong implements a linearizable multi-writer register per key over majority
// quorums (Attiya, Bar-Noy & Dolev; Lynch & Shvartsman's multi-writer form).
// Versions are HLC timestamps, whose node-id tie-breaker plays the role of the
// writer id in ABD tags.
//
//	write: (1) query a majority for the highest version; (2) pick a larger
//	       version; (3) store at a majority.
//	read:  (1) query a majority; (2) if replies disagree, write the highest
//	       version back to a majority; (3) return it.
//
// The local replica is one quorum member. Stragglers keep running in the
// background so that minority replicas also receive writes.
type Strong struct {
	env               Env
	BackgroundTimeout time.Duration
}

func (s *Strong) majority() int { return s.env.N/2 + 1 }

func (s *Strong) Write(ctx context.Context, key string, data []byte, deleted bool, _ []hlc.Timestamp) (hlc.Timestamp, error) {
	cur, _, err := s.query(ctx, key)
	if err != nil {
		return hlc.Timestamp{}, err
	}
	if err := s.env.Clock.Observe(cur.Version); err != nil {
		return hlc.Timestamp{}, err
	}
	ts, err := s.env.Clock.Send()
	if err != nil {
		return hlc.Timestamp{}, err
	}
	if err := s.store(ctx, key, store.Value{Data: data, Version: ts, Deleted: deleted}); err != nil {
		return hlc.Timestamp{}, err
	}
	return ts, nil
}

func (s *Strong) Read(ctx context.Context, key string, _ []hlc.Timestamp) (store.Value, bool, error) {
	s.env.Metrics.ABDReads.Add(1)
	best, agree, err := s.query(ctx, key)
	if err != nil {
		return store.Value{}, false, err
	}
	if best.Version.IsZero() {
		return store.Value{}, false, nil // no quorum member has ever seen the key
	}
	if !agree {
		// Some quorum member is behind: make the value we return durable at a
		// majority so no later read can return an older one.
		s.env.Metrics.ABDWriteBacks.Add(1)
		if err := s.store(ctx, key, best); err != nil {
			return store.Value{}, false, err
		}
	}
	return best, true, nil
}

func (s *Strong) Deliver(uint32, []*pb.Update) {} // strong mode does not use streams

// query returns the highest version held by a majority and whether every
// member of that majority held the same version.
func (s *Strong) query(ctx context.Context, key string) (store.Value, bool, error) {
	local, _ := s.env.Store.Lookup(key)
	best, agree := local, true

	replies, err := s.quorum(ctx, false, func(cctx context.Context, p *Peer) (any, error) {
		s.env.Metrics.QuorumReadsSent.Add(1)
		return p.Client.QuorumRead(cctx, &pb.QuorumReadRequest{Key: key})
	})
	if err != nil {
		return store.Value{}, false, err
	}
	for _, r := range replies {
		resp := r.(*pb.QuorumReadResponse)
		var v store.Value
		if resp.Exists {
			v = store.Value{Data: resp.Value, Deleted: resp.Deleted, Version: FromPB(resp.Version)}
		}
		if v.Version != local.Version {
			agree = false
		}
		if v.Version.After(best.Version) {
			best = v
		}
	}
	return best, agree, nil
}

// store installs val locally and at enough peers to form a majority.
func (s *Strong) store(ctx context.Context, key string, val store.Value) error {
	s.env.Store.Apply(key, val)
	req := &pb.QuorumWriteRequest{Key: key, Value: val.Data, Deleted: val.Deleted, Version: ToPB(val.Version)}
	_, err := s.quorum(ctx, true, func(cctx context.Context, p *Peer) (any, error) {
		s.env.Metrics.QuorumWritesSent.Add(1)
		return p.Client.QuorumWrite(cctx, req)
	})
	return err
}

// quorum calls every peer concurrently and returns as soon as majority-1
// replies have arrived (the local replica is the remaining member). With
// detach, calls outlive the request so that slow replicas still converge;
// otherwise stragglers are cancelled once the quorum is reached.
func (s *Strong) quorum(ctx context.Context, detach bool, call func(context.Context, *Peer) (any, error)) ([]any, error) {
	need := s.majority() - 1
	if need <= 0 {
		return nil, nil
	}
	var callCtx context.Context
	var cancel context.CancelFunc
	if detach {
		callCtx, cancel = context.WithTimeout(context.Background(), s.BackgroundTimeout)
	} else {
		callCtx, cancel = context.WithCancel(ctx)
	}

	type reply struct {
		v   any
		err error
	}
	replies := make(chan reply, len(s.env.Peers)) // buffered: callers never block
	var wg sync.WaitGroup
	for _, p := range s.env.Peers {
		wg.Add(1)
		go func(p *Peer) {
			defer wg.Done()
			v, err := call(callCtx, p)
			replies <- reply{v, err}
		}(p)
	}
	if detach {
		go func() { wg.Wait(); cancel() }()
	} else {
		defer cancel()
	}

	var got []any
	failures := 0
	for {
		select {
		case r := <-replies:
			if r.err != nil {
				if failures++; failures > len(s.env.Peers)-need {
					s.env.Metrics.QuorumFailures.Add(1)
					return nil, fmt.Errorf("%w: %v", ErrNoQuorum, r.err)
				}
				continue
			}
			if got = append(got, r.v); len(got) == need {
				return got, nil
			}
		case <-ctx.Done():
			s.env.Metrics.QuorumFailures.Add(1)
			return nil, fmt.Errorf("%w: %v", ErrNoQuorum, ctx.Err())
		}
	}
}

// ── shared helpers ───────────────────────────────────────────────────────────

func broadcast(env Env, u *pb.Update) {
	for _, p := range env.Peers {
		p.Out.Push(u)
	}
	env.Metrics.UpdatesSent.Add(uint64(len(env.Peers)))
}

func recordApply(m *metrics.Node, version hlc.Timestamp, applied bool) {
	m.UpdatesReceived.Add(1)
	m.Visibility.Record(time.Now().UnixNano() - version.WallTime)
	if applied {
		m.UpdatesApplied.Add(1)
	} else {
		m.UpdatesStale.Add(1)
	}
}

func valueFromPB(u *pb.Update) store.Value {
	return store.Value{Data: u.Value, Deleted: u.Deleted, Version: FromPB(u.Version)}
}

func ToPB(ts hlc.Timestamp) *pb.HLCTimestamp {
	return &pb.HLCTimestamp{WallTime: ts.WallTime, Logical: ts.Logical, NodeId: ts.Node}
}

func FromPB(ts *pb.HLCTimestamp) hlc.Timestamp {
	if ts == nil {
		return hlc.Timestamp{}
	}
	return hlc.Timestamp{WallTime: ts.WallTime, Logical: ts.Logical, Node: ts.NodeId}
}

func depsToPB(deps []hlc.Timestamp) []*pb.HLCTimestamp {
	if len(deps) == 0 {
		return nil
	}
	out := make([]*pb.HLCTimestamp, len(deps))
	for i, d := range deps {
		out[i] = ToPB(d)
	}
	return out
}

func DepsFromPB(deps []*pb.HLCTimestamp) []hlc.Timestamp {
	out := make([]hlc.Timestamp, 0, len(deps))
	for _, d := range deps {
		if d != nil {
			out = append(out, FromPB(d))
		}
	}
	return out
}
