package main

import (
	"errors"
	"io"
	"net"
)

const (
	maxHeader = 65536
	maxBody   = 1048576
	bufCap    = 73728
	scratchSz = 8192
)

type parsedHead struct {
	method         int
	isHead         bool
	isOptions      bool
	close          bool
	contentLength  int
	expectContinue bool
	pathStart      int
	pathEnd        int
}

type conn struct {
	nc      net.Conn
	buf     []byte
	path    []byte
	body    []byte
	out     []byte
	scratch []byte
	params  [maxParams][]byte
}

func eqBytes(a []byte, s string) bool {
	if len(a) != len(s) {
		return false
	}
	for i := range a {
		if a[i] != s[i] {
			return false
		}
	}
	return true
}

func eqFold(a []byte, s string) bool {
	if len(a) != len(s) {
		return false
	}
	for i := range a {
		c := a[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != s[i] {
			return false
		}
	}
	return true
}

func isTokenByte(b byte) bool {
	if b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || b >= '0' && b <= '9' {
		return true
	}
	switch b {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	}
	return false
}

func headerHasToken(value []byte, token string) bool {
	i := 0
	for i < len(value) {
		for i < len(value) && (value[i] == ' ' || value[i] == '\t' || value[i] == ',') {
			i++
		}
		start := i
		for i < len(value) && value[i] != ',' {
			i++
		}
		end := i
		for end > start && (value[end-1] == ' ' || value[end-1] == '\t') {
			end--
		}
		if end > start && eqFold(value[start:end], token) {
			return true
		}
		if i < len(value) && value[i] == ',' {
			i++
		}
	}
	return false
}

func parseHead(buf []byte, headEnd int, p *parsedHead) int {
	hb := buf[:headEnd]
	lf := findByteSIMD(hb, vecLF, 0)
	if lf < 0 || lf == 0 || hb[lf-1] != '\r' {
		return 400
	}
	lineEnd := lf - 1
	sp1 := findByteSIMD(hb, vecSpace, 0)
	if sp1 <= 0 || sp1 >= lineEnd {
		return 400
	}
	sp2 := findByteSIMD(hb, vecSpace, sp1+1)
	if sp2 <= sp1+1 || sp2 >= lineEnd {
		return 400
	}
	for i := 0; i < sp1; i++ {
		if hb[i] < 'A' || hb[i] > 'Z' {
			return 400
		}
	}
	ts := sp1 + 1
	te := sp2
	if hb[ts] != '/' {
		return 400
	}
	for i := ts; i < te; i++ {
		c := hb[i]
		if c <= 0x20 || c >= 0x7f {
			return 400
		}
	}
	version := hb[sp2+1 : lineEnd]
	http10 := false
	if eqBytes(version, "HTTP/1.1") {
		http10 = false
	} else if eqBytes(version, "HTTP/1.0") {
		http10 = true
	} else {
		return 400
	}
	method := hb[:sp1]
	methodIdx := -1
	isHead := false
	isOptions := false
	switch {
	case eqBytes(method, "GET"):
		methodIdx = miGet
	case eqBytes(method, "POST"):
		methodIdx = miPost
	case eqBytes(method, "PUT"):
		methodIdx = miPut
	case eqBytes(method, "PATCH"):
		methodIdx = miPatch
	case eqBytes(method, "DELETE"):
		methodIdx = miDelete
	case eqBytes(method, "HEAD"):
		methodIdx = miGet
		isHead = true
	case eqBytes(method, "OPTIONS"):
		isOptions = true
	}
	pathEnd := te
	q := findByteSIMD(hb, vecQuestion, ts)
	if q >= 0 && q < te {
		pathEnd = q
	}
	if pathEnd == ts {
		return 400
	}

	contentLength := 0
	hasCL := false
	hasTE := false
	expectContinue := false
	hostCount := 0
	closeTok := false
	keepTok := false

	pos := lf + 1
	for pos < headEnd {
		nl := findByteSIMD(hb, vecLF, pos)
		if nl < 0 || nl >= headEnd || nl <= pos || hb[nl-1] != '\r' {
			return 400
		}
		e := nl - 1
		if e == pos {
			pos = nl + 1
			break
		}
		if hb[pos] == ' ' || hb[pos] == '\t' {
			return 400
		}
		colon := pos
		for colon < e && hb[colon] != ':' {
			colon++
		}
		if colon == pos || colon >= e {
			return 400
		}
		for i := pos; i < colon; i++ {
			if !isTokenByte(hb[i]) {
				return 400
			}
		}
		vs := colon + 1
		ve := e
		for vs < ve && (hb[vs] == ' ' || hb[vs] == '\t') {
			vs++
		}
		for ve > vs && (hb[ve-1] == ' ' || hb[ve-1] == '\t') {
			ve--
		}
		for i := vs; i < ve; i++ {
			c := hb[i]
			if (c < 0x20 && c != '\t') || c == 0x7f {
				return 400
			}
		}
		name := hb[pos:colon]
		value := hb[vs:ve]
		switch {
		case eqFold(name, "content-length"):
			if hasCL || len(value) == 0 {
				return 400
			}
			cl := 0
			for i := 0; i < len(value); i++ {
				c := value[i]
				if c < '0' || c > '9' {
					return 400
				}
				if i >= 10 {
					return 413
				}
				cl = cl*10 + int(c-'0')
				if cl > maxBody {
					return 413
				}
			}
			hasCL = true
			contentLength = cl
		case eqFold(name, "transfer-encoding"):
			hasTE = true
		case eqFold(name, "host"):
			hostCount++
			if hostCount > 1 || len(value) == 0 {
				return 400
			}
		case eqFold(name, "expect"):
			if !eqFold(value, "100-continue") {
				return 417
			}
			expectContinue = true
		case eqFold(name, "connection"):
			if headerHasToken(value, "close") {
				closeTok = true
			}
			if headerHasToken(value, "keep-alive") {
				keepTok = true
			}
		}
		pos = nl + 1
	}
	if hasTE && hasCL {
		return 400
	}
	if hasTE {
		return 400
	}
	if !http10 && hostCount == 0 {
		return 400
	}
	closeConn := closeTok
	if http10 && !keepTok {
		closeConn = true
	}
	p.method = methodIdx
	p.isHead = isHead
	p.isOptions = isOptions
	p.close = closeConn
	p.contentLength = contentLength
	p.expectContinue = expectContinue
	p.pathStart = ts
	p.pathEnd = pathEnd
	return 0
}

func errorResp(code int) *respSet {
	switch code {
	case 413:
		return &preTooLarge
	case 417:
		return &preExpectFail
	case 431:
		return &preHeadersBig
	default:
		return &preBadRequest
	}
}

func (c *conn) writePre(rs *respSet, head, closeConn bool) bool {
	b := pickResp(rs, head, closeConn)
	_, err := c.nc.Write(b)
	return err == nil
}

func (c *conn) writeOut() bool {
	_, err := c.nc.Write(c.out)
	return err == nil
}

func (c *conn) readMore() (int, error) {
	return c.nc.Read(c.buf[len(c.buf):cap(c.buf)])
}

func (c *conn) serve(r *router) {
	defer c.nc.Close()
	c.buf = make([]byte, 0, bufCap)
	c.path = make([]byte, 0, 256)
	c.body = make([]byte, 0, 256)
	c.out = make([]byte, 0, 512)
	c.scratch = make([]byte, scratchSz)
	scanFrom := 0
	for {
		var headEnd int
		for {
			headEnd = findHeaderEnd(c.buf, scanFrom)
			if headEnd >= 0 {
				if headEnd > maxHeader {
					c.writePre(&preHeadersBig, false, true)
					return
				}
				break
			}
			if len(c.buf) > maxHeader {
				c.writePre(&preHeadersBig, false, true)
				return
			}
			if len(c.buf) >= 3 {
				scanFrom = len(c.buf) - 3
			} else {
				scanFrom = 0
			}
			n, err := c.readMore()
			if n > 0 {
				c.buf = c.buf[:len(c.buf)+n]
			}
			if err != nil {
				if n == 0 {
					return
				}
				if errors.Is(err, io.EOF) && n == 0 {
					return
				}
			}
		}

		var ph parsedHead
		code := parseHead(c.buf, headEnd, &ph)
		if code != 0 {
			c.writePre(errorResp(code), false, true)
			return
		}
		c.path = append(c.path[:0], c.buf[ph.pathStart:ph.pathEnd]...)

		if ph.expectContinue && ph.contentLength > 0 {
			if _, err := c.nc.Write([]byte("HTTP/1.1 100 Continue\r\n\r\n")); err != nil {
				return
			}
		}

		consumed := headEnd + ph.contentLength
		if consumed > len(c.buf) {
			remaining := consumed - len(c.buf)
			c.buf = c.buf[:0]
			for remaining > 0 {
				want := remaining
				if want > len(c.scratch) {
					want = len(c.scratch)
				}
				n, err := c.nc.Read(c.scratch[:want])
				if n > 0 {
					remaining -= n
				}
				if err != nil {
					if n == 0 || remaining > 0 {
						return
					}
				}
				if n == 0 && err == nil {
					continue
				}
			}
		} else {
			left := len(c.buf) - consumed
			if left > 0 {
				copy(c.buf[:left], c.buf[consumed:])
			}
			c.buf = c.buf[:left]
		}
		scanFrom = 0

		head := ph.isHead
		closeConn := ph.close
		kind, rid, allow, _ := r.match(ph.method, c.path, &c.params)
		switch kind {
		case matchFound:
			def := &routes[rid-1]
			if def.kind == kindStatic {
				if !c.writePre(&def.pre, head, closeConn) {
					return
				}
			} else {
				c.buildDynamicBody(def.kind)
				c.out = appendResponse(c.out[:0], def.status, def.ctype, c.body, nil, head, closeConn, false)
				if !c.writeOut() {
					return
				}
			}
		case matchMethodNotAllowed:
			var abuf [64]byte
			allowBytes := appendAllow(abuf[:0], allow)
			if ph.isOptions {
				c.out = appendResponse(c.out[:0], "204 No Content", "", nil, allowBytes, false, closeConn, true)
			} else {
				c.out = appendResponse(c.out[:0], "405 Method Not Allowed", ctJSON, bodyMethodNotAllowed, allowBytes, head, closeConn, false)
			}
			if !c.writeOut() {
				return
			}
		default:
			if !c.writePre(&preNotFound, head, closeConn) {
				return
			}
		}
		if closeConn {
			return
		}
	}
}

func runServer(addr string, r *router) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	for {
		nc, err := ln.Accept()
		if err != nil {
			return err
		}
		if tc, ok := nc.(*net.TCPConn); ok {
			_ = tc.SetNoDelay(true)
		}
		c := &conn{nc: nc}
		go c.serve(r)
	}
}
