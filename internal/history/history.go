// Package history records client-observed operation histories and reads them
// back for offline consistency checking.
//
// Every write stores a globally unique value id (a "differentiated history"),
// so each read identifies exactly which write it observed. Times are
// nanoseconds on one monotonic clock relative to the start of the run.
package history

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/adhikareeprayush/kv-store/internal/hlc"
)

type Kind uint8

const (
	Read Kind = iota
	Write
)

func (k Kind) String() string {
	if k == Write {
		return "w"
	}
	return "r"
}

// Op is one completed (or failed) client operation.
type Op struct {
	Client  int32         // session id; 0 is the loader
	Kind    Kind          // Read or Write
	Key     string        //
	Value   int64         // Write: id written. Read: id observed (0 = key absent)
	Version hlc.Timestamp // version written or observed (zero if absent)
	Node    uint32        // replica that served the request
	Call    int64         // invocation time (ns since run start)
	Return  int64         // response time (ns since run start)
	Err     bool          // failed: a write's effect is unknown, a read observed nothing
}

// ValueID packs a session id and a per-session sequence number (from 1).
func ValueID(client int32, seq int64) int64 { return int64(client)<<40 | seq }

// ValueClient returns the session that wrote id.
func ValueClient(id int64) int32 { return int32(id >> 40) }

// EncodeValue builds a value of exactly size bytes (at least the header) that
// embeds id, so the writer can be identified from any read.
func EncodeValue(id int64, size int) []byte {
	head := "id=" + strconv.FormatInt(id, 10) + "|"
	if size < len(head) {
		size = len(head)
	}
	b := make([]byte, size)
	copy(b, head)
	for i := len(head); i < size; i++ {
		b[i] = byte('a' + (int(id)+i)%26)
	}
	return b
}

// DecodeValue extracts the id from a value built by EncodeValue (0 if none).
func DecodeValue(b []byte) int64 {
	s := string(b)
	if !strings.HasPrefix(s, "id=") {
		return 0
	}
	end := strings.IndexByte(s, '|')
	if end < 0 {
		return 0
	}
	id, err := strconv.ParseInt(s[3:end], 10, 64)
	if err != nil {
		return 0
	}
	return id
}

// jsonOp is the on-disk form: one JSON object per line, gzip-compressed.
type jsonOp struct {
	C   int32    `json:"c"`
	T   string   `json:"t"`
	K   string   `json:"k"`
	V   int64    `json:"v"`
	Ver [3]int64 `json:"ver"`
	N   uint32   `json:"n"`
	S   int64    `json:"s"`
	E   int64    `json:"e"`
	Err bool     `json:"err,omitempty"`
}

func Save(path string, ops []Op) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := gzip.NewWriter(f)
	bw := bufio.NewWriter(zw)
	enc := json.NewEncoder(bw)
	for _, op := range ops {
		if err := enc.Encode(jsonOp{
			C: op.Client, T: op.Kind.String(), K: op.Key, V: op.Value,
			Ver: [3]int64{op.Version.WallTime, int64(op.Version.Logical), int64(op.Version.Node)},
			N:   op.Node, S: op.Call, E: op.Return, Err: op.Err,
		}); err != nil {
			return err
		}
	}
	if err := bw.Flush(); err != nil {
		return err
	}
	return zw.Close()
}

func Load(path string) ([]Op, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bufio.NewReader(zr))
	var ops []Op
	for {
		var j jsonOp
		if err := dec.Decode(&j); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("%s: op %d: %w", path, len(ops), err)
		}
		k := Read
		if j.T == "w" {
			k = Write
		}
		ops = append(ops, Op{
			Client: j.C, Kind: k, Key: j.K, Value: j.V,
			Version: hlc.Timestamp{WallTime: j.Ver[0], Logical: int32(j.Ver[1]), Node: uint32(j.Ver[2])},
			Node:    j.N, Call: j.S, Return: j.E, Err: j.Err,
		})
	}
	return ops, nil
}
