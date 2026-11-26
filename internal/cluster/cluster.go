// Package cluster starts an N-replica cluster inside one process on localhost
// TCP ports. Tests use it to exercise the real gRPC stack and emulated links;
// the benchmark runner instead starts one OS process per replica (cmd/node).
package cluster

import (
	"fmt"
	"net"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/netem"
	"github.com/adhikareeprayush/kv-store/internal/server"
	"google.golang.org/grpc"
)

type Options struct {
	N    int
	Mode string
	// Delay returns the one-way latency of the link between replicas a and b
	// (1-based ids). Nil means no delay.
	Delay  func(a, b uint32) time.Duration
	Jitter time.Duration
	// Netem forces emulated links even with zero delay (needed for partitions).
	Netem bool
	Seed  int64
}

type Cluster struct {
	Opts    Options
	Nodes   []*server.Node
	Addrs   []string
	servers []*grpc.Server
	links   map[[2]uint32]*netem.Link // [from, to] as seen by node "from"
}

func Start(opts Options) (*Cluster, error) {
	c := &Cluster{Opts: opts, links: make(map[[2]uint32]*netem.Link)}
	lis := make([]net.Listener, opts.N)
	for i := range lis {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			c.Stop()
			return nil, err
		}
		lis[i] = l
		c.Addrs = append(c.Addrs, l.Addr().String())
	}
	for i := 0; i < opts.N; i++ {
		self := uint32(i + 1)
		peers := map[uint32]string{}
		links := map[uint32]*netem.Link{}
		for j := 0; j < opts.N; j++ {
			if j == i {
				continue
			}
			peer := uint32(j + 1)
			peers[peer] = c.Addrs[j]
			var d time.Duration
			if opts.Delay != nil {
				d = opts.Delay(self, peer)
			}
			if opts.Netem || d > 0 || opts.Jitter > 0 {
				l := netem.NewLink(d, opts.Jitter, opts.Seed+int64(i*opts.N+j))
				links[peer] = l
				c.links[[2]uint32{self, peer}] = l
			}
		}
		n, err := server.New(server.Config{ID: self, Mode: opts.Mode, Peers: peers, Links: links})
		if err != nil {
			c.Stop()
			return nil, fmt.Errorf("node %d: %w", self, err)
		}
		s := grpc.NewServer(server.ServerOptions()...)
		n.Register(s)
		go func(l net.Listener) { _ = s.Serve(l) }(lis[i])
		c.Nodes = append(c.Nodes, n)
		c.servers = append(c.servers, s)
	}
	return c, nil
}

func (c *Cluster) Stop() {
	for _, s := range c.servers {
		s.Stop()
	}
	for _, n := range c.Nodes {
		n.Close()
	}
}

// Partition blocks every link between a node in group and a node outside it.
func (c *Cluster) Partition(group ...uint32) {
	in := map[uint32]bool{}
	for _, id := range group {
		in[id] = true
	}
	for k, l := range c.links {
		if in[k[0]] != in[k[1]] {
			l.Block()
		}
	}
}

func (c *Cluster) Heal() {
	for _, l := range c.links {
		l.Unblock()
	}
}

// Converged reports whether all replicas hold identical versions for every key
// with the given prefix.
func (c *Cluster) Converged(prefix string) bool {
	ref := c.Nodes[0].Store.Versions(prefix)
	for _, n := range c.Nodes[1:] {
		vs := n.Store.Versions(prefix)
		if len(vs) != len(ref) {
			return false
		}
		for k, v := range ref {
			if vs[k] != v {
				return false
			}
		}
	}
	return true
}

// WaitConverged polls Converged until it holds or timeout elapses, and returns
// how long convergence took.
func (c *Cluster) WaitConverged(prefix string, timeout time.Duration) (time.Duration, bool) {
	start := time.Now()
	for {
		if c.Converged(prefix) {
			return time.Since(start), true
		}
		if time.Since(start) > timeout {
			return time.Since(start), false
		}
		time.Sleep(2 * time.Millisecond)
	}
}
