// Package store is the in-memory, versioned key-value map shared by all three
// consistency modes. Every write — local or replicated — goes through Apply,
// which keeps the version with the largest HLC timestamp (last-writer-wins).
// Because hlc.Timestamp is a strict total order, replicas that apply the same
// set of writes in any order end in the same state.
package store

import (
	"hash/fnv"
	"sort"
	"strings"
	"sync"

	"github.com/adhikareeprayush/kv-store/internal/hlc"
)

const shardCount = 64

type Value struct {
	Data    []byte
	Version hlc.Timestamp
	Deleted bool // tombstone: keeps its version so older writes cannot resurrect the key
}

type shard struct {
	mu   sync.RWMutex
	data map[string]Value
}

// Store shards keys over independent RW locks so that lock contention does not
// cap throughput differently across modes.
type Store struct {
	shards [shardCount]shard
}

func New() *Store {
	s := &Store{}
	for i := range s.shards {
		s.shards[i].data = make(map[string]Value)
	}
	return s
}

func (s *Store) shardFor(key string) *shard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &s.shards[h.Sum32()%shardCount]
}

// Apply installs val if its version is newer than the stored one and reports
// whether it did.
func (s *Store) Apply(key string, val Value) bool {
	sh := s.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if cur, ok := sh.data[key]; ok && !val.Version.After(cur.Version) {
		return false
	}
	sh.data[key] = val
	return true
}

// Get returns the live value for key; tombstones read as not found.
func (s *Store) Get(key string) (Value, bool) {
	val, ok := s.Lookup(key)
	if !ok || val.Deleted {
		return Value{}, false
	}
	return val, true
}

// Lookup returns the stored version for key, including tombstones.
func (s *Store) Lookup(key string) (Value, bool) {
	sh := s.shardFor(key)
	sh.mu.RLock()
	defer sh.mu.RUnlock()
	val, ok := sh.data[key]
	return val, ok
}

// Len returns the number of keys, including tombstones.
func (s *Store) Len() int {
	n := 0
	for i := range s.shards {
		s.shards[i].mu.RLock()
		n += len(s.shards[i].data)
		s.shards[i].mu.RUnlock()
	}
	return n
}

// Versions returns the version of every key with the given prefix. Replicas
// have converged when their Versions maps are equal.
func (s *Store) Versions(prefix string) map[string]hlc.Timestamp {
	out := make(map[string]hlc.Timestamp)
	for i := range s.shards {
		sh := &s.shards[i]
		sh.mu.RLock()
		for k, v := range sh.data {
			if strings.HasPrefix(k, prefix) {
				out[k] = v.Version
			}
		}
		sh.mu.RUnlock()
	}
	return out
}

// Keys returns all keys with the given prefix in sorted order.
func (s *Store) Keys(prefix string) []string {
	vs := s.Versions(prefix)
	keys := make([]string, 0, len(vs))
	for k := range vs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
