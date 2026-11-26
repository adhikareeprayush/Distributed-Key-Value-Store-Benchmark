package netem

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// echoServer echoes each line back.
func echoServer(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() { _, _ = io.Copy(c, c) }()
		}
	}()
	return ln.Addr().String()
}

func dial(t *testing.T, l *Link, addr string) net.Conn {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	wc := l.Wrap(c)
	t.Cleanup(func() { wc.Close() })
	return wc
}

func TestRoundTripIsTwiceOneWayDelay(t *testing.T) {
	addr := echoServer(t)
	l := NewLink(10*time.Millisecond, 0, 1)
	c := dial(t, l, addr)
	r := bufio.NewReader(c)

	for i := 0; i < 5; i++ {
		start := time.Now()
		fmt.Fprintf(c, "ping %d\n", i)
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		rtt := time.Since(start)
		if line != fmt.Sprintf("ping %d\n", i) {
			t.Fatalf("bad echo %q", line)
		}
		if rtt < 20*time.Millisecond || rtt > 35*time.Millisecond {
			t.Fatalf("rtt %v, want ~20ms", rtt)
		}
	}
}

func TestJitterPreservesOrder(t *testing.T) {
	addr := echoServer(t)
	l := NewLink(2*time.Millisecond, 2*time.Millisecond, 42)
	c := dial(t, l, addr)
	const n = 300
	go func() {
		for i := 0; i < n; i++ {
			fmt.Fprintf(c, "%d\n", i)
		}
	}()
	r := bufio.NewReader(c)
	for i := 0; i < n; i++ {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(line) != fmt.Sprint(i) {
			t.Fatalf("out of order: got %q want %d", line, i)
		}
	}
}

func TestPartitionHoldsThenDelivers(t *testing.T) {
	addr := echoServer(t)
	l := NewLink(0, 0, 1)
	c := dial(t, l, addr)
	r := bufio.NewReader(c)

	l.Block()
	fmt.Fprintf(c, "held\n")
	got := make(chan string, 1)
	go func() {
		line, _ := r.ReadString('\n')
		got <- line
	}()
	select {
	case line := <-got:
		t.Fatalf("delivered %q across a partition", line)
	case <-time.After(100 * time.Millisecond):
	}
	l.Unblock()
	select {
	case line := <-got:
		if line != "held\n" {
			t.Fatalf("bad echo %q", line)
		}
	case <-time.After(time.Second):
		t.Fatal("message not delivered after heal")
	}
}
