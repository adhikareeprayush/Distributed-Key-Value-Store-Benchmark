Experimental testbed

| Item | Value |
|---|---|
| Processor | AMD Ryzen 7 5800H with Radeon Graphics (16 hardware threads) |
| Memory | 13.5 GB |
| Operating system | Linux 7.2.11-arch1-1 x86\_64 |
| Go toolchain | Go 1.27.3 |
| CPU frequency governor | performance (boost disabled) |
| Replica placement | one OS process per replica, pinned to its own physical core (2 hardware threads, \texttt{GOMAXPROCS=2}) |
| Load generator | pinned to the remaining cores; core 0 left to the operating system |
| Network | user-space link emulation on every replica-to-replica connection |
| Campaign | 320 runs, started 2026-11-28 12:03 |
