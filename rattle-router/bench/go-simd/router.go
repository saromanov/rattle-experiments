package main

import "simd"

const (
	miGet = iota
	miPost
	miPut
	miPatch
	miDelete
	methodSlotCount
)

const (
	matchNotFound = iota
	matchFound
	matchMethodNotAllowed
)

const maxParams = 4

var vectorLen = func() int {
	var v simd.Uint8s
	return v.Len()
}()

var vecCR = simd.BroadcastUint8s('\r')
var vecLF = simd.BroadcastUint8s('\n')
var vecSlash = simd.BroadcastUint8s('/')
var vecSpace = simd.BroadcastUint8s(' ')
var vecQuestion = simd.BroadcastUint8s('?')
var vecColon = simd.BroadcastUint8s(':')

func findByteSIMD(buf []byte, v simd.Uint8s, from int) int {
	if from < 0 {
		from = 0
	}
	i := from
	for i < len(buf) {
		rem := len(buf) - i
		var chunk simd.Uint8s
		if rem >= vectorLen {
			chunk = simd.LoadUint8s(buf[i : i+vectorLen])
		} else {
			chunk, _ = simd.LoadUint8sPart(buf[i:])
		}
		m := chunk.Equal(v)
		if m.Any() {
			pos := i + m.TrailingZeros()
			if pos < len(buf) {
				return pos
			}
			return -1
		}
		if rem < vectorLen {
			return -1
		}
		i += vectorLen
	}
	return -1
}

func findHeaderEnd(buf []byte, from int) int {
	if from < 0 {
		from = 0
	}
	i := from
	for i < len(buf) {
		rem := len(buf) - i
		var chunk simd.Uint8s
		if rem >= vectorLen {
			chunk = simd.LoadUint8s(buf[i : i+vectorLen])
		} else {
			chunk, _ = simd.LoadUint8sPart(buf[i:])
		}
		m := chunk.Equal(vecCR)
		if m.Any() {
			p := i + m.TrailingZeros()
			if p+3 >= len(buf) {
				return -1
			}
			if buf[p+1] == '\n' && buf[p+2] == '\r' && buf[p+3] == '\n' {
				return p + 4
			}
			i = p + 1
			continue
		}
		if rem < vectorLen {
			return -1
		}
		i += vectorLen
	}
	return -1
}

func simdEqualBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) < 16 {
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	i := 0
	for i+vectorLen <= len(a) {
		va := simd.LoadUint8s(a[i : i+vectorLen])
		vb := simd.LoadUint8s(b[i : i+vectorLen])
		if !va.Equal(vb).All() {
			return false
		}
		i += vectorLen
	}
	if i < len(a) {
		va, _ := simd.LoadUint8sPart(a[i:])
		vb, _ := simd.LoadUint8sPart(b[i:])
		if !va.Equal(vb).All() {
			return false
		}
	}
	return true
}

type staticEdge struct {
	seg   []byte
	child *trieNode
}

type trieNode struct {
	statics  []staticEdge
	param    *trieNode
	catch    *trieNode
	handlers [methodSlotCount]uint16
	mask     uint8
}

type router struct {
	root *trieNode
}

func newRouter() *router {
	return &router{root: &trieNode{}}
}

func (r *router) add(def *routeDef) {
	segs := splitRoute(def.path)
	n := r.root
	for _, seg := range segs {
		if len(seg) == 0 {
			continue
		}
		switch seg[0] {
		case ':':
			if n.param == nil {
				n.param = &trieNode{}
			}
			n = n.param
		case '*':
			if n.catch == nil {
				n.catch = &trieNode{}
			}
			n = n.catch
		default:
			found := -1
			for i := range n.statics {
				if string(n.statics[i].seg) == seg {
					found = i
					break
				}
			}
			if found < 0 {
				n.statics = append(n.statics, staticEdge{seg: []byte(seg), child: &trieNode{}})
				found = len(n.statics) - 1
			}
			n = n.statics[found].child
		}
	}
	n.handlers[def.method] = uint16(def.id)
	n.mask |= 1 << uint(def.method)
}

func splitRoute(path string) []string {
	var out []string
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			if i > start {
				out = append(out, path[start:i])
			}
			start = i + 1
		}
	}
	if start < len(path) {
		out = append(out, path[start:])
	}
	return out
}

func (r *router) match(method int, path []byte, params *[maxParams][]byte) (int, uint16, uint8, int) {
	if len(path) == 0 || path[0] != '/' {
		return matchNotFound, 0, 0, 0
	}
	np := 0
	kind, rid, allow := matchNode(r.root, method, path, 0, params, &np)
	if kind == matchFound {
		return kind, rid, allow, np
	}
	return kind, 0, allow, 0
}

func matchNode(n *trieNode, method int, path []byte, pos int, params *[maxParams][]byte, np *int) (int, uint16, uint8) {
	if pos == len(path) {
		if n.mask != 0 {
			if method >= 0 && method < methodSlotCount {
				if rid := n.handlers[method]; rid != 0 {
					return matchFound, rid, n.mask
				}
			}
			return matchMethodNotAllowed, 0, n.mask
		}
		return matchNotFound, 0, 0
	}
	if path[pos] != '/' {
		return matchNotFound, 0, 0
	}
	segStart := pos + 1
	if segStart >= len(path) {
		return matchNotFound, 0, 0
	}
	slash := findByteSIMD(path, vecSlash, segStart)
	segEnd := len(path)
	nextPos := len(path)
	if slash >= 0 {
		segEnd = slash
		nextPos = slash
	}
	seg := path[segStart:segEnd]
	if len(seg) == 0 {
		return matchNotFound, 0, 0
	}
	for i := range n.statics {
		if simdEqualBytes(seg, n.statics[i].seg) {
			kind, rid, allow := matchNode(n.statics[i].child, method, path, nextPos, params, np)
			if kind != matchNotFound {
				return kind, rid, allow
			}
		}
	}
	if n.param != nil && *np < len(params) {
		save := *np
		params[save] = seg
		*np = save + 1
		kind, rid, allow := matchNode(n.param, method, path, nextPos, params, np)
		if kind != matchNotFound {
			return kind, rid, allow
		}
		*np = save
	}
	if n.catch != nil && *np < len(params) {
		save := *np
		params[save] = path[segStart:]
		*np = save + 1
		kind, rid, allow := matchNode(n.catch, method, path, len(path), params, np)
		if kind != matchNotFound {
			return kind, rid, allow
		}
		*np = save
	}
	return matchNotFound, 0, 0
}
