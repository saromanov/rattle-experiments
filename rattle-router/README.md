# rattle-router

This project lives in the `rattle-router/` folder of the `rattle-experiments`
repository. All commands below are run from the `rattle-router` directory, for
example:

```bash
cd rattle-router
./rattle/server.bin
python3 tests/test_http.py
ROOT=$PWD bash bench/run_bench.sh
```

Experimental router and HTTP/1.1 server in Rattle. The goal is to check that a
router written in Rattle can compete with Go/Rust solutions (`httprouter`,
`chi`, `gin`, `fiber`, `axum`, `matchit`, `actix-web`) in HTTP throughput and
route matching speed.

The repository has four parts:

- `rattle/src/router.rt` — router core: segment trie, allocation-free matching.
- `rattle/src/main.rt` — HTTP/1.1 server with 48 application routes and a
  `--route-bench N` benchmark mode.
- `bench/go-simd/` — raw TCP HTTP/1.1 server in Go using the Go 1.28 `simd`
  package for byte scanning and static segment comparison.
- `bench/` — competing Go/Rust servers, raw loadgen, microbenchmarks, the
  `bench/run_bench.sh` script and measurement results.

## Features

### Router (`router.rt`)

- Segment trie with static children, parameter (`:param`) and catchall
  (`*name`) nodes; static children are stored sorted, lookup is binary search.
- Branch priority: static > `:param` > `*catchall`; when a higher-priority
  branch fails, backtracking to a lower-priority branch is performed.
- Methods: `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS`
  (per-node method bitmask).
- Up to 8 parameters per route (`MAX_PARAMS = 8`), redirect buffer 256 bytes
  (`REDIR_MAX = 256`).
- `match_path(method, path)` is allocation-free: segments and parameters are
  returned as offsets (`starts`/`ends`) into the original path.
- Matching result: `K_MATCHED`, `K_METHOD_NOT_ALLOWED` (with an `allow` mask),
  `K_REDIRECT` (new path in `redir`), `K_NOT_FOUND`.
- Percent-decoding of segments (`decode_param`) and query parameter parsing
  (`query_param`).
- Path normalization (`clean_path`): collapsing `//`, removing `.` and `..`,
  returning a redirect if the normalized path differs from the original.
- Automatic trailing slash redirects: a path without a trailing `/` for which
  a route with `/` exists, and vice versa. For `GET`/`HEAD` — 301, for other
  methods — 308.
- Route addition validation: known method, pattern starts with `/`, no empty
  segments, `:name` and `*name` non-empty, catchall only last, duplicate
  "method + route" pairs forbidden.

### HTTP server (`main.rt`)

- HTTP/1.1 and HTTP/1.0, keep-alive and pipelining (multiple requests on one
  connection/in one read), `Connection: close`.
- `Content-Length` and `Transfer-Encoding: chunked` in requests.
- Automatic handling of `HEAD` (like `GET`, but without a body) and `OPTIONS`
  for existing paths (204 + `Allow`).
- Response codes: 200/201/204, 301/308 (redirects), 400, 404, 405 + `Allow`,
  413 (body larger than 1 MiB), 417 (`Expect`), 431 (headers larger than 64
  KiB).
- JSON escaping of parameter values (`append_json_escaped`): quotes,
  backslash, control characters.
- One `write_all` per response, `TCP_NODELAY` on every connection, thread per
  connection.
- Input validation: method/version/header name as token, `Content-Length`
  length and body limit, chunked line sizes, required `Host` for HTTP/1.1,
  `Expect`/`100-continue` correctness, rejection of invalid
  `Transfer-Encoding` and of the `Transfer-Encoding` + `Content-Length`
  conflict.

Final HTTP server hardening:

- strict `Content-Length`: no overflow and no duplicates;
- only `Transfer-Encoding: chunked`, `TE` + `CL` forbidden;
- a single non-empty `Host` for HTTP/1.1;
- CTL and obs-fold forbidden in headers;
- validation of request-target, method and version;
- `Expect: 100-continue` / 417;
- percent-decoding of the path with UTF-8 validation, `%2F` forbidden;
- normalization of `..` / `//` / `.` with re-encoded `Location`;
- request deadline 30 s and socket timeouts;
- limit of 4096 active connections;
- header limit 64 KiB and body limit 1 MiB;
- shrinking of a large response buffer;
- `accept` errors with a pause, safe per-connection thread `spawn`.

### go-simd server (`bench/go-simd`)

Raw TCP HTTP/1.1 server in Go (`go.mod` with `go 1.28`, files `main.go`,
`router.go`, `routes.go`, `resp.go`, `server.go`) with the same 48
application routes:

- SIMD byte scan for `\r\n\r\n`, `\n`, `' '`, `'?'`, `'/'` via
  `simd.LoadUint8s` / `simd.LoadUint8sPart`, `Equal` and
  `Mask8s.Any()` / `TrailingZeros()`.
