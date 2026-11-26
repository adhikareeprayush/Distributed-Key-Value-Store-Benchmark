package metrics

import (
	"context"
	"sync/atomic"
	"syscall"
	"time"

	"google.golang.org/grpc/stats"
)

// Node collects per-replica counters and distributions. All fields are safe
// for concurrent use. Values are reset at the start of each measured run.
type Node struct {
	ID   uint32
	Mode string

	ClientPuts    atomic.Uint64
	ClientGets    atomic.Uint64
	ClientDeletes atomic.Uint64
	ClientErrors  atomic.Uint64

	UpdatesSent     atomic.Uint64 // eventual/causal: updates enqueued for peers (per peer)
	UpdatesReceived atomic.Uint64
	UpdatesApplied  atomic.Uint64 // accepted by LWW
	UpdatesStale    atomic.Uint64 // superseded by a newer version on arrival
	BatchesSent     atomic.Uint64
	DepEntriesSent  atomic.Uint64 // causal: dependency-vector entries carried by sent updates
	Retransmits     atomic.Uint64 // updates re-sent after a stream reconnect

	QuorumReadsSent  atomic.Uint64 // strong: QuorumRead RPCs issued
	QuorumWritesSent atomic.Uint64 // strong: QuorumWrite RPCs issued
	ABDReads         atomic.Uint64
	ABDWriteBacks    atomic.Uint64 // reads that needed the write-back phase
	QuorumFailures   atomic.Uint64

	PeerMsgsSent  atomic.Uint64 // all inter-replica gRPC messages (any mode)
	PeerBytesSent atomic.Uint64 // their wire bytes

	// Visibility: time from a write's creation at its origin (HLC wall time) to
	// its application at this replica. Valid because all replicas share one
	// physical clock in our single-host testbed.
	Visibility *Histogram
	// BufferWait: time a remote update spent in the causal buffer (0 if applied on arrival).
	BufferWait *Histogram
	// SessionWait: time a client request waited for its causal context to be covered.
	SessionWait *Histogram
	// BufferDepth: sampled number of updates held in the causal buffer.
	BufferDepth    *Histogram
	BufferDepthMax atomic.Int64
	// OutboxDepth: sampled number of unacknowledged updates queued for peers.
	OutboxDepth *Histogram

	resetAt  atomic.Int64
	cpuStart atomic.Int64
}

func NewNode(id uint32, mode string) *Node {
	m := &Node{
		ID: id, Mode: mode,
		Visibility:  NewHistogram(),
		BufferWait:  NewHistogram(),
		SessionWait: NewHistogram(),
		BufferDepth: NewHistogram(),
		OutboxDepth: NewHistogram(),
	}
	m.Reset()
	return m
}

func cpuNanos() int64 {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0
	}
	return ru.Utime.Nano() + ru.Stime.Nano()
}

// Reset zeroes every counter and distribution and restarts the CPU clock.
func (m *Node) Reset() {
	for _, c := range []*atomic.Uint64{
		&m.ClientPuts, &m.ClientGets, &m.ClientDeletes, &m.ClientErrors,
		&m.UpdatesSent, &m.UpdatesReceived, &m.UpdatesApplied, &m.UpdatesStale,
		&m.BatchesSent, &m.DepEntriesSent, &m.Retransmits,
		&m.QuorumReadsSent, &m.QuorumWritesSent, &m.ABDReads, &m.ABDWriteBacks, &m.QuorumFailures,
		&m.PeerMsgsSent, &m.PeerBytesSent,
	} {
		c.Store(0)
	}
	for _, h := range []*Histogram{m.Visibility, m.BufferWait, m.SessionWait, m.BufferDepth, m.OutboxDepth} {
		h.Reset()
	}
	m.BufferDepthMax.Store(0)
	m.resetAt.Store(time.Now().UnixNano())
	m.cpuStart.Store(cpuNanos())
}

func (m *Node) ObserveBufferDepth(d int) {
	m.BufferDepth.Record(int64(d))
	for {
		cur := m.BufferDepthMax.Load()
		if int64(d) <= cur || m.BufferDepthMax.CompareAndSwap(cur, int64(d)) {
			return
		}
	}
}

// NodeSnapshot is the JSON document served at /metrics.
type NodeSnapshot struct {
	ID         uint32              `json:"id"`
	Mode       string              `json:"mode"`
	ElapsedSec float64             `json:"elapsed_sec"`
	CPUSec     float64             `json:"cpu_sec"`
	Counters   map[string]uint64   `json:"counters"`
	BufferMax  int64               `json:"buffer_depth_max"`
	Histograms map[string]Snapshot `json:"histograms"`
}

func (m *Node) Snapshot() NodeSnapshot {
	return NodeSnapshot{
		ID:         m.ID,
		Mode:       m.Mode,
		ElapsedSec: float64(time.Now().UnixNano()-m.resetAt.Load()) / 1e9,
		CPUSec:     float64(cpuNanos()-m.cpuStart.Load()) / 1e9,
		Counters: map[string]uint64{
			"client_puts":        m.ClientPuts.Load(),
			"client_gets":        m.ClientGets.Load(),
			"client_deletes":     m.ClientDeletes.Load(),
			"client_errors":      m.ClientErrors.Load(),
			"updates_sent":       m.UpdatesSent.Load(),
			"updates_received":   m.UpdatesReceived.Load(),
			"updates_applied":    m.UpdatesApplied.Load(),
			"updates_stale":      m.UpdatesStale.Load(),
			"batches_sent":       m.BatchesSent.Load(),
			"dep_entries_sent":   m.DepEntriesSent.Load(),
			"retransmits":        m.Retransmits.Load(),
			"quorum_reads_sent":  m.QuorumReadsSent.Load(),
			"quorum_writes_sent": m.QuorumWritesSent.Load(),
			"abd_reads":          m.ABDReads.Load(),
			"abd_write_backs":    m.ABDWriteBacks.Load(),
			"quorum_failures":    m.QuorumFailures.Load(),
			"peer_msgs_sent":     m.PeerMsgsSent.Load(),
			"peer_bytes_sent":    m.PeerBytesSent.Load(),
		},
		BufferMax: m.BufferDepthMax.Load(),
		Histograms: map[string]Snapshot{
			"visibility_ns":   m.Visibility.Snapshot(),
			"buffer_wait_ns":  m.BufferWait.Snapshot(),
			"session_wait_ns": m.SessionWait.Snapshot(),
			"buffer_depth":    m.BufferDepth.Snapshot(),
			"outbox_depth":    m.OutboxDepth.Snapshot(),
		},
	}
}

// PeerStats is a gRPC stats handler for inter-replica client connections; it
// counts every message and its wire size so modes can be compared on network
// cost per client operation.
type PeerStats struct{ M *Node }

func (p PeerStats) TagRPC(ctx context.Context, _ *stats.RPCTagInfo) context.Context   { return ctx }
func (p PeerStats) TagConn(ctx context.Context, _ *stats.ConnTagInfo) context.Context { return ctx }
func (p PeerStats) HandleConn(context.Context, stats.ConnStats)                       {}
func (p PeerStats) HandleRPC(_ context.Context, s stats.RPCStats) {
	if out, ok := s.(*stats.OutPayload); ok {
		p.M.PeerMsgsSent.Add(1)
		p.M.PeerBytesSent.Add(uint64(out.WireLength))
	}
}
