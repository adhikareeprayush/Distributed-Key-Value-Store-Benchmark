package replication

import (
	"context"
	"sync"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/metrics"
	pb "github.com/adhikareeprayush/kv-store/proto/replication"
)

const maxBatch = 256

// Outbox is the FIFO replication queue from this node to one peer. Updates are
// numbered with consecutive per-link sequence numbers and kept until the peer
// acknowledges them, so that after a broken stream (crash, partition) the
// sender reconnects and retransmits from the last acknowledged update. The
// receiver drops duplicates by sequence number; delivery is exactly-once and in
// order, which causal mode relies on.
type Outbox struct {
	origin uint32
	peer   uint32
	client pb.ReplicationClient
	m      *metrics.Node

	mu       sync.Mutex
	cond     *sync.Cond
	pending  []*pb.Update // seq acked+1 ... acked+len(pending)
	acked    uint64
	sentUpTo uint64
	gen      uint64 // incremented per stream so a dead stream cannot break its successor
	broken   bool   // current stream failed; sender must reconnect
	closed   bool
}

func NewOutbox(origin, peer uint32, client pb.ReplicationClient, m *metrics.Node) *Outbox {
	o := &Outbox{origin: origin, peer: peer, client: client, m: m}
	o.cond = sync.NewCond(&o.mu)
	return o
}

// Push enqueues u. The caller must not modify u afterwards; the same update
// value may be pushed to several outboxes.
func (o *Outbox) Push(u *pb.Update) {
	o.mu.Lock()
	o.pending = append(o.pending, u)
	o.mu.Unlock()
	o.cond.Signal()
}

// Pending returns the number of unacknowledged updates.
func (o *Outbox) Pending() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.pending)
}

func (o *Outbox) Close() {
	o.mu.Lock()
	o.closed = true
	o.mu.Unlock()
	o.cond.Broadcast()
}

func (o *Outbox) ack(seq uint64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if seq <= o.acked {
		return
	}
	n := int(min(seq-o.acked, uint64(len(o.pending))))
	clear(o.pending[:n]) // let the GC reclaim acknowledged updates
	o.pending = o.pending[n:]
	o.acked += uint64(n)
	o.sentUpTo = max(o.sentUpTo, o.acked)
}

// Run sends updates until Close. It reconnects with backoff on stream errors.
func (o *Outbox) Run() {
	backoff := 10 * time.Millisecond
	for {
		o.mu.Lock()
		if o.closed {
			o.mu.Unlock()
			return
		}
		if o.sentUpTo > o.acked {
			o.m.Retransmits.Add(o.sentUpTo - o.acked)
		}
		o.sentUpTo = o.acked // resend everything unacknowledged on the new stream
		o.broken = false
		o.gen++
		gen := o.gen
		o.mu.Unlock()

		ctx, cancel := context.WithCancel(context.Background())
		stream, err := o.client.Stream(ctx)
		if err == nil {
			backoff = 10 * time.Millisecond // connected; restart backoff after this stream
			err = o.serve(stream, gen)
		}
		cancel()
		if err == nil {
			return // closed
		}
		time.Sleep(backoff)
		backoff = min(2*backoff, time.Second)
	}
}

func (o *Outbox) serve(stream pb.Replication_StreamClient, gen uint64) error {
	go func() {
		for {
			a, err := stream.Recv()
			if err != nil {
				o.mu.Lock()
				if o.gen == gen {
					o.broken = true
				}
				o.mu.Unlock()
				o.cond.Broadcast()
				return
			}
			o.ack(a.Seq)
		}
	}()

	for {
		o.mu.Lock()
		for !o.closed && !o.broken && o.sentUpTo-o.acked >= uint64(len(o.pending)) {
			o.cond.Wait()
		}
		if o.closed {
			o.mu.Unlock()
			_ = stream.CloseSend()
			return nil
		}
		if o.broken {
			o.mu.Unlock()
			return errStreamBroken
		}
		start := int(o.sentUpTo - o.acked)
		end := min(len(o.pending), start+maxBatch)
		batch := &pb.Batch{
			Origin:   o.origin,
			FirstSeq: o.sentUpTo + 1,
			Updates:  append([]*pb.Update(nil), o.pending[start:end]...),
		}
		o.sentUpTo += uint64(end - start)
		o.mu.Unlock()

		if err := stream.Send(batch); err != nil {
			return err
		}
		o.m.BatchesSent.Add(1)
	}
}

type streamError string

func (e streamError) Error() string { return string(e) }

const errStreamBroken = streamError("replication: stream broken")
