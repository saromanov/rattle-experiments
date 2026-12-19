package main

import (
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/julienschmidt/httprouter"
)

type route struct {
	method string
	path   string
	id     int
}

var routesFn = func() []route {
	return []route{
		{"GET", "/health", 1},
		{"GET", "/api/v1/users", 2},
		{"POST", "/api/v1/users", 3},
		{"GET", "/api/v1/users/me", 4},
		{"GET", "/api/v1/users/:id", 5},
		{"PUT", "/api/v1/users/:id", 6},
		{"PATCH", "/api/v1/users/:id", 7},
		{"DELETE", "/api/v1/users/:id", 8},
		{"GET", "/api/v1/users/:id/posts", 9},
		{"GET", "/api/v1/users/:id/posts/:post_id", 10},
		{"GET", "/api/v1/users/:id/settings", 11},
		{"GET", "/api/v1/posts", 12},
		{"POST", "/api/v1/posts", 13},
		{"GET", "/api/v1/posts/:id", 14},
		{"PUT", "/api/v1/posts/:id", 15},
		{"DELETE", "/api/v1/posts/:id", 16},
		{"GET", "/api/v1/posts/:id/comments", 17},
		{"POST", "/api/v1/posts/:id/comments", 18},
		{"GET", "/api/v1/comments/:id", 19},
		{"GET", "/api/v1/categories", 20},
		{"GET", "/api/v1/categories/:slug", 21},
		{"GET", "/api/v1/categories/:slug/items", 22},
		{"GET", "/api/v1/search", 23},
		{"GET", "/api/v1/static/*filepath", 24},
		{"GET", "/api/v2/users/:id", 25},
		{"GET", "/api/v2/orders/:order_id/items/:item_id", 26},
		{"GET", "/admin", 27},
		{"GET", "/admin/users", 28},
		{"POST", "/admin/users", 29},
		{"GET", "/admin/users/:id", 30},
		{"DELETE", "/admin/users/:id", 31},
		{"GET", "/admin/stats", 32},
		{"GET", "/admin/logs", 33},
		{"GET", "/metrics", 34},
		{"GET", "/version", 35},
		{"GET", "/api/v1/tags", 36},
		{"GET", "/api/v1/tags/:id", 37},
		{"GET", "/api/v1/notifications", 38},
		{"GET", "/api/v1/notifications/:id", 39},
		{"GET", "/api/v1/media/:id", 40},
		{"GET", "/api/v1/media/:id/download", 41},
		{"GET", "/api/v1/feeds", 42},
		{"GET", "/api/v1/feeds/:id", 43},
		{"GET", "/api/v1/teams", 44},
		{"GET", "/api/v1/teams/:id/members", 45},
		{"GET", "/api/v1/orgs/:org/repos/:repo", 46},
		{"GET", "/api/v1/orgs/:org/repos/:repo/issues", 47},
		{"GET", "/assets/*path", 48},
	}
}

var paths = []string{
	"/api/v1/users/42",
	"/api/v1/users/42/posts",
	"/api/v1/users/42/posts/7",
	"/api/v1/posts/99",
	"/api/v1/static/css/app.css",
	"/api/v1/categories/books/items",
	"/api/v1/users/me",
	"/api/v1/orgs/acme/repos/site/issues",
}

var cycle = [16]int{0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7}

func chiPattern(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		if strings.HasPrefix(s, ":") {
			parts[i] = "{" + s[1:] + "}"
		} else if strings.HasPrefix(s, "*") {
			parts[i] = "*"
		}
	}
	return strings.Join(parts, "/")
}

func stdPattern(method, p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		if strings.HasPrefix(s, ":") {
			parts[i] = "{" + s[1:] + "}"
		} else if strings.HasPrefix(s, "*") {
			parts[i] = "{" + s[1:] + "...}"
		}
	}
	return method + " " + strings.Join(parts, "/")
}

type matcher func(idx int) (bool, int)

func newHTTPRouter() matcher {
	r := httprouter.New()
	noop := func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {}
	for _, rt := range routesFn() {
		if rt.method == "GET" && rt.path == "/api/v1/users/me" {
			continue
		}
		r.Handle(rt.method, rt.path, noop)
	}
	return func(idx int) (bool, int) {
		h, ps, _ := r.Lookup("GET", paths[idx])
		if h == nil {
			return false, 0
		}
		return true, len(ps)
	}
}

func newChi() matcher {
	r := chi.NewRouter()
	noop := func(w http.ResponseWriter, req *http.Request) {}
	for _, rt := range routesFn() {
		r.Method(rt.method, chiPattern(rt.path), http.HandlerFunc(noop))
	}
	rctx := chi.NewRouteContext()
	return func(idx int) (bool, int) {
		rctx.Reset()
		ok := r.Match(rctx, "GET", paths[idx])
		if !ok {
			return false, 0
		}
		return true, len(rctx.URLParams.Keys)
	}
}

func newStdlib() matcher {
	mux := http.NewServeMux()
	noop := func(w http.ResponseWriter, req *http.Request) {}
	for _, rt := range routesFn() {
		mux.HandleFunc(stdPattern(rt.method, rt.path), noop)
	}
	reqs := make([]*http.Request, len(paths))
	for i, p := range paths {
		reqs[i] = &http.Request{Method: "GET", URL: &url.URL{Path: p}}
	}
	return func(idx int) (bool, int) {
		h, pat := mux.Handler(reqs[idx])
		if h == nil || pat == "" {
			return false, 0
		}
		return true, 0
	}
}

func main() {
	routerName := flag.String("router", "httprouter", "httprouter|chi|stdlib")
	iterations := flag.Int("iterations", 1000000, "number of matches")
	flag.Parse()

	var m matcher
	switch *routerName {
	case "httprouter":
		m = newHTTPRouter()
	case "chi":
		m = newChi()
	case "stdlib":
		m = newStdlib()
	default:
		fmt.Printf("unknown router: %s\n", *routerName)
		return
	}

	iters := *iterations
	start := time.Now()
	checksum := 0
	for i := 0; i < iters; i++ {
		idx := cycle[i&15]
		ok, count := m(idx)
		if ok {
			checksum += 1
		} else {
			checksum += 1000
		}
		checksum += count
	}
	elapsed := time.Since(start).Nanoseconds()
	ns := float64(elapsed) / float64(iters)
	fmt.Printf("ns_per_match=%.2f matches=%d checksum=%d\n", ns, iters, checksum)
}