- Path segments are split by SIMD `'/'` scanning; static segments of 16 bytes
  or more are compared with SIMD `Equal().All()`, shorter ones scalar.
- Allocation-free matching, reusable per-connection buffers and prebuilt
  responses.
- Keep-alive and pipelining, `405` + `Allow`, `OPTIONS` (`204`), `HEAD`, JSON
  responses, header limit 64 KiB, body limit 1 MiB, `400`/`413`/`417`/`431`.
- No chunked request bodies and no percent-decoding.

## Architecture and API

```rattle
pub struct Router { nodes: Vec<RNode> }

impl Router {
    pub fn new() -> Router;
    pub fn add(&mut self, method: &str, pattern: &str, handler: i32) -> Result<(), &'static str>;
    pub fn match_path(&self, method: &[u8], path: &[u8]) -> Match;
}
```

`Match`:

- `kind: u8` — `K_NOT_FOUND`, `K_MATCHED`, `K_METHOD_NOT_ALLOWED`, `K_REDIRECT`.
- `handler: i32` — handler identifier set in `add`.
- `allow: u16` — method mask (`M_GET`, `M_POST`, `M_PUT`, `M_PATCH`,
  `M_DELETE`, `M_HEAD`, `M_OPTIONS`) for 405/`Allow`.
- `count: u8`, `starts/ends: [usize; MAX_PARAMS]`, `catchall: bool` — parameters
  as ranges in the path; the last range for catchall goes to the end of the
  path.
- `redir_len: usize`, `redir: Redir` — new path for the redirect
  (`Redir::Path([u8; REDIR_MAX])`).

Example of adding a route and dispatching by `handler`:

```rattle
mod router;

use router::{Match, Router, K_MATCHED, K_METHOD_NOT_ALLOWED, K_REDIRECT};

fn build_router() -> Router {
    let mut r = Router::new();
    r.add("GET", "/api/v1/users/:id", 1).unwrap();
    r.add("GET", "/api/v1/static/*filepath", 2).unwrap();
    r
}

fn dispatch(handler: i32, path: &[u8], m: &Match) -> (&'static str, &'static str) {
    match handler {
        1 => ("200 OK", "application/json"),
        2 => ("200 OK", "text/plain"),
        _ => ("404 Not Found", "application/json"),
    }
}
```

`Match` handling logic in the server:

- `K_MATCHED`: call `dispatch(m.handler, ...)`, parameter `i` is
  `&path[m.starts[i]..m.ends[i]]`, if a `%` is present run it through
  `decode_param`.
- `K_METHOD_NOT_ALLOWED`: return 405 with `Allow` from the bits of `m.allow`
  (or 204 for `OPTIONS`).
- `K_REDIRECT`: return 301 for `GET`/`HEAD` and 308 for other methods with
  `Location` from `m.redir` (+ original query).
- `K_NOT_FOUND`: 404 JSON `{"error":"not found"}`.

## Build and run

```bash
~/.rattle/bin/rattle-run --release --build-only -o rattle/server.bin rattle
./rattle/server.bin
./rattle/server.bin 127.0.0.1:19090
./rattle/server.bin --route-bench 1000000
```

Without arguments the server listens on `127.0.0.1:18080`.

## Tests

```bash
python3 tests/test_http.py
python3 tests/test_http.py --binary rattle/server.bin --addr 127.0.0.1:18080
```

The script starts the binary itself, waits for `/health`, runs integration
tests (raw socket + `http.client`) and terminates the process. The tests cover
routes, 404/405/`Allow`/`OPTIONS`/`HEAD`, keep-alive, pipelining,
`Connection: close`, chunked, redirects and path normalization,
percent-decoding, JSON escaping, `Expect: 100-continue`/417 and invalid header
checks.

`tests/test_http.py` contains 40 checks (all PASS), including rejection of
`%2F` with 400, re-encoding of `Location` (`%20`/`%3F`), `HEAD` on malformed
requests and a long path with `..`.

## Benchmarks

```bash
ROOT=$PWD bash bench/run_bench.sh
RUNS=1 RUNS16=1 DURATION=1s WARMUP=500ms OUT=/tmp/bench.txt bash bench/run_bench.sh
```

```bash
cd bench/go-simd
GOTOOLCHAIN=local GOPROXY=off GOROOT=/path/to/go-master /path/to/go-master/bin/go build -o bench-server .
```

The `go-simd` binary is built with Go master (Go >= 1.28, `go1.28-devel_203c30e5`,
`GOAMD64=v1`) and is ignored in `.gitignore`. On Go master the `simd` package is
available by default (Go 1.28 SIMD; the installed Go 1.27.5 requires
`GOEXPERIMENT=simd`).

