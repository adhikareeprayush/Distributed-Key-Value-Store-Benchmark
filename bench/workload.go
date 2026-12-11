package bench

import (
	"fmt"
	"math/rand"
	"os"

	"gopkg.in/yaml.v3"
)

// Workload is a YCSB CoreWorkload-style operation mix. Run-time parameters
// (threads, duration, switching, ...) live in RunConfig so that one workload
// file can be reused across an experiment's factor levels.
type Workload struct {
	Name                string  `yaml:"name"`
	RecordCount         int     `yaml:"record_count"`
	OperationCount      int     `yaml:"operation_count"` // optional cap on run-phase operations (0 = time-bounded)
	ReadProportion      float64 `yaml:"read_proportion"`
	UpdateProportion    float64 `yaml:"update_proportion"`
	InsertProportion    float64 `yaml:"insert_proportion"` // not supported; must be 0
	RMWProportion       float64 `yaml:"rmw_proportion"`    // YCSB readmodifywrite: read then update the same key
	KeyPrefix           string  `yaml:"key_prefix"`
	FieldLength         int     `yaml:"field_length"`
	RequestDistribution string  `yaml:"request_distribution"` // uniform | zipfian | zipfian_unscrambled
	ZipfianConstant     float64 `yaml:"zipfian_constant"`
}

func LoadWorkload(path string) (Workload, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Workload{}, err
	}
	var w Workload
	if err := yaml.Unmarshal(data, &w); err != nil {
		return Workload{}, err
	}
	w.applyDefaults()
	return w, w.Validate()
}

func (w *Workload) applyDefaults() {
	if w.KeyPrefix == "" {
		w.KeyPrefix = "user"
	}
	if w.ZipfianConstant == 0 {
		w.ZipfianConstant = 0.99
	}
}

func (w Workload) Validate() error {
	if w.RecordCount <= 0 {
		return fmt.Errorf("record_count must be > 0")
	}
	if w.OperationCount < 0 {
		return fmt.Errorf("operation_count must be >= 0")
	}
	if w.InsertProportion != 0 {
		return fmt.Errorf("insert_proportion is not supported (use update/rmw)")
	}
	sum := w.ReadProportion + w.UpdateProportion + w.RMWProportion
	if sum < 0.999 || sum > 1.001 {
		return fmt.Errorf("operation proportions must sum to 1.0, got %.3f", sum)
	}
	if w.FieldLength <= 0 {
		return fmt.Errorf("field_length must be > 0")
	}
	if _, err := NewKeyChooser(w.RequestDistribution, w.RecordCount, w.ZipfianConstant); err != nil {
		return err
	}
	return nil
}

func (w Workload) KeyFor(i int) string {
	return fmt.Sprintf("%s%d", w.KeyPrefix, i)
}

type OpType int

const (
	OpRead OpType = iota
	OpUpdate
	OpRMW
)

func (o OpType) String() string {
	return [...]string{"read", "update", "rmw"}[o]
}

func (w Workload) pickOp(r *rand.Rand) OpType {
	x := r.Float64()
	switch {
	case x < w.ReadProportion:
		return OpRead
	case x < w.ReadProportion+w.UpdateProportion:
		return OpUpdate
	}
	return OpRMW
}
