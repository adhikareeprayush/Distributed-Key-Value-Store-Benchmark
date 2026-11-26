package cluster

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/client"
	"github.com/adhikareeprayush/kv-store/internal/replication"
)

func start(t *testing.T, opts Options) (*Cluster, *client.Cluster) {
	t.Helper()
	c, err := Start(opts)
	if err != nil {
		t.Fatal(err)
	}
	cl, err := client.Dial(opts.Mode, c.Addrs)
	if err != nil {
		c.Stop()
		t.Fatal(err)
	}
	t.Cleanup(func() { cl.Close(); c.Stop() })
	if err := cl.WaitReady(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	return c, cl
}

func uniform(d time.Duration) func(a, b uint32) time.Duration {
	return func(uint32, uint32) time.Duration { return d }
}

func ctxT(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestReplicationAndConvergenceAllModes(t *testing.T) {
	for _, mode := range replication.Modes {
		t.Run(mode, func(t *testing.T) {
			c, cl := start(t, Options{N: 3, Mode: mode})
			ctx := ctxT(t)
			for i := 0; i < 3; i++ {
				s := cl.NewSession(i, client.Sticky, int64(i))
				for k := 0; k < 50; k++ {
					if _, err := s.Put(ctx, fmt.Sprintf("k%d", k), []byte(fmt.Sprintf("n%d-%d", i, k))); err != nil {
						t.Fatal(err)
					}
				}
			}
			if _, ok := c.WaitConverged("k", 5*time.Second); !ok {
				t.Fatal("replicas did not converge")
			}
			// Every replica returns the same value for every key.
			for k := 0; k < 50; k++ {
				var first string
				for i := 0; i < 3; i++ {
					r, err := cl.NewSession(i, client.Sticky, 9).Get(ctx, fmt.Sprintf("k%d", k))
					if err != nil || !r.Found {
						t.Fatalf("get k%d on %d: found=%v err=%v", k, i, r.Found, err)
					}
					if i == 0 {
						first = string(r.Value)
					} else if string(r.Value) != first {
						t.Fatalf("k%d differs across replicas: %q vs %q", k, first, r.Value)
					}
				}
			}
		})
	}
}

// A delete replicates like a write: afterwards the key is gone on every replica,
// and the tombstone keeps an older write from bringing it back.
func TestDeleteAllModes(t *testing.T) {
	for _, mode := range replication.Modes {
		t.Run(mode, func(t *testing.T) {
			c, cl := start(t, Options{N: 3, Mode: mode})
			ctx := ctxT(t)
			s := cl.NewSession(0, client.Sticky, 1)
			if _, err := s.Put(ctx, "del-k", []byte("v")); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Delete(ctx, "del-k"); err != nil {
				t.Fatal(err)
			}
			if _, ok := c.WaitConverged("del-", 5*time.Second); !ok {
				t.Fatal("replicas did not converge after delete")
			}
			for i := 0; i < 3; i++ {
				r, err := cl.NewSession(i, client.Sticky, 2).Get(ctx, "del-k")
				if err != nil {
					t.Fatal(err)
				}
				if r.Found {
					t.Fatalf("replica %d still returns a deleted key", i+1)
				}
			}
		})
	}
}

// A write that has completed must be visible to a read that starts afterwards
// on any replica — true for strong (linearizable), false for eventual/causal
// when links are slow.
func TestReadAfterCompletedWriteOnOtherReplica(t *testing.T) {
	for _, mode := range replication.Modes {
		t.Run(mode, func(t *testing.T) {
			_, cl := start(t, Options{N: 3, Mode: mode, Delay: uniform(20 * time.Millisecond)})
			ctx := ctxT(t)
			writer := cl.NewSession(0, client.Sticky, 1)
			reader := cl.NewSession(2, client.Sticky, 2)
			stale := 0
			for i := 0; i < 5; i++ {
				key := fmt.Sprintf("raw-%d", i)
				if _, err := writer.Put(ctx, key, []byte("v")); err != nil {
					t.Fatal(err)
				}
				r, err := reader.Get(ctx, key)
				if err != nil {
					t.Fatal(err)
				}
				if !r.Found {
					stale++
				}
			}
			switch mode {
			case "strong":
				if stale != 0 {
					t.Fatalf("strong mode returned %d stale reads", stale)
				}
			default:
				if stale == 0 {
					t.Fatalf("%s mode with 20ms links should expose stale reads", mode)
				}
			}
		})
	}
}

// Classic causal anomaly: A writes x at node 1; B reads x at node 2 and then
// writes y; C at node 3 sees y but not x. The 1→3 link is slow, so in eventual
// mode y overtakes x at node 3. Causal mode must hold y until x arrives.
func TestCausalAnomalyUnderAsymmetricLinks(t *testing.T) {
	slow13 := func(a, b uint32) time.Duration {
		if (a == 1 && b == 3) || (a == 3 && b == 1) {
			return 60 * time.Millisecond
		}
		return time.Millisecond
	}
	for _, mode := range []string{"eventual", "causal"} {
		t.Run(mode, func(t *testing.T) {
			_, cl := start(t, Options{N: 3, Mode: mode, Delay: slow13})
			ctx := ctxT(t)
			violations := 0
			const trials = 5
			for i := 0; i < trials; i++ {
				x, y := fmt.Sprintf("x%d", i), fmt.Sprintf("y%d", i)
				a := cl.NewSession(0, client.Sticky, 1)
				b := cl.NewSession(1, client.Sticky, 2)
				c := cl.NewSession(2, client.Sticky, 3)
				if _, err := a.Put(ctx, x, []byte("x")); err != nil {
					t.Fatal(err)
				}
				for { // B waits until x is visible at node 2, then writes y
					r, err := b.Get(ctx, x)
					if err != nil {
						t.Fatal(err)
					}
					if r.Found {
						break
					}
					time.Sleep(time.Millisecond)
				}
				if _, err := b.Put(ctx, y, []byte("y")); err != nil {
					t.Fatal(err)
				}
				for { // C polls y at node 3; once seen, x must be visible too
					r, err := c.Get(ctx, y)
					if err != nil {
						t.Fatal(err)
					}
					if r.Found {
						rx, err := c.Get(ctx, x)
						if err != nil {
							t.Fatal(err)
						}
						if !rx.Found {
							violations++
						}
						break
					}
					time.Sleep(time.Millisecond)
				}
			}
			if mode == "causal" && violations != 0 {
				t.Fatalf("causal mode: %d/%d causal violations", violations, trials)
			}
			if mode == "eventual" && violations == 0 {
				t.Fatalf("eventual mode should exhibit the anomaly under asymmetric links")
			}
			t.Logf("%s: %d/%d trials saw y without x", mode, violations, trials)
		})
	}
}

// A client that switches replicas must still read its own writes in causal
// mode (the replica waits for the client's context); eventual mode may not.
func TestReadYourWritesAcrossReplicas(t *testing.T) {
	for _, mode := range []string{"eventual", "causal"} {
		t.Run(mode, func(t *testing.T) {
			_, cl := start(t, Options{N: 3, Mode: mode, Delay: uniform(15 * time.Millisecond)})
			ctx := ctxT(t)
			missed := 0
			for i := 0; i < 5; i++ {
				w := cl.NewSession(0, client.Sticky, int64(i))
				key := fmt.Sprintf("ryw-%d", i)
				if _, err := w.Put(ctx, key, []byte("mine")); err != nil {
					t.Fatal(err)
				}
				w.SetHome(1) // same client, now routed to another replica
				r, err := w.Get(ctx, key)
				if err != nil {
					t.Fatal(err)
				}
				if !r.Found {
					missed++
				}
			}
			if mode == "causal" && missed != 0 {
				t.Fatalf("causal mode broke read-your-writes %d times", missed)
			}
			if mode == "eventual" && missed == 0 {
				t.Fatal("eventual mode should miss own writes on a lagging replica")
			}
		})
	}
}

// During a partition that isolates node 3, strong mode stays available on the
// majority side but not on node 3; eventual mode accepts writes everywhere.
// After the heal, every mode converges.
func TestPartitionAvailabilityAndHeal(t *testing.T) {
	for _, mode := range replication.Modes {
		t.Run(mode, func(t *testing.T) {
			c, cl := start(t, Options{N: 3, Mode: mode, Netem: true})
			c.Partition(3)
			maj := cl.NewSession(0, client.Sticky, 1)
			min := cl.NewSession(2, client.Sticky, 2)

			ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
			_, errMaj := maj.Put(ctx, "p-maj", []byte("a"))
			cancel()
			ctx, cancel = context.WithTimeout(context.Background(), 300*time.Millisecond)
			_, errMin := min.Put(ctx, "p-min", []byte("b"))
			cancel()

			if errMaj != nil {
				t.Fatalf("majority side should stay available: %v", errMaj)
			}
			if mode == "strong" && errMin == nil {
				t.Fatal("strong write on the isolated replica must not succeed")
			}
			if mode != "strong" && errMin != nil {
				t.Fatalf("%s write on the isolated replica should succeed: %v", mode, errMin)
			}

			c.Heal()
			if took, ok := c.WaitConverged("p-", 5*time.Second); !ok {
				t.Fatal("did not converge after heal")
			} else {
				t.Logf("%s converged %v after heal", mode, took)
			}
		})
	}
}
