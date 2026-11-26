---
name: Benchmark

description: "Use when writing or editing Go benchmarks under experiments/. Covers BenchmarkTest shape and raw log handling."
applyTo: "experiments/**/*.go"
---

# Benchmark Rules

- Each benchmark calls `b.ReportAllocs()` and loops with `b.Loop()` only.
- Keep one method per package under `experiments/<method>/`; implementation in `*.go`, measurement in `*_test.go`.
- Write code comments in English; keep the public surface minimal.
- Never write processed numbers into `results/`; raw `go test` output goes to `experiments/results/YYYY-MM-DD-slug.txt` via `tee`.
- Run via `task bench LOG_NAME=YYYY-MM-DD-slug.txt` or the equivalent `go test` command.
- After every code change under `experiments/`, run `task default` (tidy, lint-fix, format, test) before finishing.
