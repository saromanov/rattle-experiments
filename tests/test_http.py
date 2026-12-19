#!/usr/bin/env python3
import argparse
import http.client
import json
import os
import socket
import subprocess
import sys
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


class Response:
    def __init__(self, status, headers, body):
        self.status = status
        self.headers = headers
        self.body = body

    def header(self, name):
        values = self.headers.get(name.lower())
        return values[0] if values else None

    def json(self):
        return json.loads(self.body.decode("utf-8"))


class RawConn:
    def __init__(self, host, port, timeout=3.0):
        self.sock = socket.create_connection((host, port), timeout=timeout)
        self.buf = b""

    def close(self):
        self.sock.close()

    def __enter__(self):
        return self

    def __exit__(self, exc_type, exc, tb):
        self.close()

    def send(self, data):
        self.sock.sendall(data)

    def _fill(self):
        chunk = self.sock.recv(65536)
        if not chunk:
            raise EOFError("connection closed")
        self.buf += chunk

    def _read_until(self, marker):
        while marker not in self.buf:
            self._fill()
        idx = self.buf.index(marker)
        head = self.buf[:idx]
        self.buf = self.buf[idx + len(marker):]
        return head

    def _read_exact(self, n):
        while len(self.buf) < n:
            self._fill()
        data = self.buf[:n]
        self.buf = self.buf[n:]
        return data

    def _read_chunked(self):
        chunks = []
        while True:
            line = self._read_until(b"\r\n")
            size = int(line.split(b";", 1)[0].strip() or b"0", 16)
            if size == 0:
                while True:
                    trailer = self._read_until(b"\r\n")
                    if trailer == b"":
                        break
                break
            chunks.append(self._read_exact(size))
            self._read_exact(2)
        return b"".join(chunks)

    def _read_to_eof(self):
        while True:
            try:
                chunk = self.sock.recv(65536)
            except socket.timeout:
                break
            if not chunk:
                break
            self.buf += chunk
        data = self.buf
        self.buf = b""
        return data

    def read_response(self, method="GET"):
        head = self._read_until(b"\r\n\r\n")
        lines = head.split(b"\r\n")
        status_line = lines[0].decode("latin1")
        parts = status_line.split(" ", 2)
        status = int(parts[1])
        headers = {}
        for line in lines[1:]:
            if b":" not in line:
                continue
            key, value = line.split(b":", 1)
            name = key.decode("latin1").strip().lower()
            headers.setdefault(name, []).append(value.decode("latin1").strip())
        if 100 <= status < 200:
            return Response(status, headers, b"")
        if method == "HEAD" or status in (204, 304):
            body = b""
        elif "chunked" in ",".join(headers.get("transfer-encoding", [])).lower():
            body = self._read_chunked()
        elif "content-length" in headers:
            body = self._read_exact(int(headers["content-length"][0]))
        else:
            body = self._read_to_eof()
        return Response(status, headers, body)


def request(host, port, raw, method=None):
    with RawConn(host, port) as conn:
        conn.send(raw)
        if method is None:
            method = raw.split(b" ", 1)[0].decode("latin1")
        return conn.read_response(method)


def http_get(host, port, path, method="GET", body=None, headers=None):
    conn = http.client.HTTPConnection(host, port, timeout=3)
    try:
        conn.request(method, path, body=body, headers=headers or {})
        resp = conn.getresponse()
        data = resp.read()
        return resp.status, dict((k.lower(), v) for k, v in resp.getheaders()), data
    finally:
        conn.close()


TESTS = []


def test(func):
    TESTS.append((func.__name__, func))
    return func


def check(cond, msg):
    if not cond:
        raise AssertionError(msg)


@test
def test_health(host, port):
    status, headers, body = http_get(host, port, "/health")
    check(status == 200, f"status {status}")
    check(body == b"ok", f"body {body!r}")


@test
def test_user_get(host, port):
    status, _, body = http_get(host, port, "/api/v1/users/42")
    check(status == 200, f"status {status}")
    check(json.loads(body) == {"id": "42"}, f"body {body!r}")


@test
def test_user_me(host, port):
    status, _, body = http_get(host, port, "/api/v1/users/me")
    check(status == 200, f"status {status}")
    check(json.loads(body) == {"id": "me"}, f"body {body!r}")


@test
def test_user_posts(host, port):
    status, _, body = http_get(host, port, "/api/v1/users/42/posts")
    check(status == 200, f"status {status}")
    check(json.loads(body) == {"user": "42", "posts": []}, f"body {body!r}")


@test
def test_user_post_single(host, port):
    status, _, body = http_get(host, port, "/api/v1/users/42/posts/7")
    check(status == 200, f"status {status}")
    check(json.loads(body) == {"user": "42", "post": "7"}, f"body {body!r}")


