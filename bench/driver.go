// Package bench is a YCSB-style closed-loop load generator. Each of Threads
// sessions issues one operation at a time with no think time (YCSB's default
// model); sessions are spread round-robin over the replicas.
package bench

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/client"
	"github.com/adhikareeprayush/kv-store/internal/history"
	"github.com/adhikareeprayush/kv-store/internal/metrics"
)

type RunConfig struct {
	Threads   int
	Affinity  client.Affinity
	Warmup    time.Duration // excluded from latency/throughput statistics
	Duration  time.Duration // measured window after warm-up
	OpTimeout time.Duration // per-request deadline
	Seed      int64
	History   bool // record every operation for consistency checking
	// HistoryLimit caps recorded run-phase operations (0 = unlimited); the
	// earliest operations are kept. Result.HistoryTruncated reports a cut.
	HistoryLimit int
	LoadThreads  int
}

func (c *RunConfig) defaults() {
	if c.Threads <= 0 {
		c.Threads = 1
	}
	if c.Affinity == "" {
		c.Affinity = client.Sticky
	}
	if c.OpTimeout <= 0 {
		c.OpTimeout = 2 * time.Second
	}
	if c.LoadThreads <= 0 {
		c.LoadThreads = 32
	}
}

// TimelineBucket counts operations completed in one 100 ms slice of the run.
type TimelineBucket struct {
	OK     uint64 `json:"ok"`
	Errors uint64 `json:"err"`
}

const timelineSlice = 100 * time.Millisecond

type Result struct {
	Workload    string                      `json:"workload"`
	Mode        string                      `json:"mode"`
	Threads     int                         `json:"threads"`
	Affinity    string                      `json:"affinity"`
	Seed        int64                       `json:"seed"`
	MeasuredSec float64                     `json:"measured_sec"`
	Ops         uint64                      `json:"ops"` // successful operations completed in the measured window
	Errors      uint64                      `json:"errors"`
	Counts      map[string]uint64           `json:"counts"`
	ErrorCounts map[string]uint64           `json:"error_counts"`
	Throughput  float64                     `json:"throughput"` // successful ops/s in the measured window
	Latency     map[string]metrics.Summary  `json:"latency"`    // nanoseconds, by op type and "all"
	Hist        map[string]metrics.Snapshot `json:"hist"`
	Timeline    []TimelineBucket            `json:"timeline"` // 100 ms slices from run start (warm-up included)
	// TimelineByHome splits Timeline by the sessions' home replica (index =
	// replica id - 1); with sticky affinity this separates partition sides.
	TimelineByHome [][]TimelineBucket `json:"timeline_by_home"`
	History        []history.Op       `json:"-"`
	// HistoryTruncated is set when HistoryLimit stopped recording early.
	HistoryTruncated bool `json:"history_truncated"`
}

type recorder struct {
	t0  time.Time
	ops []history.Op
}

func (r *recorder) now() int64 { return time.Since(r.t0).Nanoseconds() }

// Load inserts record_count keys with LoadThreads parallel sessions. Loader
// sessions use client ids 1_000_000+i so their writes are distinguishable.
func Load(ctx context.Context, cl *client.Cluster, w Workload, cfg RunConfig, t0 time.Time) ([]history.Op, error) {
	cfg.defaults()
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		ops  []history.Op
		errs = make(chan error, cfg.LoadThreads)
	)
	for i := 0; i < cfg.LoadThreads; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := int32(1_000_000 + i)
			s := cl.NewSession(i%cl.N(), client.Sticky, cfg.Seed+int64(i))
			rec := &recorder{t0: t0}
			var seq int64
			for k := i; k < w.RecordCount; k += cfg.LoadThreads {
				seq++
				vid := history.ValueID(id, seq)
				key := w.KeyFor(k)
				var res client.Result
				var err error
				call := rec.now()
				for attempt := 0; attempt < 5; attempt++ {
					octx, cancel := context.WithTimeout(ctx, cfg.OpTimeout)
					res, err = s.Put(octx, key, history.EncodeValue(vid, w.FieldLength))
					cancel()
					if err == nil {
						break
					}
				}
				if err != nil {
					errs <- fmt.Errorf("load %s: %w", key, err)
					return
				}
				rec.ops = append(rec.ops, history.Op{Client: id, Kind: history.Write, Key: key, Value: vid,
					Version: res.Version, Node: res.ServedBy, Call: call, Return: rec.now()})
			}
			mu.Lock()
			ops = append(ops, rec.ops...)
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	close(errs)
	if err := <-errs; err != nil {
		return nil, err
	}
	return ops, nil
}

