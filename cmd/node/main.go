// Command node runs one replica.
//
//	node --id=1 --mode=causal \
//	     --cluster=1=localhost:50051,2=localhost:50052,3=localhost:50053 \
//	     --admin=localhost:60051 --delay=5ms --jitter=1ms
//
// --delay/--jitter emulate the one-way latency of every link to a peer;
// --link-delay overrides it per peer (e.g. 2=10ms,3=40ms). --netem forces
// emulated links with zero delay so the runner can inject partitions.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/hlc"
	"github.com/adhikareeprayush/kv-store/internal/netem"
	"github.com/adhikareeprayush/kv-store/internal/replication"
	"github.com/adhikareeprayush/kv-store/internal/server"
	"google.golang.org/grpc"
)

func main() {
	id := flag.Uint("id", 1, "Replica id (1-based); must appear in --cluster")
	mode := flag.String("mode", "eventual", "Consistency mode: eventual | causal | strong")
	clusterSpec := flag.String("cluster", "1=localhost:50051,2=localhost:50052,3=localhost:50053", "Comma-separated id=host:port for every replica")
	listen := flag.String("listen", "", "gRPC listen address (default: :<port of own --cluster entry>)")
	admin := flag.String("admin", "", "Admin HTTP address for metrics, state, partitions and pprof (e.g. localhost:60051)")
	delay := flag.Duration("delay", 0, "Emulated one-way latency on every link to a peer")
	jitter := flag.Duration("jitter", 0, "Emulated uniform jitter (±) on every link")
	linkDelays := flag.String("link-delay", "", "Per-peer one-way latency overrides, e.g. 2=10ms,3=40ms")
	forceNetem := flag.Bool("netem", false, "Use emulated links even with zero delay (enables partitions)")
	skew := flag.Duration("clock-skew", 0, "Offset added to this replica's physical clock (clock-skew experiments)")
	seed := flag.Int64("seed", 1, "Seed for link jitter")
	flag.Parse()

	if !contains(replication.Modes, *mode) {
		log.Fatalf("invalid --mode %q: must be one of %v", *mode, replication.Modes)
	}
	members, err := parseCluster(*clusterSpec)
	if err != nil {
		log.Fatalf("--cluster: %v", err)
	}
	self := uint32(*id)
	selfAddr, ok := members[self]
	if !ok {
		log.Fatalf("--id=%d not in --cluster", self)
	}
	perPeer, err := parseDurations(*linkDelays)
	if err != nil {
		log.Fatalf("--link-delay: %v", err)
	}

	peers := map[uint32]string{}
	links := map[uint32]*netem.Link{}
	for pid, addr := range members {
		if pid == self {
			continue
		}
		peers[pid] = addr
		d := *delay
		if v, ok := perPeer[pid]; ok {
			d = v
		}
		if *forceNetem || d > 0 || *jitter > 0 {
			links[pid] = netem.NewLink(d, *jitter, *seed*1000+int64(self)*31+int64(pid))
		}
	}

	var clk *hlc.Clock
	if *skew != 0 {
		off := skew.Nanoseconds()
		clk = hlc.NewWithSource(self, func() int64 { return time.Now().UnixNano() + off })
	}

	node, err := server.New(server.Config{ID: self, Mode: *mode, Peers: peers, Links: links, Clock: clk})
	if err != nil {
		log.Fatalf("start node: %v", err)
	}

	addr := *listen
	if addr == "" {
		_, port, err := net.SplitHostPort(selfAddr)
		if err != nil {
			log.Fatalf("bad address %q: %v", selfAddr, err)
		}
		addr = ":" + port
	}
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	grpcServer := grpc.NewServer(server.ServerOptions()...)
	node.Register(grpcServer)
	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("serve: %v", err)
		}
	}()

	if *admin != "" {
		mux := http.NewServeMux()
		mux.Handle("/debug/pprof/", http.DefaultServeMux)
		mux.Handle("/", node.AdminHandler())
		go func() {
			if err := http.ListenAndServe(*admin, mux); err != nil {
				log.Fatalf("admin server: %v", err)
			}
		}()
	}

	fmt.Printf("node %d up: mode=%s listen=%s admin=%s peers=%v links=%d delay=%s jitter=%s\n",
		self, *mode, addr, *admin, peers, len(links), *delay, *jitter)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	grpcServer.Stop()
	node.Close()
}

func parseCluster(raw string) (map[uint32]string, error) {
	out := map[uint32]string{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			return nil, fmt.Errorf("entry %q: want id=host:port", part)
		}
		n, err := strconv.ParseUint(k, 10, 32)
		if err != nil || n == 0 {
			return nil, fmt.Errorf("entry %q: bad id", part)
		}
		out[uint32(n)] = v
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty cluster")
	}
	return out, nil
}

func parseDurations(raw string) (map[uint32]time.Duration, error) {
	out := map[uint32]time.Duration{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			return nil, fmt.Errorf("entry %q: want id=duration", part)
		}
		n, err := strconv.ParseUint(k, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("entry %q: bad id", part)
		}
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("entry %q: %v", part, err)
		}
		out[uint32(n)] = d
	}
	return out, nil
}

func contains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}
