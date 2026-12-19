package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"sync"
	"syscall"
	"time"
)

const (
	fineLimit  = 2000
	fineStep   = 1
	midLimit   = 20000
	midStep    = 10
	highLimit  = 200000
	highStep   = 100
	topLimit   = 2000000
	topStep    = 1000
	midBase    = fineLimit
	highBase   = midBase + (midLimit-fineLimit)/midStep
	topBase    = highBase + (highLimit-midLimit)/highStep
	overBase   = topBase + (topLimit-highLimit)/topStep
	numBuckets = overBase + 1
)

type histogram struct {
	counts []uint64
	sum    uint64
	max    uint64
	count  uint64
}

func newHistogram() *histogram {
	return &histogram{counts: make([]uint64, numBuckets)}
}

func bucketIndex(v uint64) int {
	switch {
	case v < fineLimit:
		return int(v / fineStep)
	case v < midLimit:
		return midBase + int((v-fineLimit)/midStep)
	case v < highLimit:
		return highBase + int((v-midLimit)/highStep)
	case v < topLimit:
		return topBase + int((v-highLimit)/highStep)
	default:
		return overBase
	}
}

func bucketBounds(i int) (uint64, uint64) {
	switch {
	case i < midBase:
		lo := uint64(i * fineStep)
		return lo, lo + fineStep - 1
	case i < highBase:
		lo := uint64(fineLimit + (i-midBase)*midStep)
		return lo, lo + midStep - 1
	case i < topBase:
		lo := uint64(midLimit + (i-highBase)*highStep)
		return lo, lo + highStep - 1
	case i < overBase:
		lo := uint64(highLimit + (i-topBase)*topStep)
		return lo, lo + topStep - 1
	default:
		return topLimit, topLimit
	}
}

func (h *histogram) record(us uint64) {
	h.counts[bucketIndex(us)]++
	h.sum += us
	h.count++
	if us > h.max {
		h.max = us
	}
}

func (h *histogram) merge(o *histogram) {
	for i, c := range o.counts {
		h.counts[i] += c
	}
	h.sum += o.sum
	h.count += o.count
	if o.max > h.max {
		h.max = o.max
	}
}

func (h *histogram) percentile(p float64) uint64 {
	if h.count == 0 {
		return 0
	}
	target := uint64(float64(h.count) * p)
	if target == 0 {
		target = 1
	}
	var acc uint64
	for i, c := range h.counts {
		acc += c
		if acc >= target {
			lo, hi := bucketBounds(i)
			if i == overBase {
				return h.max
			}
			return (lo + hi + 1) / 2
		}
	}
	return h.max
}

func (h *histogram) mean() float64 {
	if h.count == 0 {
		return 0
	}
	return float64(h.sum) / float64(h.count)
}

type reqSpec struct {
	raw  []byte
	want int
}

var schedule = [100]int{
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
	2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2,
	3, 3, 3, 3, 3, 3, 3, 3, 3, 3,
	4, 4, 4, 4, 4, 4, 4, 4, 4, 4,
	5, 5, 5, 5, 5, 5, 5, 5, 5, 5,
}

func buildSpecs() []reqSpec {
	req := func(s string) []byte { return []byte(s) }
	return []reqSpec{
		{raw: req("GET /health HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: keep-alive\r\n\r\n"), want: 200},
		{raw: req("GET /api/v1/users/42 HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: keep-alive\r\n\r\n"), want: 200},
		{raw: req("GET /api/v1/posts/123/comments HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: keep-alive\r\n\r\n"), want: 200},
		{raw: req("POST /api/v1/users HTTP/1.1\r\nHost: 127.0.0.1\r\nContent-Type: application/json\r\nContent-Length: 2\r\nConnection: keep-alive\r\n\r\n{}"), want: 201},
		{raw: req("GET /api/v1/static/css/app.css HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: keep-alive\r\n\r\n"), want: 200},
		{raw: req("DELETE /health HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: keep-alive\r\n\r\n"), want: 405},
	}
}

type workerResult struct {
	hist    *histogram
	total   uint64
	errors  uint64
	reconns uint64
}

type worker struct {
	addr   string
	conn   net.Conn
	buf    []byte
	n      int
	specs  []reqSpec
	hist   *histogram
	total  uint64
	errors uint64
	reconc uint64
}

func (w *worker) connect() {
	c, err := net.DialTimeout("tcp", w.addr, 2*time.Second)
	if err != nil {
		time.Sleep(10 * time.Millisecond)
		return
	}
	if tc, ok := c.(*net.TCPConn); ok {
		_ = tc.SetNoDelay(true)
	}
	w.conn = c
	w.n = 0
}

func (w *worker) drop() {
	if w.conn != nil {
		_ = w.conn.Close()
		w.conn = nil
	}
	w.n = 0
	w.reconc++
}

func isCleanClose(err error) bool {
	return errors.Is(err, io.EOF) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.EPIPE)
}

