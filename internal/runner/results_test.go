package runner

import (
	"os"
	"path/filepath"
	"testing"
)

// fakeSysCPU builds a /sys/devices/system/cpu-like tree.
func fakeSysCPU(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, v := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// The manifest must see a CPU whose governor differs from cpu0's (on
// 2026-11-28, after the campaign, CPU 11 was found on powersave while cpu0 —
// the only CPU the manifest and the preflight looked at — was on performance).
func TestGovernorSummaryCoversEveryCPU(t *testing.T) {
	files := map[string]string{}
	for _, c := range []string{"0", "1", "2", "10", "11"} {
		files["cpu"+c+"/cpufreq/scaling_governor"] = "performance"
	}
	files["cpu11/cpufreq/scaling_governor"] = "powersave"
	files["cpufreq/policy0/scaling_governor"] = "performance" // not a cpuN directory: ignored
	g, cpus := governorSummary(fakeSysCPU(t, files))
	if g != "performance/powersave" {
		t.Fatalf("governor %q", g)
	}
	if cpus["performance"] != "0,1,2,10" || cpus["powersave"] != "11" {
		t.Fatalf("cpus %v", cpus)
	}

	delete(files, "cpu11/cpufreq/scaling_governor")
	if g, _ := governorSummary(fakeSysCPU(t, files)); g != "performance" {
		t.Fatalf("uniform governor %q", g)
	}
}

func TestBoostState(t *testing.T) {
	for _, tc := range []struct {
		files map[string]string
		want  string
	}{
		{map[string]string{"cpufreq/boost": "0", "cpu0/cpufreq/boost": "0", "cpu1/cpufreq/boost": "0"}, "0"},
		{map[string]string{"cpufreq/boost": "0", "cpu0/cpufreq/boost": "0", "cpu1/cpufreq/boost": "1"}, "mixed"},
		{map[string]string{"cpufreq/boost": "1"}, "1"},
		{map[string]string{"cpu0/cpufreq/boost": "0"}, "0"},
		{map[string]string{"cpu0/cpufreq/boost": "1"}, "1"},
		{map[string]string{"intel_pstate/no_turbo": "1"}, "0"},
		{map[string]string{"intel_pstate/no_turbo": "0"}, "1"},
		{map[string]string{}, ""},
	} {
		if got := boostState(fakeSysCPU(t, tc.files)); got != tc.want {
			t.Errorf("%v: got %q, want %q", tc.files, got, tc.want)
		}
	}
}