@test
def test_static_catchall(host, port):
    status, _, body = http_get(host, port, "/api/v1/static/css/app.css")
    check(status == 200, f"status {status}")
    check(body == b"static:css/app.css", f"body {body!r}")


@test
def test_assets_catchall(host, port):
    status, _, body = http_get(host, port, "/assets/js/app.js")
    check(status == 200, f"status {status}")
    check(body == b"asset:js/app.js", f"body {body!r}")


@test
def test_orgs_repos_issues(host, port):
    status, _, body = http_get(host, port, "/api/v1/orgs/acme/repos/site/issues")
    check(status == 200, f"status {status}")
    check(
        json.loads(body) == {"org": "acme", "repo": "site", "issues": []},
        f"body {body!r}",
    )


@test
def test_post_users_created(host, port):
    status, _, body = http_get(
        host, port, "/api/v1/users", method="POST", body=b"{}",
        headers={"Content-Length": "2"},
    )
    check(status == 201, f"status {status}")
    check(json.loads(body) == {"id": "1", "name": "alice"}, f"body {body!r}")


@test
def test_delete_user_no_content(host, port):
    status, headers, body = http_get(host, port, "/api/v1/users/42", method="DELETE")
    check(status == 204, f"status {status}")
    check(body == b"", f"body {body!r}")
    check("content-length" not in headers, f"headers {headers}")


@test
def test_not_found_json(host, port):
    status, headers, body = http_get(host, port, "/api/v1/items")
    check(status == 404, f"status {status}")
    check(headers.get("content-type") == "application/json", f"headers {headers}")
    check(json.loads(body) == {"error": "not found"}, f"body {body!r}")


@test
def test_method_not_allowed(host, port):
    status, headers, body = http_get(host, port, "/health", method="PUT")
    check(status == 405, f"status {status}")
    allow = headers.get("allow", "")
    tokens = [t.strip() for t in allow.split(",")]
    check("GET" in tokens, f"Allow {allow!r}")
    check("OPTIONS" in tokens, f"Allow {allow!r}")
    check(json.loads(body) == {"error": "method not allowed"}, f"body {body!r}")


@test
def test_head_health(host, port):
    with RawConn(host, port) as conn:
        conn.send(b"HEAD /health HTTP/1.1\r\nHost: x\r\n\r\n")
        resp = conn.read_response("HEAD")
    check(resp.status == 200, f"status {resp.status}")
    check(resp.header("content-length") == "2", f"headers {resp.headers}")
    check(resp.body == b"", f"body {resp.body!r}")


@test
def test_options_users(host, port):
    with RawConn(host, port) as conn:
        conn.send(b"OPTIONS /api/v1/users HTTP/1.1\r\nHost: x\r\n\r\n")
        resp = conn.read_response("OPTIONS")
    check(resp.status == 204, f"status {resp.status}")
    allow = resp.header("allow") or ""
    tokens = [t.strip() for t in allow.split(",")]
    check("GET" in tokens, f"Allow {allow!r}")
    check("POST" in tokens, f"Allow {allow!r}")
    check("OPTIONS" in tokens, f"Allow {allow!r}")


@test
def test_keep_alive(host, port):
    with RawConn(host, port) as conn:
        for i in range(3):
            conn.send(
                b"GET /health HTTP/1.1\r\nHost: x\r\nConnection: keep-alive\r\n\r\n"
            )
            resp = conn.read_response()
            check(resp.status == 200 and resp.body == b"ok", f"req {i}: {resp.status} {resp.body!r}")


@test
def test_pipelining(host, port):
    req = b"GET /health HTTP/1.1\r\nHost: x\r\n\r\n"
    with RawConn(host, port) as conn:
        conn.send(req + req)
        first = conn.read_response()
        second = conn.read_response()
    check(first.status == 200 and first.body == b"ok", f"first {first.status} {first.body!r}")
    check(second.status == 200 and second.body == b"ok", f"second {second.status} {second.body!r}")


@test
def test_connection_close(host, port):
    with RawConn(host, port) as conn:
        conn.send(b"GET /health HTTP/1.1\r\nHost: x\r\nConnection: close\r\n\r\n")
        resp = conn.read_response()
        check(resp.status == 200 and resp.body == b"ok", f"{resp.status} {resp.body!r}")
        check((resp.header("connection") or "").lower() == "close", f"headers {resp.headers}")
        data = conn.sock.recv(16)
        check(data == b"", f"extra data after close: {data!r}")


