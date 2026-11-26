package verify

import (
	"fmt"
	"math"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/anishathalye/porcupine"

	"github.com/adhikareeprayush/kv-store/internal/history"
)

// LinReport is the per-key linearizability verdict (Porcupine). Each key is an
// independent read/write register, so checking keys separately is sound
// (linearizability is local, Herlihy & Wing 1990).
type LinReport struct {
	Keys         int      `json:"keys"`
	OK           int      `json:"ok"`
	Illegal      int      `json:"illegal"`
	Unknown      int      `json:"unknown"` // timed out or skipped (budget exhausted)
	Linearizable bool     `json:"linearizable"`
	IllegalKeys  []string `json:"illegal_keys,omitempty"`
	Seconds      float64  `json:"seconds"`
}

type LinOptions struct {
	PerKeyTimeout time.Duration // default 5s
	Budget        time.Duration // total wall time; default 3 min
	// VisualizeDir, if set, receives a Porcupine HTML visualisation of the
	// first illegal key (useful as a figure or for debugging).
	VisualizeDir string
}

type regInput struct {
	write bool
	value int64
}

// registerModel is a register holding a value id (0 = absent).
var registerModel = porcupine.Model{
	Init: func() interface{} { return int64(0) },
	Step: func(state, input, output interface{}) (bool, interface{}) {
		in := input.(regInput)
		if in.write {
			return true, in.value
		}
		return output.(int64) == state.(int64), state
	},
	Equal: func(a, b interface{}) bool { return a.(int64) == b.(int64) },
	DescribeOperation: func(input, output interface{}) string {
		in := input.(regInput)
		if in.write {
			return fmt.Sprintf("put(%d)", in.value)
		}
		return fmt.Sprintf("get() -> %d", output.(int64))
	},
	DescribeState: func(s interface{}) string { return fmt.Sprint(s.(int64)) },
}

func CheckLinearizability(ops []history.Op, opt LinOptions) LinReport {
	if opt.PerKeyTimeout <= 0 {
		opt.PerKeyTimeout = 5 * time.Second
	}
	if opt.Budget <= 0 {
		opt.Budget = 3 * time.Minute
	}
	start := time.Now()

	byKey := map[string][]porcupine.Operation{}
	for _, op := range ops {
		p := porcupine.Operation{ClientId: int(op.Client % 1_000_000), Call: op.Call, Return: op.Return}
		switch {
		case op.Kind == history.Write:
			p.Input = regInput{write: true, value: op.Value}
			if op.Err {
				p.Return = math.MaxInt64 // outcome unknown: may take effect any time after the call
			}
		case op.Err:
			continue // a failed read observed nothing
		default:
			p.Input = regInput{}
			p.Output = op.Value
		}
		byKey[op.Key] = append(byKey[op.Key], p)
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	rep := LinReport{Keys: len(keys)}
	var mu sync.Mutex
	var visualized bool
	work := make(chan string)
	var wg sync.WaitGroup
	for w := 0; w < runtime.GOMAXPROCS(0); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range work {
				if time.Since(start) > opt.Budget {
					mu.Lock()
					rep.Unknown++
					mu.Unlock()
					continue
				}
				res, info := porcupine.CheckOperationsVerbose(registerModel, byKey[k], opt.PerKeyTimeout)
				mu.Lock()
				switch res {
				case porcupine.Ok:
					rep.OK++
				case porcupine.Illegal:
					rep.Illegal++
					if len(rep.IllegalKeys) < 20 {
						rep.IllegalKeys = append(rep.IllegalKeys, k)
					}
					if opt.VisualizeDir != "" && !visualized {
						visualized = true
						_ = porcupine.VisualizePath(registerModel, info, fmt.Sprintf("%s/linearizability-%s.html", opt.VisualizeDir, k))
					}
				default:
					rep.Unknown++
				}
				mu.Unlock()
			}
		}()
	}
	for _, k := range keys {
		work <- k
	}
	close(work)
	wg.Wait()
	sort.Strings(rep.IllegalKeys)
	rep.Linearizable = rep.Illegal == 0 && rep.Unknown == 0
	rep.Seconds = time.Since(start).Seconds()
	return rep
}
