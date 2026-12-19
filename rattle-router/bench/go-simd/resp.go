package main

import "strconv"

type respSet struct {
	keep      []byte
	close     []byte
	headKeep  []byte
	headClose []byte
}

var (
	preNotFound   respSet
	preBadRequest respSet
	preTooLarge   respSet
	preExpectFail respSet
	preHeadersBig respSet
)

func appendResponse(dst []byte, status, ctype string, body, allow []byte, head, closeConn, noLength bool) []byte {
	dst = append(dst, "HTTP/1.1 "...)
	dst = append(dst, status...)
	dst = append(dst, "\r\nServer: go-simd-router\r\nConnection: "...)
	if closeConn {
		dst = append(dst, "close"...)
	} else {
		dst = append(dst, "keep-alive"...)
	}
	dst = append(dst, "\r\n"...)
	if len(allow) > 0 {
		dst = append(dst, "Allow: "...)
		dst = append(dst, allow...)
		dst = append(dst, "\r\n"...)
	}
	if !noLength {
		if len(ctype) > 0 {
			dst = append(dst, "Content-Type: "...)
			dst = append(dst, ctype...)
			dst = append(dst, "\r\n"...)
		}
		dst = append(dst, "Content-Length: "...)
		dst = strconv.AppendInt(dst, int64(len(body)), 10)
		dst = append(dst, "\r\n"...)
	}
	dst = append(dst, "\r\n"...)
	if !head && !noLength {
		dst = append(dst, body...)
	}
	return dst
}

func buildRespSet(status, ctype string, body []byte, noLength bool) respSet {
	var rs respSet
	rs.keep = appendResponse(nil, status, ctype, body, nil, false, false, noLength)
	rs.close = appendResponse(nil, status, ctype, body, nil, false, true, noLength)
	rs.headKeep = appendResponse(nil, status, ctype, body, nil, true, false, noLength)
	rs.headClose = appendResponse(nil, status, ctype, body, nil, true, true, noLength)
	return rs
}

func initResponses() {
	preNotFound = buildRespSet("404 Not Found", ctJSON, bodyNotFound, false)
	preBadRequest = buildRespSet("400 Bad Request", ctJSON, bodyBadRequest, false)
	preTooLarge = buildRespSet("413 Payload Too Large", ctJSON, bodyTooLarge, false)
	preExpectFail = buildRespSet("417 Expectation Failed", ctJSON, bodyExpectFailed, false)
	preHeadersBig = buildRespSet("431 Request Header Fields Too Large", ctJSON, bodyHeadersTooLarge, false)
	for i := range routes {
		d := &routes[i]
		if d.kind == kindStatic {
			d.pre = buildRespSet(d.status, d.ctype, d.body, d.status == "204 No Content")
		}
	}
}

func pickResp(rs *respSet, head, closeConn bool) []byte {
	if closeConn {
		if head {
			return rs.headClose
		}
		return rs.close
	}
	if head {
		return rs.headKeep
	}
	return rs.keep
}

func appendAllow(dst []byte, mask uint8) []byte {
	first := true
	if mask&(1<<miGet) != 0 {
		dst = append(dst, "GET, HEAD"...)
		first = false
	}
	if mask&(1<<miPost) != 0 {
		if !first {
			dst = append(dst, ", "...)
		}
		dst = append(dst, "POST"...)
		first = false
	}
	if mask&(1<<miPut) != 0 {
		if !first {
			dst = append(dst, ", "...)
		}
		dst = append(dst, "PUT"...)
		first = false
	}
	if mask&(1<<miPatch) != 0 {
		if !first {
			dst = append(dst, ", "...)
		}
		dst = append(dst, "PATCH"...)
		first = false
	}
	if mask&(1<<miDelete) != 0 {
		if !first {
			dst = append(dst, ", "...)
		}
		dst = append(dst, "DELETE"...)
		first = false
	}
	if !first {
		dst = append(dst, ", "...)
	}
	dst = append(dst, "OPTIONS"...)
	return dst
}

func appendJSONBytes(dst, src []byte) []byte {
	const hex = "0123456789abcdef"
	for _, c := range src {
		switch c {
		case '"':
			dst = append(dst, '\\', '"')
		case '\\':
			dst = append(dst, '\\', '\\')
		case '\n':
			dst = append(dst, '\\', 'n')
		case '\r':
			dst = append(dst, '\\', 'r')
		case '\t':
			dst = append(dst, '\\', 't')
		default:
			if c < 0x20 {
				dst = append(dst, '\\', 'u', '0', '0', hex[c>>4], hex[c&15])
			} else {
				dst = append(dst, c)
			}
		}
	}
	return dst
}

func (c *conn) buildDynamicBody(kind int) {
	c.body = c.body[:0]
	p0 := c.params[0]
	p1 := c.params[1]
	switch kind {
	case kindID:
		c.body = append(c.body, `{"id":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `"}`...)
	case kindUpdated:
		c.body = append(c.body, `{"updated":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `"}`...)
	case kindPatched:
		c.body = append(c.body, `{"patched":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `"}`...)
	case kindUserPosts:
		c.body = append(c.body, `{"user":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `","posts":[]}`...)
	case kindUserPost:
		c.body = append(c.body, `{"user":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `","post":"`...)
		c.body = appendJSONBytes(c.body, p1)
		c.body = append(c.body, `"}`...)
	case kindUser:
		c.body = append(c.body, `{"user":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `"}`...)
	case kindPostComments:
		c.body = append(c.body, `{"post":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `","comments":[]}`...)
	case kindPostCommentCreated:
		c.body = append(c.body, `{"post":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `","id":"1"}`...)
	case kindCategory:
		c.body = append(c.body, `{"category":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `"}`...)
	case kindCategoryItems:
		c.body = append(c.body, `{"category":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `","items":[]}`...)
	case kindUserV2:
		c.body = append(c.body, `{"id":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `","v":2}`...)
	case kindOrderItem:
		c.body = append(c.body, `{"order":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `","item":"`...)
		c.body = appendJSONBytes(c.body, p1)
		c.body = append(c.body, `"}`...)
	case kindDownload:
		c.body = append(c.body, `{"download":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `"}`...)
	case kindTeamMembers:
		c.body = append(c.body, `{"team":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `","members":[]}`...)
	case kindOrgRepo:
		c.body = append(c.body, `{"org":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `","repo":"`...)
		c.body = appendJSONBytes(c.body, p1)
		c.body = append(c.body, `"}`...)
	case kindOrgRepoIssues:
		c.body = append(c.body, `{"org":"`...)
		c.body = appendJSONBytes(c.body, p0)
		c.body = append(c.body, `","repo":"`...)
		c.body = appendJSONBytes(c.body, p1)
		c.body = append(c.body, `","issues":[]}`...)
	case kindStaticPath:
		c.body = append(c.body, "static:"...)
		c.body = append(c.body, p0...)
	case kindAssetPath:
		c.body = append(c.body, "asset:"...)
		c.body = append(c.body, p0...)
	}
}