@test
def test_chunked_post_keepalive(host, port):
    with RawConn(host, port) as conn:
        conn.send(
            b"POST /api/v1/users HTTP/1.1\r\nHost: x\r\n"
            b"Transfer-Encoding: chunked\r\n\r\n"
            b"2\r\n{}\r\n0\r\n\r\n"
        )
        first = conn.read_response()
        check(first.status == 201, f"status {first.status}")
        check(json.loads(first.body) == {"id": "1", "name": "alice"}, f"body {first.body!r}")
        conn.send(b"GET /health HTTP/1.1\r\nHost: x\r\n\r\n")
        second = conn.read_response()
        check(second.status == 200 and second.body == b"ok", f"{second.status} {second.body!r}")


@test
def test_redirect_trailing_slash_get(host, port):
    status, headers, _ = http_get(host, port, "/health/")
    check(status == 301, f"status {status}")
    check(headers.get("location") == "/health", f"headers {headers}")


@test
def test_trailing_slash_post_not_allowed(host, port):
    status, headers, _ = http_get(host, port, "/health/", method="POST", body=b"{}",
                                  headers={"Content-Length": "2"})
    check(status == 405, f"status {status}")
    allow = headers.get("allow", "")
    check("GET" in [t.strip() for t in allow.split(",")], f"Allow {allow!r}")


@test
def test_redirect_double_slash(host, port):
    status, headers, _ = http_get(host, port, "//api/v1/users")
    check(status == 301, f"status {status}")
    check(headers.get("location") == "/api/v1/users", f"headers {headers}")


@test
def test_redirect_dotdot(host, port):
    status, headers, _ = http_get(host, port, "/api/v1/users/42/..")
    check(status in (301, 308), f"status {status}")
    check(headers.get("location") == "/api/v1/users", f"headers {headers}")


@test
def test_percent_decode_param(host, port):
    status, _, body = http_get(host, port, "/api/v1/users/a%20b")
    check(status == 200, f"status {status}")
    check(json.loads(body) == {"id": "a b"}, f"body {body!r}")


@test
def test_json_escape_param(host, port):
    status, _, body = http_get(host, port, "/api/v1/users/a%22b")
    check(status == 200, f"status {status}")
    check(b'\\"' in body, f"body {body!r}")
    check(json.loads(body) == {"id": 'a"b'}, f"body {body!r}")


@test
def test_content_length_overflow(host, port):
    resp = request(
        host, port,
        b"GET /health HTTP/1.1\r\nHost: x\r\nContent-Length: 18446744073709551616\r\n\r\n",
    )
    check(resp.status in (400, 413), f"status {resp.status}")


@test
def test_content_length_invalid(host, port):
    resp = request(
        host, port,
        b"GET /health HTTP/1.1\r\nHost: x\r\nContent-Length: abc\r\n\r\n",
    )
    check(resp.status == 400, f"status {resp.status}")


@test
def test_duplicate_content_length(host, port):
    resp = request(
        host, port,
        b"POST /api/v1/users HTTP/1.1\r\nHost: x\r\n"
        b"Content-Length: 2\r\nContent-Length: 5\r\n\r\n{}",
    )
    check(resp.status == 400, f"status {resp.status}")


@test
def test_transfer_encoding_gzip(host, port):
    resp = request(
        host, port,
        b"POST /api/v1/users HTTP/1.1\r\nHost: x\r\nTransfer-Encoding: gzip\r\n\r\n",
    )
    check(resp.status == 400, f"status {resp.status}")


@test
def test_transfer_encoding_and_content_length(host, port):
    resp = request(
        host, port,
        b"POST /api/v1/users HTTP/1.1\r\nHost: x\r\n"
        b"Transfer-Encoding: chunked\r\nContent-Length: 2\r\n\r\n"
        b"2\r\n{}\r\n0\r\n\r\n",
    )
    check(resp.status == 400, f"status {resp.status}")


@test
def test_missing_host_http11(host, port):
    resp = request(host, port, b"GET /health HTTP/1.1\r\n\r\n")
    check(resp.status == 400, f"status {resp.status}")


@test
def test_long_trailing_slash_path(host, port):
    path = "/health/" + "a" * 290
    with RawConn(host, port) as conn:
        conn.send(f"GET {path} HTTP/1.1\r\nHost: x\r\n\r\n".encode())
        resp = conn.read_response()
        check(resp.status in (404, 405, 301, 308), f"status {resp.status}")
        conn.send(b"GET /health HTTP/1.1\r\nHost: x\r\n\r\n")
        again = conn.read_response()
        check(again.status == 200 and again.body == b"ok", f"follow-up {again.status}")


@test
def test_encoded_dotdot(host, port):
    status, _, body = http_get(host, port, "/api/v1/users/%2e%2e")
    if status == 200:
        try:
            parsed = json.loads(body)
        except ValueError:
            parsed = {}
        check(parsed.get("id") != "..", f"body {body!r}")
    else:
        check(status in (301, 308, 400, 404), f"status {status}")


