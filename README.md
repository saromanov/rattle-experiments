# rattle-experiments

Experiment: an HTTP/1.1 router and server in Rattle, compared against popular
Go and Rust routers and servers.

## Repository layout

- `rattle-router/` — the experiment itself; see
  [`rattle-router/README.md`](rattle-router/README.md) for details.
  - `rattle-router/rattle/src/router.rt` — segment trie router core with
    allocation-free matching.
  - `rattle-router/rattle/src/main.rt` — HTTP/1.1 server and benchmark mode.
  - `rattle-router/tests` — integration tests (`test_http.py`).
  - `rattle-router/bench/go-simd` — raw TCP HTTP/1.1 server in Go 1.28 using
    the Go `simd` package (built with Go master `go1.28-devel_203c30e5`;
    binary ignored in `.gitignore`).
  - `rattle-router/bench` — Go/Rust competitor servers, loadgen,
    microbenchmarks, benchmark script and results.

## Key results

HTTP throughput (medians on a noisy host, `errors=0`):

- go-simd — 166,118 rps at c=64 vs rattle 163,745 rps (within noise).
- Rattle — 154,193 rps at c=16 vs go-simd 141,096 rps.

Routing microbenchmark (ns/match):

- Rattle — ~114–128 ns, median 114.9.
- go-simd — ~132–150 ns, median ~136 (runs 132.12, 149.84, 135.95);
  measured with Go master 1.28-dev SIMD (`go1.28-devel_203c30e5`).
- matchit — ~145–156 ns; httprouter ~288 ns; chi ~480 ns; stdlib ~900 ns.

The host is noisy and the benchmarks were not all collected in one run;
in the previous run Rattle gave 190k/170k rps, in this run all numbers are
lower due to background load. Compare within one run.

Full tables and caveats are in [`rattle-router/README.md`](rattle-router/README.md).

## Build and run

All commands are run from the `rattle-router` directory:

```bash
cd rattle-router

~/.rattle/bin/rattle-run --release --build-only -o rattle/server.bin rattle
./rattle/server.bin

python3 tests/test_http.py

ROOT=$PWD bash bench/run_bench.sh
```

## Status

Rattle is a research preview. The `--release` build is an unproved release
build: O3 optimization is enabled, but there are no formal guarantees.
