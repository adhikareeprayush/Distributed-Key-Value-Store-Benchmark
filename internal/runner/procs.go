package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/metrics"
)

// Replica ports sit below Linux's ephemeral range (32768–60999): a port inside
// it can be taken by an outgoing connection and make a replica fail to bind.
const (
	grpcBase  = 27051
	adminBase = 28051
)

// procCluster is a set of cmd/node processes on localhost.
type procCluster struct {
	spec   RunSpec
	addrs  []string // gRPC
	admins []string // admin HTTP base URLs
	cmds   []*exec.Cmd
	done   []chan struct{} // closed when the matching process exits
	http   *http.Client
}

// nodeCPUs returns the logical CPUs of physical core i (1-based) — on this
// machine logical CPUs 2k and 2k+1 are SMT siblings of core k. Core 0 is left
// to the OS; the load generator uses the cores after the replicas.
func nodeCPUs(i int) string { return fmt.Sprintf("%d,%d", 2*i, 2*i+1) }

// SystemCPUs returns the number of online logical CPUs of the machine. Unlike
// runtime.NumCPU it ignores this process's affinity mask, so it stays correct
// inside the re-executed (pinned) runner.
func SystemCPUs() int {
	b, err := os.ReadFile("/sys/devices/system/cpu/online")
	if err != nil {
		return runtime.NumCPU()
	}
	n := 0
	for _, part := range strings.Split(strings.TrimSpace(string(b)), ",") {
		lo, hi, isRange := strings.Cut(part, "-")
		a, err1 := strconv.Atoi(lo)
		z := a
		var err2 error
		if isRange {
			z, err2 = strconv.Atoi(hi)
		}
		if err1 != nil || err2 != nil {
			return runtime.NumCPU()
		}
		n += z - a + 1
	}
	return n
}

// ClientCPUs returns the CPU list for the load generator when n replicas are pinned.
func ClientCPUs(n int) string {
	first, last := 2*(n+1), SystemCPUs()-1
	if first > last {
		return ""
	}
	return fmt.Sprintf("%d-%d", first, last)
}

// CanPin reports whether n replicas plus a client fit on this machine's cores.
func CanPin(n int) bool {
	if _, err := exec.LookPath("taskset"); err != nil {
		return false
	}
	return 2*(n+2) <= SystemCPUs()
}

