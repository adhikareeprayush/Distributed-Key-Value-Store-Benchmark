package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Host is what the whole machine did during a run's measured window (from the
// metrics reset to the scrape, i.e. warm-up plus measurement).
//
// OtherCores is the CPU time of every process except the runner and its
// replicas, divided by the window: it measures interference from other
// programs. It is computed from precise idle time — machine capacity minus
// idle, iowait, interrupt and steal time minus our processes' CPU time —
// because tick-sampled busy time misses short bursts of work on a tickless
// kernel (campaign-2026-11-28 used it and came out negative). Accounting
// names the method; analysis uses only "idle".
//
// MHzMean and TempMaxC (sampled every second) show frequency drift and
// throttling; Governors and MaxMHz (read at the start) show whether anything
// changed the CPU settings during the campaign.
type Host struct {
	WindowSec   float64 `json:"window_sec"`
	CapacitySec float64 `json:"capacity_sec"` // window × online CPUs
	IdleSec     float64 `json:"idle_sec"`     // idle + iowait
	IRQSec      float64 `json:"irq_sec"`      // irq + softirq + steal
	BusySec     float64 `json:"busy_sec"`     // capacity - idle - irq: all processes
	SelfSec     float64 `json:"self_sec"`     // the runner (load generator, loader)
	NodesSec    float64 `json:"nodes_sec"`    // the replicas
	OtherSec    float64 `json:"other_sec"`    // BusySec - SelfSec - NodesSec
	OtherCores  float64 `json:"other_cores"`
	Accounting  string  `json:"accounting"`
	MHzMean     float64 `json:"mhz_mean,omitempty"`
	MHzSamples  int     `json:"mhz_samples,omitempty"`
	TempMaxC    float64 `json:"temp_max_c,omitempty"`
	Governors   string  `json:"governors,omitempty"` // e.g. "performance" or "performance:15 powersave:1"
	MaxMHz      float64 `json:"max_mhz,omitempty"`   // lowest scaling_max_freq of the sampled CPUs
}

// userHZ is the unit of /proc/stat (USER_HZ, 100 on every Linux architecture
// Go supports).
const userHZ = 100

type cpuTimes struct {
	at        time.Time
	idle, irq time.Duration
}

type hostProbe struct {
	start  cpuTimes
	self   time.Duration
	ncpu   int
	stop   chan struct{}
	wg     sync.WaitGroup
	mu     sync.Mutex
	mhzSum float64
	mhzN   int
	tmax   float64
	gov    string
	maxMHz float64
}

// startHostProbe samples machine and runner CPU time, reads the CPU settings
// and starts sampling the frequency of cpus (logical CPU numbers; nil = all)
// and the processor temperature once per second. It returns nil where
// /proc/stat is unavailable.
func startHostProbe(cpus []int) *hostProbe {
	t, ok := readCPUTimes()
	if !ok {
		return nil
	}
	p := &hostProbe{start: t, self: selfCPU(), ncpu: SystemCPUs(), stop: make(chan struct{}),
		gov: governors(), maxMHz: maxMHz(cpus)}
	freq := freqFiles(cpus)
	temp := tempFile()
	if len(freq) > 0 || temp != "" {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			tick := time.NewTicker(time.Second)
			defer tick.Stop()
			for {
				select {
				case <-p.stop:
					return
				case <-tick.C:
					mhz, okF := meanMHz(freq)
					c, okT := readMilli(temp)
					p.mu.Lock()
					if okF {
						p.mhzSum += mhz
						p.mhzN++
					}
					if okT && c > p.tmax {
						p.tmax = c
					}
					p.mu.Unlock()
				}
			}
		}()
	}
	return p
}

// finish ends the window; nodesSec is the replicas' CPU time over the same
// window (their metrics were reset when the probe started).
func (p *hostProbe) finish(nodesSec float64) *Host {
	if p == nil {
		return nil
	}
	close(p.stop)
	p.wg.Wait()
	end, ok := readCPUTimes()
	if !ok {
		return nil
	}
	win := end.at.Sub(p.start.at)
	h := &Host{
		WindowSec:   win.Seconds(),
		CapacitySec: win.Seconds() * float64(p.ncpu),
		IdleSec:     (end.idle - p.start.idle).Seconds(),
		IRQSec:      (end.irq - p.start.irq).Seconds(),
		SelfSec:     (selfCPU() - p.self).Seconds(),
		NodesSec:    nodesSec,
		Accounting:  "idle",
		Governors:   p.gov,
		MaxMHz:      p.maxMHz,
		TempMaxC:    p.tmax,
	}
	h.BusySec = h.CapacitySec - h.IdleSec - h.IRQSec
	h.OtherSec = h.BusySec - h.SelfSec - h.NodesSec
	if h.WindowSec > 0 {
		h.OtherCores = h.OtherSec / h.WindowSec
	}
	if p.mhzN > 0 {
		h.MHzMean, h.MHzSamples = p.mhzSum/float64(p.mhzN), p.mhzN
	}
	return h
}

