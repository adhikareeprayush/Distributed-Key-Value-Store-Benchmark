// Command verify re-checks a recorded history (history.jsonl.gz, written by
// the runner with save_history) and prints a JSON report.
//
//	verify -history results/latest/e2_triangle/runs/<id>/history.jsonl.gz
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"

	"github.com/adhikareeprayush/kv-store/internal/history"
	"github.com/adhikareeprayush/kv-store/internal/verify"
)

func main() {
	path := flag.String("history", "", "History file (.jsonl.gz)")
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
	rep := verify.Check(ops, verify.Options{Truncated: *truncated})
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rep); err != nil {
		log.Fatal(err)
	}
}