// Run executes the run phase. t0 must be the same origin passed to Load so
// that loader and run operations share one timeline in the history.
func Run(ctx context.Context, cl *client.Cluster, w Workload, cfg RunConfig, t0 time.Time) (Result, error) {
	cfg.defaults()
	chooser, err := NewKeyChooser(w.RequestDistribution, w.RecordCount, w.ZipfianConstant)
	if err != nil {
		return Result{}, err
	}

	if cfg.Duration <= 0 && w.OperationCount <= 0 {
		return Result{}, fmt.Errorf("bench: need a duration or an operation_count")
	}
	start := time.Since(t0)
	warmEnd := start + cfg.Warmup
	end := warmEnd + cfg.Duration
	if cfg.Duration <= 0 {
		end = warmEnd + 24*time.Hour // bounded by operation_count instead
	}

	type threadStats struct {
		hist     [3]*metrics.Histogram
		counts   [3]uint64
		errs     [3]uint64
		timeline []TimelineBucket
		ops      []history.Op
		last     time.Duration // completion time of the thread's last operation
	}
	stats := make([]*threadStats, cfg.Threads)
	var issued, recorded atomic.Int64
	var truncated atomic.Bool
	var wg sync.WaitGroup
	keep := func() bool {
		if !cfg.History {
			return false
		}
		if cfg.HistoryLimit > 0 && recorded.Add(1) > int64(cfg.HistoryLimit) {
			truncated.Store(true)
			return false
		}
		return true
	}

	for i := 0; i < cfg.Threads; i++ {
		ts := &threadStats{}
		for k := range ts.hist {
			ts.hist[k] = metrics.NewHistogram()
		}
		stats[i] = ts
		wg.Add(1)
		go func(i int, ts *threadStats) {
			defer wg.Done()
			id := int32(i + 1)
			rng := rand.New(rand.NewSource(cfg.Seed*1_000_003 + int64(i)))
			sess := cl.NewSession(i%cl.N(), cfg.Affinity, cfg.Seed*7919+int64(i))
			rec := &recorder{t0: t0}
			var seq int64

			read := func(key string) (ok bool) {
				octx, cancel := context.WithTimeout(ctx, cfg.OpTimeout)
				call := rec.now()
				res, err := sess.Get(octx, key)
				ret := rec.now()
				cancel()
				if keep() {
					op := history.Op{Client: id, Kind: history.Read, Key: key, Node: res.ServedBy, Call: call, Return: ret, Err: err != nil}
					if err == nil && res.Found {
						op.Value = history.DecodeValue(res.Value)
						op.Version = res.Version
					}
					rec.ops = append(rec.ops, op)
				}
				return err == nil
			}
			write := func(key string) (ok bool) {
				seq++
				vid := history.ValueID(id, seq)
				octx, cancel := context.WithTimeout(ctx, cfg.OpTimeout)
				call := rec.now()
				res, err := sess.Put(octx, key, history.EncodeValue(vid, w.FieldLength))
				ret := rec.now()
				cancel()
				if keep() {
					rec.ops = append(rec.ops, history.Op{Client: id, Kind: history.Write, Key: key, Value: vid,
						Version: res.Version, Node: res.ServedBy, Call: call, Return: ret, Err: err != nil})
				}
				return err == nil
			}

			for {
				if time.Since(t0) >= end || ctx.Err() != nil {
					break
				}
				if w.OperationCount > 0 && issued.Add(1) > int64(w.OperationCount) {
					break
				}
				op := w.pickOp(rng)
				key := w.KeyFor(chooser.Next(rng))
				began := time.Since(t0)
				var ok bool
				switch op {
				case OpRead:
					ok = read(key)
				case OpUpdate:
					ok = write(key)
				case OpRMW:
					ok = read(key) && write(key)
				}
				done := time.Since(t0)
				ts.last = done
				if slot := int((done - start) / timelineSlice); slot >= 0 {
					for len(ts.timeline) <= slot {
						ts.timeline = append(ts.timeline, TimelineBucket{})
					}
					if ok {
						ts.timeline[slot].OK++
					} else {
						ts.timeline[slot].Errors++
					}
				}
				if done >= warmEnd && done < end {
					if ok {
						ts.counts[op]++
						ts.hist[op].Record((done - began).Nanoseconds())
					} else {
						ts.errs[op]++
					}
				}
			}
			ts.ops = rec.ops
		}(i, ts)
	}
	wg.Wait()

	res := Result{
		Workload: w.Name, Mode: cl.Mode, Threads: cfg.Threads, Affinity: string(cfg.Affinity), Seed: cfg.Seed,
		MeasuredSec: cfg.Duration.Seconds(),
		Counts:      map[string]uint64{}, ErrorCounts: map[string]uint64{},
		Latency: map[string]metrics.Summary{}, Hist: map[string]metrics.Snapshot{},
	}
	var last time.Duration
	res.TimelineByHome = make([][]TimelineBucket, cl.N())
	var all metrics.Snapshot
	for k := OpRead; k <= OpRMW; k++ {
		var merged metrics.Snapshot
		for _, ts := range stats {
			merged = metrics.Merge(merged, ts.hist[k].Snapshot())
			res.Counts[k.String()] += ts.counts[k]
			res.ErrorCounts[k.String()] += ts.errs[k]
		}
		res.Ops += res.Counts[k.String()]
		res.Errors += res.ErrorCounts[k.String()]
		if merged.Count > 0 {
			res.Latency[k.String()] = merged.Summary()
			res.Hist[k.String()] = merged
		}
		all = metrics.Merge(all, merged)
	}
	res.Latency["all"] = all.Summary()
	res.Hist["all"] = all
	for i, ts := range stats {
		home := &res.TimelineByHome[i%cl.N()]
		for len(*home) < len(ts.timeline) {
			*home = append(*home, TimelineBucket{})
		}
		for j, b := range ts.timeline {
			(*home)[j].OK += b.OK
			(*home)[j].Errors += b.Errors
		}
		last = max(last, ts.last)
		for len(res.Timeline) < len(ts.timeline) {
			res.Timeline = append(res.Timeline, TimelineBucket{})
		}
		for i, b := range ts.timeline {
			res.Timeline[i].OK += b.OK
			res.Timeline[i].Errors += b.Errors
		}
		res.History = append(res.History, ts.ops...)
	}
	res.HistoryTruncated = truncated.Load()
	if cfg.Duration <= 0 {
		res.MeasuredSec = max(0, (last - warmEnd).Seconds())
	}
	if res.MeasuredSec > 0 {
		res.Throughput = float64(res.Ops) / res.MeasuredSec
	}
	return res, nil
}
