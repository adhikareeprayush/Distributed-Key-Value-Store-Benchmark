package main

// flag => go standard library for parsing command line arguments
// fmt => go standard library for formatting and printing
// log => go standard library for logging
// strings => go standard library for string manipulation
// os => go standard library for operating system interactions
// os/signal => go standard library for handling signals
// syscall => go standard library for system calls
import (
    "flag"
    "fmt"
    "log"
    "os"
    "os/signal"
    "strings"
    "syscall"
)

func main() {
	mode := flag.String("mode", "eventual", "Consistency mode : causal | eventual | strong")
	port := flag.Int("port", 50051, "gRPC listen port ")
	peers := flag.String("peers", "", "Comma-separated list of peer addresses, e.g. localhost:50052, localhost:50053, ...")

	flag.Parse()

	// To get the values of the flags
	// Dereferece the pointers 
	// Eg. *mode = "eventual"

	modeVal := *mode
	portVal := *port
	peersVal := *peers

	// Mode Validation 
	// Mode Validation
	validModes := []string{"eventual", "causal", "strong"}

	isValid := false
	for _, m := range validModes {
		if m == modeVal {
			isValid = true
			break
		}
	}
	if !isValid {
		log.Fatalf("invalid --mode %q: must be one of %v", modeVal, validModes)
	}
	// log.Fatalf -> Exits the program with a fatal error
	
	// Parse the peers list 
	var peerList []string
	if peersVal!= "" {
		for _, p := range strings.Split(peersVal, ",") {
			p = strings.TrimSpace(p)
			if p != "" {
				peerList = append(peerList, p)
			}
		}
	}

	// Print and placeholder 
	fmt.Printf("Node starting ...\n")
	fmt.Printf("Mode: %s\n", modeVal)
	fmt.Printf("Port: %d\n", portVal)
	fmt.Printf("Peers: %v\n", peerList)

	// TODO (Phase 2): initialize store, HLC, replication handler, and start gRPC server
	fmt.Println("Node running. Press Ctrl+C to stop.")
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("Shutting down.")
}