`bench/run_bench.sh` brings up 9 servers one by one on `127.0.0.1:18080`
(`rattle`, `go-simd`, `go-gin`, `go-chi`, `go-httprouter`, `go-stdlib`,
`go-fiber`, `rust-axum`, `rust-actix`; server on CPUs 0-5 with `GOMAXPROCS=6`,
loadgen on CPUs 6-11), runs loadgen with `c=64` (`RUNS`, default 3) and `c=16`
(`RUNS16`, default 2), and writes to `$OUT` (default `bench/results-http.txt`,
the file is overwritten) the loadgen lines and `cpu_ticks_delta`/`cpu_us_per_req`
from `/proc/$PID/stat`. For `go-simd` the prebuilt
`bench/go-simd/bench-server` binary is required.

Matching microbenchmark:

```bash
./rattle/server.bin --route-bench 1000000
./bench/go-simd/bench-server --route-bench 1000000
./bench/micro/rust/micro-matchit 1000000
./bench/micro/go/micro-go -router httprouter -iterations 1000000
./bench/micro/go/micro-go -router chi -iterations 1000000
./bench/micro/go/micro-go -router stdlib -iterations 1000000
```

### HTTP results (medians, noisy host)

| Server        | c=64 rps | c=64 p99_us | c=64 cpu_us/req | c=16 rps | c=16 p99_us | c=16 cpu_us/req |
|---------------|----------|-------------|-----------------|----------|-------------|-----------------|
| go-simd       | 166118   | 2185        | 31.043          | 141096   | 368         | 33.874          |
| rattle        | 163745   | 2335        | 32.426          | 154193   | 296         | 31.774          |
| go-fiber      | 142438   | 2615        | 41.534          | 120052   | 412         | 45.237          |
| rust-actix    | 131352   | 2735        | 49.891          | 106504   | 699         | 54.959          |
| rust-axum     | 116732   | 1840        | 49.757          | 91936    | 576         | 47.637          |
| go-gin        | 91559    | 3645        | 70.053          | 87657    | 736         | 70.257          |
| go-httprouter | 91138    | 3715        | 68.958          | 86750    | 752         | 70.874          |
| go-stdlib     | 85177    | 3965        | 76.244          | 82729    | 766         | 73.448          |
| go-chi        | 83871    | 4035        | 73.443          | 81557    | 851         | 72.040          |

`errors=0` for all servers. Sorted by c=64 rps; c=64 medians of 3 runs, c=16
medians of 2 runs, duration 5 s.

### Microbenchmark (ns/match)

| Router      | ns/match     |
|-------------|--------------|
| Rattle      | ~114–128 (median 114.9) |
| go-simd     | ~132–150 (median ~136; runs 132.12, 149.84, 135.95) |
| matchit     | ~145–156 |
| httprouter  | ~288 |
| chi         | ~480 |
| stdlib      | ~900 |

Caveat: the numbers were obtained after all security fixes; the host is
noisy, results depend on background load and CPU frequencies, and benchmarks
were not all collected in the same run; compare servers within one run.
In the previous run Rattle gave 190k/170k rps; in this run all numbers are
lower due to background load. Rattle is faster in routing and at c=16;
go-simd is slightly faster at c=64 within noise.
`cpu_us_per_req` is server CPU time (utime+stime from `/proc/$PID/stat`)
divided by the number of requests, it depends less on noise than rps.

## Inspiration and correspondences

- `julienschmidt/httprouter` — compact radix/trie idea, trailing slash
  redirect, clean path, 405 + `Allow`, auto-`OPTIONS`.
- `go-chi/chi` — benchmark analog for the HTTP layer;
  composability/middleware/groups are not implemented, only the `Allow`
  aggregation scheme for 405 is taken from chi.
- `tokio-rs/axum` and `ibraheemdev/matchit` — static branch priority,
  backtracking, catchall parameters.
- `gin-gonic/gin`, `gofiber/fiber`, `actix/actix-web` — HTTP benchmark analogs
  (application frameworks in Go/Rust).
- Go SIMD experiment: `golang/go` master `simd` package (Go 1.28) — byte
  scanning and vector equality for `go-simd`.

## Limitations

- Rattle is a research preview; the `--release` build is an unproved release
  build: O3 optimization is enabled, there are no formal guarantees.
- No middleware, route groups, regex parameter constraints, named routes or
  reverse routing.
- No TLS, HTTP/2+, compression, thread pool/event loop (thread per connection).
- No streaming response bodies and backpressure; the request body is buffered
  in full.
- The HTTP server in `main.rt` is a demo: 48 fixed routes, fixed responses.
- `go-simd` is a benchmark demo raw server: 48 fixed routes, no chunked
  transfer encoding in requests, no percent-decoding, one goroutine per
  connection, no TLS/HTTP/2/compression.
- `go-simd` requires the Go `simd` package from Go master (Go 1.28,
  `go1.28-devel_203c30e5`); the installed Go 1.27.5 needs
  `GOEXPERIMENT=simd`.