@test
def test_invalid_utf8_param(host, port):
    resp = request(host, port, b"GET /api/v1/users/a%ff HTTP/1.1\r\nHost: x\r\n\r\n")
    check(resp.status == 400, f"status {resp.status}")


@test
def test_expect_100_continue(host, port):
    with RawConn(host, port, timeout=2.0) as conn:
        conn.send(
            b"POST /api/v1/users HTTP/1.1\r\nHost: x\r\n"
            b"Content-Length: 2\r\nExpect: 100-continue\r\n\r\n"
        )
        try:
            interim = conn.read_response()
        except socket.timeout:
            raise AssertionError("no 100 Continue received")
        check(interim.status == 100, f"interim status {interim.status}")
        conn.send(b"{}")
        final = conn.read_response()
        check(final.status == 201, f"final status {final.status}")
        check(json.loads(final.body) == {"id": "1", "name": "alice"}, f"body {final.body!r}")


@test
def test_expect_unknown(host, port):
    resp = request(
        host, port,
        b"POST /api/v1/users HTTP/1.1\r\nHost: x\r\n"
        b"Content-Length: 2\r\nExpect: nonsense\r\n\r\n{}",
    )
    check(resp.status == 417, f"status {resp.status}")


@test
def test_encoded_slash_rejected(host, port):
    resp = request(host, port, b"GET /api/v1/users%2Fme HTTP/1.1\r\nHost: x\r\n\r\n")
    check(resp.status == 400, f"status {resp.status}")
    resp = request(host, port, b"GET /api/v1/users%2fme HTTP/1.1\r\nHost: x\r\n\r\n")
    check(resp.status == 400, f"status {resp.status}")


@test
def test_redirect_location_encoded_space(host, port):
    status, headers, _ = http_get(host, port, "/api/v1/users/a%20b/")
    check(status == 301, f"status {status}")
    check(headers.get("location") == "/api/v1/users/a%20b", f"headers {headers}")


@test
def test_redirect_location_encoded_question(host, port):
    status, headers, _ = http_get(host, port, "/api/v1/users/a%3Fb/")
    check(status == 301, f"status {status}")
    location = headers.get("location") or ""
    check("%3F" in location, f"Location {location!r}")
    check("?" not in location, f"Location {location!r}")


@test
def test_head_bad_request_no_body(host, port):
    with RawConn(host, port) as conn:
        conn.send(b"HEAD /health HTTP/1.1\r\n\r\n")
        resp = conn.read_response("HEAD")
    check(resp.status == 400, f"status {resp.status}")
    check(resp.body == b"", f"body {resp.body!r}")
    check(resp.header("content-length") == "23", f"headers {resp.headers}")
    with RawConn(host, port) as conn:
        conn.send(b"HEAD /health HTTP/1.1\r\nHost: x\r\nContent-Length: abc\r\n\r\n")
        resp = conn.read_response("HEAD")
    check(resp.status == 400, f"status {resp.status}")
    check(resp.body == b"", f"body {resp.body!r}")


@test
def test_long_dotdot_path_not_matched(host, port):
    path = "/api/v1/static/" + "a" * 300 + "/../x"
    status, _, _ = http_get(host, port, path)
    check(status in (400, 404), f"status {status}")


def wait_health(host, port, proc, timeout=10.0):
    deadline = time.time() + timeout
    last = None
    while time.time() < deadline:
        if proc.poll() is not None:
            raise RuntimeError(f"server exited with code {proc.returncode}")
        try:
            status, _, body = http_get(host, port, "/health")
            if status == 200 and body == b"ok":
                return
            last = f"{status} {body!r}"
        except OSError as exc:
            last = str(exc)
        time.sleep(0.1)
    raise RuntimeError(f"server not ready: {last}")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", default=str(ROOT / "rattle" / "server.bin"))
    parser.add_argument("--addr", default="127.0.0.1:18080")
    args = parser.parse_args()

    host, port = args.addr.rsplit(":", 1)
    port = int(port)
    binary = os.path.abspath(args.binary)
    if not os.path.exists(binary):
        print(f"binary not found: {binary}")
        return 1

    proc = subprocess.Popen(
        [binary, args.addr],
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    failed = 0
    try:
        wait_health(host, port, proc)
        for name, func in TESTS:
            try:
                func(host, port)
            except Exception as exc:
                failed += 1
                print(f"FAIL {name}: {exc}")
            else:
                print(f"PASS {name}")
    finally:
        if proc.poll() is None:
            proc.terminate()
            try:
                proc.wait(timeout=3)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait()

    total = len(TESTS)
    print(f"TOTAL {total} PASS {total - failed} FAIL {failed}")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