// readCPUTimes reads idle+iowait and irq+softirq+steal of all CPUs from
// /proc/stat, with the time of the read. On a tickless kernel idle time is
// measured exactly (not sampled by the tick), and with IRQ time accounting
// so is interrupt time; process CPU time excludes interrupt time.
func readCPUTimes() (cpuTimes, bool) {
	at := time.Now()
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuTimes{}, false
	}
	line, _, _ := strings.Cut(string(b), "\n")
	f := strings.Fields(line)
	if len(f) < 9 || f[0] != "cpu" {
		return cpuTimes{}, false
	}
	v := make([]uint64, 8) // user nice system idle iowait irq softirq steal
	for i := range v {
		x, err := strconv.ParseUint(f[i+1], 10, 64)
		if err != nil {
			return cpuTimes{}, false
		}
		v[i] = x
	}
	d := func(ticks uint64) time.Duration { return time.Duration(ticks) * time.Second / userHZ }
	return cpuTimes{at: at, idle: d(v[3] + v[4]), irq: d(v[5] + v[6] + v[7])}, true
}

func selfCPU() time.Duration {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func allCPUs() []int {
	var cpus []int
	for i := 0; i < SystemCPUs(); i++ {
		cpus = append(cpus, i)
	}
	return cpus
}

// freqFiles prefers cpuinfo_avg_freq (hardware average since the last read,
// Linux ≥ 6.15) over scaling_cur_freq.
func freqFiles(cpus []int) []string {
	if cpus == nil {
		cpus = allCPUs()
	}
	var files []string
	for _, c := range cpus {
		for _, name := range []string{"cpuinfo_avg_freq", "scaling_cur_freq"} {
			f := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/%s", c, name)
			if _, err := os.Stat(f); err == nil {
				files = append(files, f)
				break
			}
		}
	}
	return files
}

func meanMHz(files []string) (float64, bool) {
	if len(files) == 0 {
		return 0, false
	}
	var sum float64
	for _, f := range files {
		khz, err := strconv.ParseFloat(readFirstLine(f), 64)
		if err != nil {
			return 0, false
		}
		sum += khz / 1000
	}
	return sum / float64(len(files)), true
}

// governors summarises scaling_governor over all CPUs: "performance" when
// uniform, else "performance:15 powersave:1".
func governors() string {
	count := map[string]int{}
	for _, c := range allCPUs() {
		if g := readFirstLine(fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/scaling_governor", c)); g != "" {
			count[g]++
		}
	}
	if len(count) == 1 {
		for g := range count {
			return g
		}
	}
	var parts []string
	for g, n := range count {
		parts = append(parts, fmt.Sprintf("%s:%d", g, n))
	}
	sort.Strings(parts)
	return strings.Join(parts, " ")
}

// maxMHz returns the lowest scaling_max_freq of cpus (nil = all), 0 if unknown.
func maxMHz(cpus []int) float64 {
	if cpus == nil {
		cpus = allCPUs()
	}
	low := 0.0
	for _, c := range cpus {
		khz, err := strconv.ParseFloat(readFirstLine(fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/scaling_max_freq", c)), 64)
		if err == nil && (low == 0 || khz/1000 < low) {
			low = khz / 1000
		}
	}
	return low
}

// tempFile finds the processor temperature sensor (AMD k10temp/zenpower Tctl,
// Intel coretemp package), "" if none.
func tempFile() string {
	dirs, _ := filepath.Glob("/sys/class/hwmon/hwmon*")
	for _, d := range dirs {
		switch readFirstLine(filepath.Join(d, "name")) {
		case "k10temp", "zenpower", "coretemp":
			f := filepath.Join(d, "temp1_input")
			if _, err := os.Stat(f); err == nil {
				return f
			}
		}
	}
	return ""
}

// readMilli reads a sysfs value in thousandths (°C × 1000) as a float.
func readMilli(path string) (float64, bool) {
	if path == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(readFirstLine(path), 64)
	if err != nil {
		return 0, false
	}
	return v / 1000, true
}

// replicaCPUs lists the logical CPUs the replicas are pinned to (nil if they
// are not pinned).
func replicaCPUs(nodes int, pinned bool) []int {
	if !pinned {
		return nil
	}
	var cpus []int
	for i := 1; i <= nodes; i++ {
		cpus = append(cpus, 2*i, 2*i+1) // see nodeCPUs
	}
	return cpus
}
