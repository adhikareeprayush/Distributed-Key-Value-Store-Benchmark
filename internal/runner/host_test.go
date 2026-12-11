package runner

import (
	"os/exec"
	"testing"
	"time"
)

func burn(d time.Duration) {
	end := time.Now().Add(d)
	x := 0
	for time.Now().Before(end) {
		x++
	}
	_ = x
}

// The probe must charge this process's CPU time to the runner and a busy
// foreign process to "other".
func TestHostProbeAttributesCPU(t *testing.T) {
	if _, ok := readCPUTimes(); !ok {
		t.Skip("no /proc/stat")
	}
	p := startHostProbe(nil)
	burn(300 * time.Millisecond)
	h := p.finish(0)
	if h.SelfSec < 0.2 {
		t.Fatalf("self CPU %.3fs after burning 0.3s", h.SelfSec)
	}
	if h.BusySec < h.SelfSec-0.05 {
		t.Fatalf("machine busy %.3fs < own CPU %.3fs", h.BusySec, h.SelfSec)
	}
	if h.OtherSec < -0.05 {
		t.Fatalf("other programs' CPU %.3fs is negative (busy %.3fs, self %.3fs)", h.OtherSec, h.BusySec, h.SelfSec)
	}
	if h.Accounting != "idle" || h.Governors == "" {
		t.Fatalf("accounting %q governors %q", h.Accounting, h.Governors)
	}

	p = startHostProbe(nil)
	cmd := exec.Command("sh", "-c", "while :; do :; done")
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	time.Sleep(600 * time.Millisecond)
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	h = p.finish(0)
	if h.OtherSec < 0.4 {
		t.Fatalf("a busy foreign process for 0.6s counted as %.3fs other CPU", h.OtherSec)
	}
	if h.OtherCores < 0.6 || h.WindowSec < 0.6 {
		t.Fatalf("other cores %.2f over %.2fs", h.OtherCores, h.WindowSec)
	}
}

func TestReplicaCPUs(t *testing.T) {
	if got := replicaCPUs(3, false); got != nil {
		t.Fatalf("unpinned: %v", got)
	}
	got := replicaCPUs(3, true)
	want := []int{2, 3, 4, 5, 6, 7}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%v, want %v", got, want)
		}
	}
}
