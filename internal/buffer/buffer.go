// Package buffer implements the causal delivery buffer used by causal mode.
//
// Model (full replication, N replicas, one FIFO link per origin→replica):
//
//   - Every write is stamped at its origin with an HLC timestamp; an origin's
//     timestamps strictly increase in the order its updates are sent.
//   - A client's causal context is a dependency vector: for each origin, the
//     newest timestamp the client has observed (read or written). Writes carry
//     the writer's context as their dependency vector.
//   - Each replica keeps an applied version vector VV: VV[j] is the timestamp of
//     the newest update from origin j applied locally. Because links are FIFO,
//     VV[j] ≥ t means every update from j up to t has been applied.
//   - A remote update u from origin j is applied only when, for every other
//     origin k, VV[k] ≥ u.deps[k]. Updates whose dependencies are missing wait
//     in a per-origin FIFO queue; only queue heads are eligible.
//
// Because an update is applied only after everything it depends on, and VV
// only grows, a replica's visible state is always causally closed. This is the
// dependency-vector scheme of lazy replication (Ladin et al. 1992) as used per
// data centre by Cure and CausalSpartan, here with one entry per replica.
package buffer

import (
	"context"
	"sync"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/hlc"
	"github.com/adhikareeprayush/kv-store/internal/store"
)

// Update is a replicated write and its dependency vector.
type Update struct {
	Key   string
	Value store.Value
	Deps  []hlc.Timestamp // at most one entry per origin (entry node = Deps[i].Node)
}

type pending struct {
	u       Update
	arrived time.Time
}

// ApplyHook observes every update applied by the buffer; waited reports
// whether the update sat in the buffer before being applied.
type ApplyHook func(origin uint32, u Update, arrived time.Time, waited bool)

type Buffer struct {
	self  uint32
	store *store.Store

	mu      sync.Mutex
	vv      map[uint32]hlc.Timestamp
	queues  map[uint32][]pending
	held    int
	waiters int
	notify  chan struct{} // closed and replaced whenever VV advances and someone waits

	OnApply ApplyHook
}

func New(self uint32, s *store.Store) *Buffer {
	return &Buffer{
		self:   self,
		store:  s,
		vv:     make(map[uint32]hlc.Timestamp),
		queues: make(map[uint32][]pending),
		notify: make(chan struct{}),
	}
}

// ApplyLocal installs a write originating at this replica. The caller must
// generate timestamps and call ApplyLocal in the same order it enqueues the
// updates for replication (see replication.Causal).
func (b *Buffer) ApplyLocal(key string, val store.Value) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.store.Apply(key, val)
	b.advanceLocked(b.self, val.Version)
}

// Deliver hands a remote update from origin to the buffer. Updates from the
// same origin must be delivered in the order the origin sent them. It reports
// whether the update was applied immediately.
func (b *Buffer) Deliver(origin uint32, u Update) bool {
	now := time.Now()
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(b.queues[origin]) == 0 && b.readyLocked(origin, u.Deps) {
		b.applyLocked(origin, u, now, false)
		b.drainLocked()
		return true
	}
	b.queues[origin] = append(b.queues[origin], pending{u: u, arrived: now})
	b.held++
	return false
}

// readyLocked reports whether a remote update from origin with deps may be
// applied. Entries for the origin itself are implied by FIFO delivery.
func (b *Buffer) readyLocked(origin uint32, deps []hlc.Timestamp) bool {
	for _, d := range deps {
		if d.Node == origin {
			continue
		}
		if b.vv[d.Node].Before(d) {
			return false
		}
	}
	return true
}

func (b *Buffer) coversLocked(deps []hlc.Timestamp) bool {
	for _, d := range deps {
		if b.vv[d.Node].Before(d) {
			return false
		}
	}
	return true
}

func (b *Buffer) applyLocked(origin uint32, u Update, arrived time.Time, waited bool) {
	b.store.Apply(u.Key, u.Value)
	b.advanceLocked(origin, u.Value.Version)
	if b.OnApply != nil {
		b.OnApply(origin, u, arrived, waited)
	}
}

func (b *Buffer) advanceLocked(origin uint32, ts hlc.Timestamp) {
	if ts.After(b.vv[origin]) {
		b.vv[origin] = ts
	}
	if b.waiters > 0 {
		close(b.notify)
		b.notify = make(chan struct{})
	}
}

// drainLocked applies queue heads whose dependencies became satisfied, until
// no queue can make progress.
func (b *Buffer) drainLocked() {
	for progressed := true; progressed && b.held > 0; {
		progressed = false
		for origin, q := range b.queues {
			i := 0
			for i < len(q) && b.readyLocked(origin, q[i].u.Deps) {
				b.applyLocked(origin, q[i].u, q[i].arrived, true)
				i++
			}
			if i > 0 {
				progressed = true
				b.held -= i
				if i == len(q) {
					delete(b.queues, origin)
				} else {
					b.queues[origin] = q[i:]
				}
			}
		}
	}
}

// Covers reports whether every dependency in deps is visible locally.
func (b *Buffer) Covers(deps []hlc.Timestamp) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.coversLocked(deps)
}

// Wait blocks until the replica's state covers deps (a client's causal context)
// or ctx ends. Sticky clients almost never wait; clients that switch replicas
// wait here until their causal past has arrived.
func (b *Buffer) Wait(ctx context.Context, deps []hlc.Timestamp) error {
	b.mu.Lock()
	if b.coversLocked(deps) {
		b.mu.Unlock()
		return nil
	}
	b.waiters++
	defer func() {
		b.mu.Lock()
		b.waiters--
		b.mu.Unlock()
	}()
	for {
		ch := b.notify
		b.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return ctx.Err()
		}
		b.mu.Lock()
		if b.coversLocked(deps) {
			b.mu.Unlock()
			return nil
		}
	}
}

// Depth returns the number of updates currently held.
func (b *Buffer) Depth() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.held
}

// VersionVector returns a copy of the applied version vector.
func (b *Buffer) VersionVector() map[uint32]hlc.Timestamp {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make(map[uint32]hlc.Timestamp, len(b.vv))
	for k, v := range b.vv {
		out[k] = v
	}
	return out
}
