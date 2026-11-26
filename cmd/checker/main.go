// Command checker reports whether replicas have converged: it compares the
// versions every replica stores (via each node's admin /state endpoint), so
// it sees raw replica state in every mode — a client Get could not, because
// strong-mode reads go through a quorum.
//
//	checker -admins=localhost:60051,localhost:60052,localhost:60053 -prefix=user -settle=10s
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

func state(c *http.Client, admin, prefix string) (map[string]string, error) {
	resp, err := c.Get("http://" + admin + "/state?prefix=" + prefix)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var st map[string]string
	return st, json.NewDecoder(resp.Body).Decode(&st)
}

func main() {
	admins := flag.String("admins", "localhost:60051,localhost:60052,localhost:60053", "Admin addresses of all replicas")
	prefix := flag.String("prefix", "user", "Key prefix to compare")
	settle := flag.Duration("settle", 10*time.Second, "How long to wait for convergence")
	flag.Parse()

	list := strings.Split(*admins, ",")
	c := &http.Client{Timeout: 5 * time.Second}
	start := time.Now()
	for {
		states := make([]map[string]string, len(list))
		for i, a := range list {
			st, err := state(c, a, *prefix)
			if err != nil {
				log.Fatalf("%s: %v", a, err)
			}
			states[i] = st
		}
		var diff []string
		keys := map[string]bool{}
		for _, st := range states {
			for k := range st {
				keys[k] = true
			}
		}
		for k := range keys {
			for _, st := range states[1:] {
				if st[k] != states[0][k] {
					diff = append(diff, k)
					break
				}
			}
		}
		if len(diff) == 0 {
			fmt.Printf("CONSISTENT: %d keys identical on %d replicas (after %s)\n", len(keys), len(list), time.Since(start).Round(time.Millisecond))
			return
		}
		if time.Since(start) > *settle {
			sort.Strings(diff)
			fmt.Printf("INCONSISTENT: %d of %d keys differ after %s\n", len(diff), len(keys), *settle)
			for _, k := range diff[:min(10, len(diff))] {
				fmt.Printf("  %s:", k)
				for i, st := range states {
					fmt.Printf(" [%s]=%s", list[i], st[k])
				}
				fmt.Println()
			}
			os.Exit(1)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
