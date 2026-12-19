package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

var benchPaths = [8][]byte{
	[]byte("/api/v1/users/42"),
	[]byte("/api/v1/users/42/posts"),
	[]byte("/api/v1/users/42/posts/7"),
	[]byte("/api/v1/posts/99"),
	[]byte("/api/v1/static/css/app.css"),
	[]byte("/api/v1/categories/books/items"),
	[]byte("/api/v1/users/me"),
	[]byte("/api/v1/orgs/acme/repos/site/issues"),
}

var benchCycle = [16]int{0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7}

func runRouteBench(r *router, iterations int) {
	var params [maxParams][]byte
	start := time.Now()
	checksum := 0
	for i := 0; i < iterations; i++ {
		idx := benchCycle[i&15]
		kind, rid, _, count := r.match(miGet, benchPaths[idx], &params)
		if kind == matchFound {
			checksum += int(rid)
		} else {
			checksum += 1000
		}
		checksum += count
	}
	elapsed := time.Since(start).Nanoseconds()
	ns := float64(elapsed) / float64(iterations)
	fmt.Printf("ns_per_match=%.2f matches=%d checksum=%d\n", ns, iterations, checksum)
}

func isDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func main() {
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		if args[i] == "-route-bench" || args[i] == "--route-bench" {
			if i+1 >= len(args) || !isDigits(args[i+1]) {
				next := make([]string, 0, len(args)+1)
				next = append(next, args[:i+1]...)
				next = append(next, "1000000")
				next = append(next, args[i+1:]...)
				args = next
			}
			break
		}
	}
	addr := flag.String("addr", "127.0.0.1:18080", "listen address")
	iterations := flag.Int("route-bench", 0, "number of matches")
	flag.CommandLine.Parse(args)

	initRoutes()
	r := newRouter()
	for i := range routes {
		r.add(&routes[i])
	}
	initResponses()

	if *iterations > 0 {
		runRouteBench(r, *iterations)
		return
	}
	if err := runServer(*addr, r); err != nil {
		_, _ = fmt.Fprintln(flag.CommandLine.Output(), err)
	}
}