func startCluster(ctx context.Context, bin string, s RunSpec, seed int64, dir string) (*procCluster, error) {
	pc := &procCluster{spec: s, http: &http.Client{Timeout: 10 * time.Second}}
	var members []string
	for i := 1; i <= s.Nodes; i++ {
		addr := fmt.Sprintf("127.0.0.1:%d", grpcBase+i-1)
		pc.addrs = append(pc.addrs, addr)
		pc.admins = append(pc.admins, fmt.Sprintf("http://127.0.0.1:%d", adminBase+i-1))
		members = append(members, fmt.Sprintf("%d=%s", i, addr))
	}
	pin := s.Pin && CanPin(s.Nodes)
	for i := 1; i <= s.Nodes; i++ {
		var linkDelays []string
		for j := 1; j <= s.Nodes; j++ {
			if j != i {
				linkDelays = append(linkDelays, fmt.Sprintf("%d=%s", j, s.LinkDelay(uint32(i), uint32(j))))
			}
		}
		args := []string{
			"--id=" + fmt.Sprint(i), "--mode=" + s.Mode,
			"--cluster=" + strings.Join(members, ","),
			"--admin=" + strings.TrimPrefix(pc.admins[i-1], "http://"),
			"--link-delay=" + strings.Join(linkDelays, ","),
			"--jitter=" + s.Jitter.D().String(),
			fmt.Sprintf("--seed=%d", seed),
		}
		if s.Partition != "" {
			args = append(args, "--netem")
		}
		if s.ClockSkew != 0 && i == s.Nodes {
			args = append(args, "--clock-skew="+s.ClockSkew.D().String())
		}
		name := bin
		if pin {
			args = append([]string{"-c", nodeCPUs(i), bin}, args...)
			name = "taskset"
		}
		cmd := exec.Command(name, args...)
		cmd.Env = append(os.Environ(), "GOMAXPROCS=2")
		logf, err := os.Create(filepath.Join(dir, fmt.Sprintf("node%d.log", i)))
		if err != nil {
			pc.stop()
			return nil, err
		}
		cmd.Stdout, cmd.Stderr = logf, logf
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if err := cmd.Start(); err != nil {
			logf.Close()
			pc.stop()
			return nil, fmt.Errorf("start node %d: %w", i, err)
		}
		done := make(chan struct{})
		pc.cmds = append(pc.cmds, cmd)
		pc.done = append(pc.done, done)
		go func() { _ = cmd.Wait(); logf.Close(); close(done) }()
	}
	// Wait for admin endpoints.
	deadline := time.Now().Add(15 * time.Second)
	for _, a := range pc.admins {
		for {
			resp, err := pc.http.Get(a + "/healthz")
			if err == nil {
				resp.Body.Close()
				break
			}
			if time.Now().After(deadline) || ctx.Err() != nil {
				pc.stop()
				return nil, fmt.Errorf("replica %s did not start: %v", a, err)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	return pc, nil
}

func (pc *procCluster) stop() {
	for _, c := range pc.cmds {
		if c.Process != nil {
			_ = syscall.Kill(-c.Process.Pid, syscall.SIGTERM)
		}
	}
	timeout := time.NewTimer(3 * time.Second)
	defer timeout.Stop()
	for i := range pc.cmds {
		select {
		case <-pc.done[i]:
			continue
		case <-timeout.C:
		}
		for j := i; j < len(pc.cmds); j++ { // stragglers: kill and reap
			_ = syscall.Kill(-pc.cmds[j].Process.Pid, syscall.SIGKILL)
			<-pc.done[j]
		}
		break
	}
	// Give the kernel a moment to release the listening ports.
	time.Sleep(200 * time.Millisecond)
}

func (pc *procCluster) post(i int, path string) error {
	resp, err := pc.http.Post(pc.admins[i]+path, "text/plain", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%s%s: %s", pc.admins[i], path, strings.TrimSpace(string(b)))
	}
	return nil
}

func (pc *procCluster) getJSON(i int, path string, v any) error {
	resp, err := pc.http.Get(pc.admins[i] + path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(v)
}

func (pc *procCluster) resetMetrics() error {
	for i := range pc.admins {
		if err := pc.post(i, "/metrics/reset"); err != nil {
			return err
		}
	}
	return nil
}

func (pc *procCluster) metrics() ([]metrics.NodeSnapshot, error) {
	out := make([]metrics.NodeSnapshot, len(pc.admins))
	for i := range pc.admins {
		if err := pc.getJSON(i, "/metrics", &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// converged reports whether every replica holds identical versions for prefix.
func (pc *procCluster) converged(prefix string) (bool, error) {
	var ref map[string]string
	for i := range pc.admins {
		var st map[string]string
		if err := pc.getJSON(i, "/state?prefix="+prefix, &st); err != nil {
			return false, err
		}
		if i == 0 {
			ref = st
			continue
		}
		if len(st) != len(ref) {
			return false, nil
		}
		for k, v := range ref {
			if st[k] != v {
				return false, nil
			}
		}
	}
	return true, nil
}

// waitConverged polls until convergence and returns the time it took (-1 on timeout).
func (pc *procCluster) waitConverged(prefix string, timeout time.Duration) time.Duration {
	start := time.Now()
	for time.Since(start) < timeout {
		if ok, err := pc.converged(prefix); err == nil && ok {
			return time.Since(start)
		}
		time.Sleep(5 * time.Millisecond)
	}
	return -1
}

// partition isolates node (1-based) from every other replica.
func (pc *procCluster) partition(node uint32) error {
	var others []string
	for i := 1; i <= len(pc.admins); i++ {
		if uint32(i) != node {
			others = append(others, fmt.Sprint(i))
			if err := pc.post(i-1, fmt.Sprintf("/partition?peers=%d", node)); err != nil {
				return err
			}
		}
	}
	return pc.post(int(node)-1, "/partition?peers="+strings.Join(others, ","))
}

func (pc *procCluster) heal() error {
	for i := range pc.admins {
		if err := pc.post(i, "/heal"); err != nil {
			return err
		}
	}
	return nil
}
