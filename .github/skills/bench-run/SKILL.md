---
name: bench-run
description: "Run Go benchmarks and save raw logs. Use when measuring SIMD performance or re-running BenchmarkTest in experiments/."
argument-hint: "Benchmark name pattern, e.g. BenchmarkAdd"
---

# Bench Run

## Procedure

1. Confirm the target package (`experiments/<method>`) and benchmark pattern with the user.
2. Run from repo root:
   `task bench LOG_NAME=YYYY-MM-DD-slug.txt` (or `go test -bench <pattern> -benchmem -count 5 ./experiments/... | tee experiments/results/YYYY-MM-DD-slug.txt`)
3. Record `go version`, CPU, OS, and `-count` at the top of the NOTE.md and in the log header.
4. Never edit files under `results/`; re-run with a new filename on retry.
5. Summarize with conclusion first, separating measured numbers from interpretation.
