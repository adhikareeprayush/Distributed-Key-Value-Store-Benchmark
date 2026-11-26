## Notes

- Full campaign E1–E7: 1 080 runs, 5 repetitions each, run 2026-10-06 00:50–06:34 (+05:45; one run re-run at 08:39),
  CPU governor `performance`, every replica pinned to its own physical core.
- One E1 run (`eventual-bb90ff5a-r4`) failed to start because replica 2's admin port (60052)
  collided with an ephemeral port; it was re-run at 08:38 after moving the runner's replica
  ports below the ephemeral range (27051/28051) and adding a start-up retry. Port numbers
  do not affect measurements. `e1_throughput_latency/manifest.json` was rewritten by that
  re-run (hence its later start time).
- Histories were capped at 400 000 run-phase operations per run (the cap was reached in fast
  runs); checks on capped histories are sound lower bounds (see tab06).
- Analysis code changed after the campaign (testbed table source, Welch tests with ratio CIs,
  number formatting); measurement code (node, protocols, driver) did not.
