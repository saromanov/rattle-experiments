#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ADDR="${ADDR:-127.0.0.1:18080}"
RUNS="${RUNS:-3}"
RUNS16="${RUNS16:-2}"
DURATION="${DURATION:-5s}"
WARMUP="${WARMUP:-1s}"
OUT="${OUT:-$ROOT/bench/results-http.txt}"
SERVER_CPUS="${SERVER_CPUS:-0-5}"
LOAD_CPUS="${LOAD_CPUS:-6-11}"

SERVER_PID=""

cleanup() {
  if [[ -n "$SERVER_PID" ]] && kill -0 "$SERVER_PID" 2>/dev/null; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  SERVER_PID=""
}
trap cleanup EXIT

port_busy() {
  python3 - "$ADDR" <<'PY'
import socket
import sys

addr = sys.argv[1]
host, _, port = addr.rpartition(":")
host = host or "127.0.0.1"
s = socket.socket()
s.settimeout(0.2)
try:
    s.connect((host, int(port)))
except OSError:
    sys.exit(1)
finally:
    s.close()
sys.exit(0)
PY
}

wait_port_free() {
  local i
  for i in $(seq 1 100); do
    if ! port_busy; then
      return 0
    fi
    sleep 0.1
  done
  return 1
}

start_server() {
  local name="$1"
  local cmd
  case "$name" in
    rattle)
      cmd=(taskset -c "$SERVER_CPUS" env GOMAXPROCS=6 "$ROOT/rattle/server.bin" "$ADDR")
      ;;
    go-simd)
      cmd=(taskset -c "$SERVER_CPUS" env GOMAXPROCS=6 "$ROOT/bench/go-simd/bench-server" -addr "$ADDR")
      ;;
    go-gin)
      cmd=(taskset -c "$SERVER_CPUS" env GOMAXPROCS=6 "$ROOT/bench/go/bench-server" -framework gin -addr "$ADDR")
      ;;
    go-chi)
      cmd=(taskset -c "$SERVER_CPUS" env GOMAXPROCS=6 "$ROOT/bench/go/bench-server" -framework chi -addr "$ADDR")
      ;;
    go-httprouter)
      cmd=(taskset -c "$SERVER_CPUS" env GOMAXPROCS=6 "$ROOT/bench/go/bench-server" -framework httprouter -addr "$ADDR")
      ;;
    go-stdlib)
      cmd=(taskset -c "$SERVER_CPUS" env GOMAXPROCS=6 "$ROOT/bench/go/bench-server" -framework stdlib -addr "$ADDR")
      ;;
    go-fiber)
      cmd=(taskset -c "$SERVER_CPUS" env GOMAXPROCS=6 "$ROOT/bench/go/bench-server" -framework fiber -addr "$ADDR")
      ;;
    rust-axum)
      cmd=(taskset -c "$SERVER_CPUS" "$ROOT/bench/rust/bench-server" axum "$ADDR")
      ;;
    rust-actix)
      cmd=(taskset -c "$SERVER_CPUS" "$ROOT/bench/rust/bench-server" actix "$ADDR")
      ;;
    *)
      echo "unknown server: $name" >&2
      exit 1
      ;;
  esac
  "${cmd[@]}" >/dev/null 2>&1 &
  SERVER_PID=$!
}

wait_health() {
  local name="$1"
  local i
  for i in $(seq 1 100); do
    if ! kill -0 "$SERVER_PID" 2>/dev/null; then
      echo "server $name exited before becoming ready" >&2
      exit 1
    fi
    if [[ "$(curl -fsS --max-time 1 "http://$ADDR/health" 2>/dev/null || true)" == "ok" ]]; then
      return 0
    fi
    sleep 0.1
  done
  echo "server $name not ready after 10s" >&2
  exit 1
}

cpu_ticks() {
  local stat rest utime stime
  stat="$(cat "/proc/$SERVER_PID/stat" 2>/dev/null)" || {
    echo 0
    return
  }
  rest="${stat#*) }"
  read -r _ _ _ _ _ _ _ _ _ _ _ utime stime _ <<<"$rest"
  echo $((utime + stime))
}

run_one() {
  local name="$1" c="$2" run="$3"
  local before after ticks line total cpu_us
  before="$(cpu_ticks)"
  line="$(taskset -c "$LOAD_CPUS" "$ROOT/bench/loadgen/loadgen" -addr "$ADDR" -c "$c" -warmup "$WARMUP" -d "$DURATION")"
  after="$(cpu_ticks)"
  ticks=$((after - before))
  total="$(printf '%s\n' "$line" | sed -n 's/.*total=\([0-9][0-9]*\).*/\1/p')"
  cpu_us="$(python3 -c 'import sys
t = int(sys.argv[1])
d = int(sys.argv[2])
print("%.3f" % (d * 10000.0 / t) if t else "0")' "${total:-0}" "$ticks")"
  {
    echo "=== $name c=$c run=$run ==="
    printf '%s\n' "$line"
    echo "cpu_ticks_delta=$ticks cpu_us_per_req=$cpu_us"
  } >>"$OUT"
}

if [[ ! -x "$ROOT/bench/go-simd/bench-server" ]]; then
  echo "bench/go-simd/bench-server not found; build it with Go master: cd bench/go-simd && /tmp/opencode/go-master/bin/go build -o bench-server ." >&2
  exit 1
fi

: >"$OUT"

for name in rattle go-simd go-gin go-chi go-httprouter go-stdlib go-fiber rust-axum rust-actix; do
  if port_busy; then
    echo "port $ADDR busy before starting $name" >&2
    exit 1
  fi
  start_server "$name"
  wait_health "$name"
  for ((i = 1; i <= RUNS; i++)); do
    run_one "$name" 64 "$i"
  done
  for ((i = 1; i <= RUNS16; i++)); do
    run_one "$name" 16 "$i"
  done
  cleanup
  if ! wait_port_free; then
    echo "port $ADDR still busy after stopping $name" >&2
    exit 1
  fi
done

echo "results written to $OUT"
