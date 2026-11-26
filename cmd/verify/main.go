// Command verify checks a recorded history (history.jsonl.gz, written by the
// runner with save_history or by bench -history) and prints a JSON report.
//
//	verify -history results/e4_anomalies/runs/<id>/history.jsonl.gz -lin
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/history"
	"github.com/adhikareeprayush/kv-store/internal/verify"
)

func main() {
	path := flag.String("history", "", "History file (.jsonl.gz)")
	lin := flag.Bool("lin", false, "Also check linearizability (Porcupine)")
	perKey := flag.Duration("lin-timeout", 5*time.Second, "Porcupine timeout per key")
	viz := flag.String("viz", "", "Directory for a Porcupine visualisation of the first illegal key")
	truncated := flag.Bool("truncated", false, "History was cut short (skip reads of unrecorded writes)")
	flag.Parse()
	if *path == "" {
		flag.Usage()
		os.Exit(2)
	}
	ops, err := history.Load(*path)
	if err != nil {
		log.Fatal(err)
	}
	rep := verify.Check(ops, verify.Options{
		Linearizability: *lin, Truncated: *truncated,
		LinOptions: verify.LinOptions{PerKeyTimeout: *perKey, VisualizeDir: *viz},
	})
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rep); err != nil {
		log.Fatal(err)
	}
}
