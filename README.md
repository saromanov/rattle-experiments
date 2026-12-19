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
  - `rattle-router/bench` — Go/Rust competitor servers, loadgen,
    microbenchmarks, benchmark script and results.

## Key results

HTTP throughput (medians on a noisy host, `errors=0`):

- Rattle — 190,173 rps at c=64 vs go-fiber 155,269 rps.
- Rattle — 170,309 rps at c=16 vs go-fiber 134,097 rps.

Routing microbenchmark (ns/match):

- Rattle — ~114–128 ns, median 114.9.
- matchit — ~145–156 ns; httprouter ~288 ns; chi ~480 ns; stdlib ~900 ns.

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