func (w *worker) fill() error {
	if w.n == len(w.buf) {
		return io.ErrShortBuffer
	}
	r, err := w.conn.Read(w.buf[w.n:])
	w.n += r
	if err != nil {
		return err
	}
	return nil
}

var sep = []byte("\r\n\r\n")

func headerEnd(buf []byte, n int) int {
	return bytes.Index(buf[:n], sep)
}

func lowerEq(b []byte, s string) bool {
	if len(b) != len(s) {
		return false
	}
	for i := 0; i < len(b); i++ {
		c := b[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != s[i] {
			return false
		}
	}
	return true
}

func parseContentLength(buf []byte, hdrEnd int) int {
	i := bytes.IndexByte(buf[:hdrEnd], '\n')
	if i < 0 {
		return -1
	}
	i++
	for i < hdrEnd {
		j := bytes.IndexByte(buf[i:hdrEnd], '\n')
		line := buf[i:hdrEnd]
		if j >= 0 {
			line = buf[i : i+j]
		}
		if len(line) > 15 && lowerEq(line[:15], "content-length:") {
			v := 0
			ok := false
			for _, c := range line[15:] {
				if c == ' ' || c == '\t' {
					continue
				}
				if c == '\r' || c == '\n' {
					break
				}
				if c < '0' || c > '9' {
					return -1
				}
				v = v*10 + int(c-'0')
				ok = true
			}
			if ok {
				return v
			}
			return -1
		}
		if j < 0 {
			break
		}
		i += j + 1
	}
	return -1
}

func (w *worker) exchange(want int) bool {
	for {
		headerAt := headerEnd(w.buf, w.n)
		if headerAt >= 0 {
			status := int(w.buf[9]-'0')*100 + int(w.buf[10]-'0')*10 + int(w.buf[11]-'0')
			cl := parseContentLength(w.buf, headerAt)
			var need int
			if cl >= 0 {
				need = headerAt + 4 + cl
			} else if status == 204 || status == 304 {
				need = headerAt + 4
			} else {
				w.errors++
				w.drop()
				return false
			}
			for w.n < need {
				if err := w.fill(); err != nil {
					w.drop()
					return false
				}
			}
			left := w.n - need
			if left > 0 {
				copy(w.buf[:left], w.buf[need:w.n])
			}
			w.n = left
			if status != want {
				w.errors++
			}
			return true
		}
		if err := w.fill(); err != nil {
			if !isCleanClose(err) {
				w.errors++
			}
			w.drop()
			return false
		}
	}
}

func (w *worker) run(warmup, duration time.Duration, wg *sync.WaitGroup, out *workerResult) {
	defer wg.Done()
	w.buf = make([]byte, 64*1024)
	w.hist = newHistogram()

	start := time.Now()
	warmEnd := start.Add(warmup)
	end := warmEnd.Add(duration)

	w.connect()

	idx := 0
	for {
		t0 := time.Now()
		if !t0.Before(end) {
			break
		}
		if w.conn == nil {
			w.connect()
			if w.conn == nil {
				continue
			}
		}
		spec := &w.specs[schedule[idx%100]]
		idx++

		_, err := w.conn.Write(spec.raw)
		measured := !t0.Before(warmEnd)
		if err != nil {
			if !isCleanClose(err) {
				w.errors++
			}
			w.drop()
			if measured {
				w.total++
			}
			continue
		}
		ok := w.exchange(spec.want)
		lat := uint64(time.Since(t0).Microseconds())
		if measured {
			w.total++
			if ok {
				w.hist.record(lat)
			}
		}
	}

	if w.conn != nil {
		_ = w.conn.Close()
		w.conn = nil
	}
	out.hist = w.hist
	out.total = w.total
	out.errors = w.errors
	out.reconns = w.reconc
}

func main() {
	addr := flag.String("addr", "127.0.0.1:18080", "target address")
	workers := flag.Int("c", 64, "number of workers/connections")
	duration := flag.Duration("d", 5*time.Second, "measurement duration")
	warmup := flag.Duration("warmup", time.Second, "warmup duration")
	flag.Parse()

	specs := buildSpecs()
	results := make([]workerResult, *workers)

	var wg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		ws := &worker{addr: *addr, specs: specs}
		wg.Add(1)
		go ws.run(*warmup, *duration, &wg, &results[i])
	}
	wg.Wait()

	totalHist := newHistogram()
	var total, errs, reconns uint64
	for i := range results {
		total += results[i].total
		errs += results[i].errors
		reconns += results[i].reconns
		totalHist.merge(results[i].hist)
	}
	_ = reconns

	rps := float64(total) / duration.Seconds()
	fmt.Printf("rps=%.2f total=%d errors=%d p50_us=%d p90_us=%d p99_us=%d mean_us=%.2f\n",
		rps, total, errs,
		totalHist.percentile(0.50),
		totalHist.percentile(0.90),
		totalHist.percentile(0.99),
		totalHist.mean(),
	)
}
