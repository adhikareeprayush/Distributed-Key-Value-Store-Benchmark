package verify_test

import (
	"context"
	"testing"
	"time"

	"github.com/adhikareeprayush/kv-store/bench"
	"github.com/adhikareeprayush/kv-store/internal/client"
	"github.com/adhikareeprayush/kv-store/internal/cluster"
	"github.com/adhikareeprayush/kv-store/internal/verify"
)

// TestModesDeliverExactlyTheirGuarantees runs the same workload against each
// mode over asymmetric emulated links and checks the recorded histories:
// every mode must satisfy its own model, and the weaker modes must exhibit the
// anomalies the stronger checks catch (negative controls — otherwise the
// checkers would not be discriminating).
func TestModesDeliverExactlyTheirGuarantees(t *testing.T) {
	if testing.Short() {
		t.Skip("end-to-end consistency test")
	}
	delay := func(a, b uint32) time.Duration {
		if (a == 1 && b == 3) || (a == 3 && b == 1) {
			return 25 * time.Millisecond
		}
		return 2 * time.Millisecond
	}
	w := bench.Workload{Name: "e2e", RecordCount: 20, ReadProportion: 0.5, UpdateProportion: 0.25, RMWProportion: 0.25,
		FieldLength: 32, RequestDistribution: "zipfian", ZipfianConstant: 0.99, KeyPrefix: "k"}

	for _, mode := range []string{"eventual", "causal", "strong"} {
		t.Run(mode, func(t *testing.T) {
			c, err := cluster.Start(cluster.Options{N: 3, Mode: mode, Delay: delay, Jitter: time.Millisecond, Seed: 7})
			if err != nil {
				t.Fatal(err)
			}
			defer c.Stop()
			cl, err := client.Dial(mode, c.Addrs)
			if err != nil {
				t.Fatal(err)
			}
			defer cl.Close()

			cfg := bench.RunConfig{Threads: 9, Duration: 1500 * time.Millisecond, History: true, Seed: 3, LoadThreads: 4}
			t0 := time.Now()
			load, err := bench.Load(context.Background(), cl, w, cfg, t0)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := c.WaitConverged("k", 5*time.Second); !ok {
				t.Fatal("no convergence after load")
			}
			res, err := bench.Run(context.Background(), cl, w, cfg, t0)
			if err != nil {
				t.Fatal(err)
			}
			rep := verify.Check(append(load, res.History...), verify.Options{Linearizability: true})
			t.Logf("%s: ops=%d causal=%+v stale=%d/%d lin=%+v ryw=%d mr=%d", mode, rep.Ops,
				rep.Causal.Violations, rep.Staleness.StaleReads, rep.Staleness.EligibleReads,
				*rep.Linearizability, rep.Session.RYWViolations, rep.Session.MRViolations)

			if rep.Causal.ThinAirReads != 0 || rep.Causal.CyclicCOOps != 0 {
				t.Fatalf("impossible anomalies: %+v", rep.Causal)
			}
			switch mode {
			case "strong":
				if !rep.Linearizability.Linearizable || rep.Staleness.StaleReads != 0 || rep.Causal.Violations != 0 {
					t.Fatalf("strong mode is not linearizable: %+v", rep)
				}
			case "causal":
				if rep.Causal.Violations != 0 || rep.Session.RYWViolations != 0 || rep.Session.MRViolations != 0 {
					t.Fatalf("causal mode violated causality: %+v", rep.Causal)
				}
				if rep.Staleness.StaleReads == 0 || rep.Linearizability.Illegal == 0 {
					t.Fatalf("causal mode should still show stale reads under 25ms links")
				}
			case "eventual":
				if rep.Causal.Violations == 0 {
					t.Fatalf("eventual mode should show causal anomalies with asymmetric links")
				}
			}
			if _, ok := c.WaitConverged("k", 5*time.Second); !ok {
				t.Fatal("replicas did not converge after the run")
			}
		})
	}
}
