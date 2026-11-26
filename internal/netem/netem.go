// Package netem emulates wide-area links between replicas in user space.
//
// A Link wraps the net.Conn of one inter-node connection and delays every
// chunk of bytes in both directions by a one-way latency plus optional uniform
// jitter (±Jitter, like tc-netem's default). Delivery stays in order, as on a
// TCP connection: a chunk is never delivered before the chunk sent ahead of it.
// Because the wrapper sits under gRPC, every RPC and stream message — data,
// acks, quorum replies, HTTP/2 control frames — pays the emulated latency, so a
// request/response costs one emulated RTT (2 × one-way delay).
//
// A Link can also be blocked to emulate a network partition: bytes queue up
// and are delivered after Unblock, as TCP retransmission would after a heal.
package netem

import (
	"context"
	"errors"
	"io"
	"math/rand"
	"net"
	"sync"
	"time"
)

// Link holds the emulated properties of a (symmetric) link to one peer. All
// connections wrapped by the same Link share its settings.
type Link struct {
	mu      sync.Mutex
	delay   time.Duration
	jitter  time.Duration
	rng     *rand.Rand
	blocked bool
	unblock chan struct{} // closed when the link is unblocked
}

func NewLink(delay, jitter time.Duration, seed int64) *Link {
	return &Link{delay: delay, jitter: jitter, rng: rand.New(rand.NewSource(seed)), unblock: closedChan()}
}

func closedChan() chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

// Set changes the delay and jitter for chunks sent from now on.
func (l *Link) Set(delay, jitter time.Duration) {
	l.mu.Lock()
	l.delay, l.jitter = delay, jitter
	l.mu.Unlock()
}

func (l *Link) Delay() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.delay
}

// Block partitions the link: nothing is delivered until Unblock.
func (l *Link) Block() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.blocked {
		l.blocked = true
		l.unblock = make(chan struct{})
	}
}

func (l *Link) Unblock() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.blocked {
		l.blocked = false
		close(l.unblock)
	}
}

func (l *Link) Blocked() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.blocked
}

// sample returns the one-way latency for the next chunk.
func (l *Link) sample() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	d := l.delay
	if l.jitter > 0 {
		d += time.Duration(l.rng.Int63n(int64(2*l.jitter)+1)) - l.jitter
	}
	return max(d, 0)
}

// waitDeliverable blocks until t has passed and the link is not partitioned.
func (l *Link) waitDeliverable(t time.Time, done <-chan struct{}) bool {
	for {
		if d := time.Until(t); d > 0 {
			timer := time.NewTimer(d)
			select {
			case <-timer.C:
			case <-done:
				timer.Stop()
				return false
			}
		}
		l.mu.Lock()
		ch := l.unblock
		l.mu.Unlock()
		select {
		case <-ch:
			return true
		case <-done:
			return false
		}
	}
}

// Dialer returns a gRPC context dialer whose connections pass through l.
func (l *Link) Dialer() func(ctx context.Context, addr string) (net.Conn, error) {
	return func(ctx context.Context, addr string) (net.Conn, error) {
		var d net.Dialer
		c, err := d.DialContext(ctx, "tcp", addr)
		if err != nil {
			return nil, err
		}
		return l.Wrap(c), nil
	}
}

type chunk struct {
	data []byte
	at   time.Time
	err  error
}

const queueDepth = 1 << 14

// Wrap returns a connection whose reads and writes are both delayed by l.
func (l *Link) Wrap(c net.Conn) net.Conn {
	dc := &delayConn{
		Conn:   c,
		link:   l,
		writeQ: make(chan chunk, queueDepth),
		readQ:  make(chan chunk, queueDepth),
		done:   make(chan struct{}),
	}
	go dc.writeLoop()
	go dc.readLoop()
	return dc
}

var errClosed = errors.New("netem: connection closed")

type delayConn struct {
	net.Conn
	link *Link

	wmu       sync.Mutex
	lastWrite time.Time
	writeErr  error
	writeQ    chan chunk

	readQ    chan chunk
	lastRead time.Time // only touched by readLoop
	rbuf     []byte    // remainder of a partially consumed chunk
	rerr     error

	closeOnce sync.Once
	done      chan struct{}
}

func (c *delayConn) Write(b []byte) (int, error) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	if c.writeErr != nil {
		return 0, c.writeErr
	}
	at := time.Now().Add(c.link.sample())
	if at.Before(c.lastWrite) {
		at = c.lastWrite // in-order delivery
	}
	c.lastWrite = at
	data := append([]byte(nil), b...)
	select {
	case c.writeQ <- chunk{data: data, at: at}:
		return len(b), nil
	case <-c.done:
		return 0, errClosed
	}
}

func (c *delayConn) writeLoop() {
	for {
		select {
		case ch := <-c.writeQ:
			if !c.link.waitDeliverable(ch.at, c.done) {
				return
			}
			if _, err := c.Conn.Write(ch.data); err != nil {
				c.wmu.Lock()
				c.writeErr = err
				c.wmu.Unlock()
				_ = c.Close()
				return
			}
		case <-c.done:
			return
		}
	}
}

func (c *delayConn) readLoop() {
	buf := make([]byte, 64<<10)
	for {
		n, err := c.Conn.Read(buf)
		if n > 0 {
			at := time.Now().Add(c.link.sample())
			if at.Before(c.lastRead) {
				at = c.lastRead
			}
			c.lastRead = at
			select {
			case c.readQ <- chunk{data: append([]byte(nil), buf[:n]...), at: at}:
			case <-c.done:
				return
			}
		}
		if err != nil {
			select {
			case c.readQ <- chunk{err: err, at: c.lastRead}:
			case <-c.done:
			}
			return
		}
	}
}

func (c *delayConn) Read(b []byte) (int, error) {
	if len(c.rbuf) == 0 {
		if c.rerr != nil {
			return 0, c.rerr
		}
		var ch chunk
		select {
		case ch = <-c.readQ:
		case <-c.done:
			return 0, io.EOF
		}
		if !c.link.waitDeliverable(ch.at, c.done) {
			return 0, io.EOF
		}
		if ch.err != nil {
			c.rerr = ch.err
			return 0, ch.err
		}
		c.rbuf = ch.data
	}
	n := copy(b, c.rbuf)
	c.rbuf = c.rbuf[n:]
	return n, nil
}

func (c *delayConn) Close() error {
	var err error
	c.closeOnce.Do(func() {
		close(c.done)
		err = c.Conn.Close()
	})
	return err
}
