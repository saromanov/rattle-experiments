package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/go-chi/chi/v5"
	"github.com/gofiber/fiber/v3"
	"github.com/julienschmidt/httprouter"
)

const (
	ctJSON = "application/json"
	ctText = "text/plain"
)

var (
	bodyOK               = []byte("ok")
	bodyMetrics          = []byte("metrics")
	bodyUsers            = []byte(`{"users":[]}`)
	bodyUserCreated      = []byte(`{"id":"1","name":"alice"}`)
	bodyPosts            = []byte(`{"posts":[]}`)
	bodyPostCreated      = []byte(`{"id":"1"}`)
	bodyCategories       = []byte(`{"categories":[]}`)
	bodySearch           = []byte(`{"results":[]}`)
	bodyAdmin            = []byte(`{"admin":true}`)
	bodyStats            = []byte(`{"stats":{}}`)
	bodyLogs             = []byte(`{"logs":[]}`)
	bodyVersion          = []byte(`{"version":"1.0"}`)
	bodyTags             = []byte(`{"tags":[]}`)
	bodyNotifications    = []byte(`{"notifications":[]}`)
	bodyFeeds            = []byte(`{"feeds":[]}`)
	bodyTeams            = []byte(`{"teams":[]}`)
	bodyNotFound         = []byte(`{"error":"not found"}`)
	bodyMethodNotAllowed = []byte(`{"error":"method not allowed"}`)
	bodyUserMe           = []byte(`{"id":"me"}`)
)

func jID(id string) []byte {
	return []byte(`{"id":"` + id + `"}`)
}

func jUpdated(id string) []byte {
	return []byte(`{"updated":"` + id + `"}`)
}

func jPatched(id string) []byte {
	return []byte(`{"patched":"` + id + `"}`)
}

func jUserPosts(id string) []byte {
	return []byte(`{"user":"` + id + `","posts":[]}`)
}

func jUserPost(id, postID string) []byte {
	return []byte(`{"user":"` + id + `","post":"` + postID + `"}`)
}

func jUser(id string) []byte {
	return []byte(`{"user":"` + id + `"}`)
}

func jPostComments(id string) []byte {
	return []byte(`{"post":"` + id + `","comments":[]}`)
}

func jPostCommentCreated(id string) []byte {
	return []byte(`{"post":"` + id + `","id":"1"}`)
}

func jCategory(slug string) []byte {
	return []byte(`{"category":"` + slug + `"}`)
}

func jCategoryItems(slug string) []byte {
	return []byte(`{"category":"` + slug + `","items":[]}`)
}

func jUserV2(id string) []byte {
	return []byte(`{"id":"` + id + `","v":2}`)
}

func jOrderItem(orderID, itemID string) []byte {
	return []byte(`{"order":"` + orderID + `","item":"` + itemID + `"}`)
}

func jDownload(id string) []byte {
	return []byte(`{"download":"` + id + `"}`)
}

func jTeamMembers(id string) []byte {
	return []byte(`{"team":"` + id + `","members":[]}`)
}

func jOrgRepo(org, repo string) []byte {
	return []byte(`{"org":"` + org + `","repo":"` + repo + `"}`)
}

func jOrgRepoIssues(org, repo string) []byte {
	return []byte(`{"org":"` + org + `","repo":"` + repo + `","issues":[]}`)
}

func jStatic(path string) []byte {
	return []byte("static:" + path)
}

func jAsset(path string) []byte {
	return []byte("asset:" + path)
}

func writeJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", ctJSON)
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func writeText(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", ctText)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func writeNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func runGin(addr string) error {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) {
		c.Data(http.StatusNotFound, ctJSON, bodyNotFound)
	})
	r.NoMethod(func(c *gin.Context) {
		c.Data(http.StatusMethodNotAllowed, ctJSON, bodyMethodNotAllowed)
	})
	ok := func(c *gin.Context, status int, body []byte) {
		c.Data(status, ctJSON, body)
	}
	txt := func(c *gin.Context, body []byte) {
		c.Data(http.StatusOK, ctText, body)
	}
	empty := func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}

	r.GET("/health", func(c *gin.Context) { txt(c, bodyOK) })
	r.GET("/api/v1/users", func(c *gin.Context) { ok(c, 200, bodyUsers) })
	r.POST("/api/v1/users", func(c *gin.Context) {
		_, _ = io.Copy(io.Discard, c.Request.Body)
		ok(c, 201, bodyUserCreated)
	})
	r.GET("/api/v1/users/me", func(c *gin.Context) { ok(c, 200, bodyUserMe) })
	r.GET("/api/v1/users/:id", func(c *gin.Context) { ok(c, 200, jID(c.Param("id"))) })
	r.PUT("/api/v1/users/:id", func(c *gin.Context) { ok(c, 200, jUpdated(c.Param("id"))) })
	r.PATCH("/api/v1/users/:id", func(c *gin.Context) { ok(c, 200, jPatched(c.Param("id"))) })
	r.DELETE("/api/v1/users/:id", func(c *gin.Context) { empty(c) })
	r.GET("/api/v1/users/:id/posts", func(c *gin.Context) { ok(c, 200, jUserPosts(c.Param("id"))) })
	r.GET("/api/v1/users/:id/posts/:post_id", func(c *gin.Context) {
		ok(c, 200, jUserPost(c.Param("id"), c.Param("post_id")))
	})
	r.GET("/api/v1/users/:id/settings", func(c *gin.Context) { ok(c, 200, jUser(c.Param("id"))) })
	r.GET("/api/v1/posts", func(c *gin.Context) { ok(c, 200, bodyPosts) })
	r.POST("/api/v1/posts", func(c *gin.Context) {
		_, _ = io.Copy(io.Discard, c.Request.Body)
		ok(c, 201, bodyPostCreated)
	})
	r.GET("/api/v1/posts/:id", func(c *gin.Context) { ok(c, 200, jID(c.Param("id"))) })
	r.PUT("/api/v1/posts/:id", func(c *gin.Context) { ok(c, 200, jUpdated(c.Param("id"))) })
	r.DELETE("/api/v1/posts/:id", func(c *gin.Context) { empty(c) })
	r.GET("/api/v1/posts/:id/comments", func(c *gin.Context) { ok(c, 200, jPostComments(c.Param("id"))) })
	r.POST("/api/v1/posts/:id/comments", func(c *gin.Context) {
		_, _ = io.Copy(io.Discard, c.Request.Body)
		ok(c, 201, jPostCommentCreated(c.Param("id")))
	})
	r.GET("/api/v1/comments/:id", func(c *gin.Context) { ok(c, 200, jID(c.Param("id"))) })
	r.GET("/api/v1/categories", func(c *gin.Context) { ok(c, 200, bodyCategories) })
	r.GET("/api/v1/categories/:slug", func(c *gin.Context) { ok(c, 200, jCategory(c.Param("slug"))) })
	r.GET("/api/v1/categories/:slug/items", func(c *gin.Context) {
		ok(c, 200, jCategoryItems(c.Param("slug")))
	})
	r.GET("/api/v1/search", func(c *gin.Context) { ok(c, 200, bodySearch) })
	r.GET("/api/v1/static/*filepath", func(c *gin.Context) {
		txt(c, jStatic(strings.TrimPrefix(c.Param("filepath"), "/")))
	})
	r.GET("/api/v2/users/:id", func(c *gin.Context) { ok(c, 200, jUserV2(c.Param("id"))) })
	r.GET("/api/v2/orders/:order_id/items/:item_id", func(c *gin.Context) {
		ok(c, 200, jOrderItem(c.Param("order_id"), c.Param("item_id")))
	})
	r.GET("/admin", func(c *gin.Context) { ok(c, 200, bodyAdmin) })
	r.GET("/admin/users", func(c *gin.Context) { ok(c, 200, bodyUsers) })
	r.POST("/admin/users", func(c *gin.Context) {
		_, _ = io.Copy(io.Discard, c.Request.Body)
		ok(c, 201, bodyPostCreated)
	})
	r.GET("/admin/users/:id", func(c *gin.Context) { ok(c, 200, jID(c.Param("id"))) })
	r.DELETE("/admin/users/:id", func(c *gin.Context) { empty(c) })
	r.GET("/admin/stats", func(c *gin.Context) { ok(c, 200, bodyStats) })
	r.GET("/admin/logs", func(c *gin.Context) { ok(c, 200, bodyLogs) })
	r.GET("/metrics", func(c *gin.Context) { txt(c, bodyMetrics) })
	r.GET("/version", func(c *gin.Context) { ok(c, 200, bodyVersion) })
	r.GET("/api/v1/tags", func(c *gin.Context) { ok(c, 200, bodyTags) })
	r.GET("/api/v1/tags/:id", func(c *gin.Context) { ok(c, 200, jID(c.Param("id"))) })
	r.GET("/api/v1/notifications", func(c *gin.Context) { ok(c, 200, bodyNotifications) })
	r.GET("/api/v1/notifications/:id", func(c *gin.Context) { ok(c, 200, jID(c.Param("id"))) })
	r.GET("/api/v1/media/:id", func(c *gin.Context) { ok(c, 200, jID(c.Param("id"))) })
	r.GET("/api/v1/media/:id/download", func(c *gin.Context) { ok(c, 200, jDownload(c.Param("id"))) })
	r.GET("/api/v1/feeds", func(c *gin.Context) { ok(c, 200, bodyFeeds) })
	r.GET("/api/v1/feeds/:id", func(c *gin.Context) { ok(c, 200, jID(c.Param("id"))) })
	r.GET("/api/v1/teams", func(c *gin.Context) { ok(c, 200, bodyTeams) })
	r.GET("/api/v1/teams/:id/members", func(c *gin.Context) { ok(c, 200, jTeamMembers(c.Param("id"))) })
	r.GET("/api/v1/orgs/:org/repos/:repo", func(c *gin.Context) {
		ok(c, 200, jOrgRepo(c.Param("org"), c.Param("repo")))
	})
	r.GET("/api/v1/orgs/:org/repos/:repo/issues", func(c *gin.Context) {
		ok(c, 200, jOrgRepoIssues(c.Param("org"), c.Param("repo")))
	})
	r.GET("/assets/*path", func(c *gin.Context) {
		txt(c, jAsset(strings.TrimPrefix(c.Param("path"), "/")))
	})

	return r.Run(addr)
}

func runChi(addr string) error {
	r := chi.NewRouter()
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusNotFound, bodyNotFound)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusMethodNotAllowed, bodyMethodNotAllowed)
	})

	r.Get("/health", func(w http.ResponseWriter, req *http.Request) { writeText(w, bodyOK) })
	r.Get("/api/v1/users", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyUsers) })
	r.Post("/api/v1/users", func(w http.ResponseWriter, req *http.Request) {
		_, _ = io.Copy(io.Discard, req.Body)
		writeJSON(w, 201, bodyUserCreated)
	})
	r.Get("/api/v1/users/me", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyUserMe) })
	r.Get("/api/v1/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jID(chi.URLParam(req, "id")))
	})
	r.Put("/api/v1/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jUpdated(chi.URLParam(req, "id")))
	})
	r.Patch("/api/v1/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jPatched(chi.URLParam(req, "id")))
	})
	r.Delete("/api/v1/users/{id}", func(w http.ResponseWriter, req *http.Request) { writeNoContent(w) })
	r.Get("/api/v1/users/{id}/posts", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jUserPosts(chi.URLParam(req, "id")))
	})
	r.Get("/api/v1/users/{id}/posts/{post_id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jUserPost(chi.URLParam(req, "id"), chi.URLParam(req, "post_id")))
	})
	r.Get("/api/v1/users/{id}/settings", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jUser(chi.URLParam(req, "id")))
	})
	r.Get("/api/v1/posts", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyPosts) })
	r.Post("/api/v1/posts", func(w http.ResponseWriter, req *http.Request) {
		_, _ = io.Copy(io.Discard, req.Body)
		writeJSON(w, 201, bodyPostCreated)
	})
	r.Get("/api/v1/posts/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jID(chi.URLParam(req, "id")))
	})
	r.Put("/api/v1/posts/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jUpdated(chi.URLParam(req, "id")))
	})
	r.Delete("/api/v1/posts/{id}", func(w http.ResponseWriter, req *http.Request) { writeNoContent(w) })
	r.Get("/api/v1/posts/{id}/comments", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jPostComments(chi.URLParam(req, "id")))
	})
	r.Post("/api/v1/posts/{id}/comments", func(w http.ResponseWriter, req *http.Request) {
		_, _ = io.Copy(io.Discard, req.Body)
		writeJSON(w, 201, jPostCommentCreated(chi.URLParam(req, "id")))
	})
	r.Get("/api/v1/comments/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jID(chi.URLParam(req, "id")))
	})
	r.Get("/api/v1/categories", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyCategories) })
	r.Get("/api/v1/categories/{slug}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jCategory(chi.URLParam(req, "slug")))
	})
	r.Get("/api/v1/categories/{slug}/items", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jCategoryItems(chi.URLParam(req, "slug")))
	})
	r.Get("/api/v1/search", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodySearch) })
	r.Get("/api/v1/static/*", func(w http.ResponseWriter, req *http.Request) {
		writeText(w, jStatic(chi.URLParam(req, "*")))
	})
	r.Get("/api/v2/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jUserV2(chi.URLParam(req, "id")))
	})
	r.Get("/api/v2/orders/{order_id}/items/{item_id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jOrderItem(chi.URLParam(req, "order_id"), chi.URLParam(req, "item_id")))
	})
	r.Get("/admin", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyAdmin) })
	r.Get("/admin/users", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyUsers) })
	r.Post("/admin/users", func(w http.ResponseWriter, req *http.Request) {
		_, _ = io.Copy(io.Discard, req.Body)
		writeJSON(w, 201, bodyPostCreated)
	})
	r.Get("/admin/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jID(chi.URLParam(req, "id")))
	})
	r.Delete("/admin/users/{id}", func(w http.ResponseWriter, req *http.Request) { writeNoContent(w) })
	r.Get("/admin/stats", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyStats) })
	r.Get("/admin/logs", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyLogs) })
	r.Get("/metrics", func(w http.ResponseWriter, req *http.Request) { writeText(w, bodyMetrics) })
	r.Get("/version", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyVersion) })
	r.Get("/api/v1/tags", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyTags) })
	r.Get("/api/v1/tags/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jID(chi.URLParam(req, "id")))
	})
	r.Get("/api/v1/notifications", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, bodyNotifications)
	})
	r.Get("/api/v1/notifications/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jID(chi.URLParam(req, "id")))
	})
	r.Get("/api/v1/media/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jID(chi.URLParam(req, "id")))
	})
	r.Get("/api/v1/media/{id}/download", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jDownload(chi.URLParam(req, "id")))
	})
	r.Get("/api/v1/feeds", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyFeeds) })
	r.Get("/api/v1/feeds/{id}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jID(chi.URLParam(req, "id")))
	})
	r.Get("/api/v1/teams", func(w http.ResponseWriter, req *http.Request) { writeJSON(w, 200, bodyTeams) })
	r.Get("/api/v1/teams/{id}/members", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jTeamMembers(chi.URLParam(req, "id")))
	})
	r.Get("/api/v1/orgs/{org}/repos/{repo}", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jOrgRepo(chi.URLParam(req, "org"), chi.URLParam(req, "repo")))
	})
	r.Get("/api/v1/orgs/{org}/repos/{repo}/issues", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, jOrgRepoIssues(chi.URLParam(req, "org"), chi.URLParam(req, "repo")))
	})
	r.Get("/assets/*", func(w http.ResponseWriter, req *http.Request) {
		writeText(w, jAsset(chi.URLParam(req, "*")))
	})

	return http.ListenAndServe(addr, r)
}

func runHttprouter(addr string) error {
	r := httprouter.New()
	r.NotFound = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusNotFound, bodyNotFound)
	})
	r.MethodNotAllowed = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusMethodNotAllowed, bodyMethodNotAllowed)
	})

	r.GET("/health", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) { writeText(w, bodyOK) })

	r.GET("/api/v1/users", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyUsers)
	})
	r.POST("/api/v1/users", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		_, _ = io.Copy(io.Discard, req.Body)
		writeJSON(w, 201, bodyUserCreated)
	})
	r.GET("/api/v1/users/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		id := ps.ByName("id")
		if id == "me" {
			writeJSON(w, 200, bodyUserMe)
			return
		}
		writeJSON(w, 200, jID(id))
	})
	r.PUT("/api/v1/users/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jUpdated(ps.ByName("id")))
	})
	r.PATCH("/api/v1/users/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jPatched(ps.ByName("id")))
	})
	r.DELETE("/api/v1/users/:id", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeNoContent(w)
	})
	r.GET("/api/v1/users/:id/posts", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jUserPosts(ps.ByName("id")))
	})
	r.GET("/api/v1/users/:id/posts/:post_id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jUserPost(ps.ByName("id"), ps.ByName("post_id")))
	})
	r.GET("/api/v1/users/:id/settings", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jUser(ps.ByName("id")))
	})
	r.GET("/api/v1/posts", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyPosts)
	})
	r.POST("/api/v1/posts", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		_, _ = io.Copy(io.Discard, req.Body)
		writeJSON(w, 201, bodyPostCreated)
	})
	r.GET("/api/v1/posts/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jID(ps.ByName("id")))
	})
	r.PUT("/api/v1/posts/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jUpdated(ps.ByName("id")))
	})
	r.DELETE("/api/v1/posts/:id", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeNoContent(w)
	})
	r.GET("/api/v1/posts/:id/comments", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jPostComments(ps.ByName("id")))
	})
	r.POST("/api/v1/posts/:id/comments", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		_, _ = io.Copy(io.Discard, req.Body)
		writeJSON(w, 201, jPostCommentCreated(ps.ByName("id")))
	})
	r.GET("/api/v1/comments/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jID(ps.ByName("id")))
	})
	r.GET("/api/v1/categories", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyCategories)
	})
	r.GET("/api/v1/categories/:slug", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jCategory(ps.ByName("slug")))
	})
	r.GET("/api/v1/categories/:slug/items", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jCategoryItems(ps.ByName("slug")))
	})
	r.GET("/api/v1/search", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodySearch)
	})
	r.GET("/api/v1/static/*filepath", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeText(w, jStatic(strings.TrimPrefix(ps.ByName("filepath"), "/")))
	})
	r.GET("/api/v2/users/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jUserV2(ps.ByName("id")))
	})
	r.GET("/api/v2/orders/:order_id/items/:item_id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jOrderItem(ps.ByName("order_id"), ps.ByName("item_id")))
	})
	r.GET("/admin", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyAdmin)
	})
	r.GET("/admin/users", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyUsers)
	})
	r.POST("/admin/users", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		_, _ = io.Copy(io.Discard, req.Body)
		writeJSON(w, 201, bodyPostCreated)
	})
	r.GET("/admin/users/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jID(ps.ByName("id")))
	})
	r.DELETE("/admin/users/:id", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeNoContent(w)
	})
	r.GET("/admin/stats", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyStats)
	})
	r.GET("/admin/logs", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyLogs)
	})
	r.GET("/metrics", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeText(w, bodyMetrics)
	})
	r.GET("/version", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyVersion)
	})
	r.GET("/api/v1/tags", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyTags)
	})
	r.GET("/api/v1/tags/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jID(ps.ByName("id")))
	})
	r.GET("/api/v1/notifications", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyNotifications)
	})
	r.GET("/api/v1/notifications/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jID(ps.ByName("id")))
	})
	r.GET("/api/v1/media/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jID(ps.ByName("id")))
	})
	r.GET("/api/v1/media/:id/download", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jDownload(ps.ByName("id")))
	})
	r.GET("/api/v1/feeds", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyFeeds)
	})
	r.GET("/api/v1/feeds/:id", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jID(ps.ByName("id")))
	})
	r.GET("/api/v1/teams", func(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
		writeJSON(w, 200, bodyTeams)
	})
	r.GET("/api/v1/teams/:id/members", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jTeamMembers(ps.ByName("id")))
	})
	r.GET("/api/v1/orgs/:org/repos/:repo", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jOrgRepo(ps.ByName("org"), ps.ByName("repo")))
	})
	r.GET("/api/v1/orgs/:org/repos/:repo/issues", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeJSON(w, 200, jOrgRepoIssues(ps.ByName("org"), ps.ByName("repo")))
	})
	r.GET("/assets/*path", func(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
		writeText(w, jAsset(strings.TrimPrefix(ps.ByName("path"), "/")))
	})

	return http.ListenAndServe(addr, r)
}

type statusWriter struct {
	http.ResponseWriter

	rewrite bool
	wrote   bool
}

func (s *statusWriter) reset(w http.ResponseWriter) {
	s.ResponseWriter = w
	s.rewrite = false
	s.wrote = false
}

func (s *statusWriter) WriteHeader(code int) {
	if s.wrote {
		return
	}
	s.wrote = true
	if code == http.StatusNotFound || code == http.StatusMethodNotAllowed {
		s.rewrite = true
		h := s.ResponseWriter.Header()
		h.Set("Content-Type", ctJSON)
		h.Del("X-Content-Type-Options")
		s.ResponseWriter.WriteHeader(code)
		body := bodyNotFound
		if code == http.StatusMethodNotAllowed {
			body = bodyMethodNotAllowed
		}
		_, _ = s.ResponseWriter.Write(body)
		return
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(p []byte) (int, error) {
	if s.rewrite {
		return len(p), nil
	}
	s.wrote = true
	return s.ResponseWriter.Write(p)
}

var statusWriterPool = sync.Pool{
	New: func() any {
		return new(statusWriter)
	},
}

type stdlibMux struct {
	mux *http.ServeMux
}

func (s *stdlibMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	sw, ok := statusWriterPool.Get().(*statusWriter)
	if !ok {
		sw = new(statusWriter)
	}
	sw.reset(w)
	s.mux.ServeHTTP(sw, r)
	sw.reset(nil)
	statusWriterPool.Put(sw)
}

func runStdlib(addr string) error {
	mux := http.NewServeMux()
	jsonH := func(status int, body []byte) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, status, body)
		}
	}
	jsonParam := func(fn func(r *http.Request) []byte) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, fn(r))
		}
	}
	textParam := func(fn func(r *http.Request) []byte) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			writeText(w, fn(r))
		}
	}
	readBody := func(status int, body []byte) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			writeJSON(w, status, body)
		}
	}
	noContent := func(w http.ResponseWriter, r *http.Request) {
		writeNoContent(w)
	}

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { writeText(w, bodyOK) })
	mux.HandleFunc("GET /api/v1/users", jsonH(200, bodyUsers))
	mux.HandleFunc("POST /api/v1/users", readBody(201, bodyUserCreated))
	mux.HandleFunc("GET /api/v1/users/me", jsonH(200, bodyUserMe))
	mux.HandleFunc("GET /api/v1/users/{id}", jsonParam(func(r *http.Request) []byte {
		return jID(r.PathValue("id"))
	}))
	mux.HandleFunc("PUT /api/v1/users/{id}", jsonParam(func(r *http.Request) []byte {
		return jUpdated(r.PathValue("id"))
	}))
	mux.HandleFunc("PATCH /api/v1/users/{id}", jsonParam(func(r *http.Request) []byte {
		return jPatched(r.PathValue("id"))
	}))
	mux.HandleFunc("DELETE /api/v1/users/{id}", noContent)
	mux.HandleFunc("GET /api/v1/users/{id}/posts", jsonParam(func(r *http.Request) []byte {
		return jUserPosts(r.PathValue("id"))
	}))
	mux.HandleFunc("GET /api/v1/users/{id}/posts/{post_id}", jsonParam(func(r *http.Request) []byte {
		return jUserPost(r.PathValue("id"), r.PathValue("post_id"))
	}))
	mux.HandleFunc("GET /api/v1/users/{id}/settings", jsonParam(func(r *http.Request) []byte {
		return jUser(r.PathValue("id"))
	}))
	mux.HandleFunc("GET /api/v1/posts", jsonH(200, bodyPosts))
	mux.HandleFunc("POST /api/v1/posts", readBody(201, bodyPostCreated))
	mux.HandleFunc("GET /api/v1/posts/{id}", jsonParam(func(r *http.Request) []byte {
		return jID(r.PathValue("id"))
	}))
	mux.HandleFunc("PUT /api/v1/posts/{id}", jsonParam(func(r *http.Request) []byte {
		return jUpdated(r.PathValue("id"))
	}))
	mux.HandleFunc("DELETE /api/v1/posts/{id}", noContent)
	mux.HandleFunc("GET /api/v1/posts/{id}/comments", jsonParam(func(r *http.Request) []byte {
		return jPostComments(r.PathValue("id"))
	}))
	mux.HandleFunc("POST /api/v1/posts/{id}/comments", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		writeJSON(w, 201, jPostCommentCreated(r.PathValue("id")))
	})
	mux.HandleFunc("GET /api/v1/comments/{id}", jsonParam(func(r *http.Request) []byte {
		return jID(r.PathValue("id"))
	}))
	mux.HandleFunc("GET /api/v1/categories", jsonH(200, bodyCategories))
	mux.HandleFunc("GET /api/v1/categories/{slug}", jsonParam(func(r *http.Request) []byte {
		return jCategory(r.PathValue("slug"))
	}))
	mux.HandleFunc("GET /api/v1/categories/{slug}/items", jsonParam(func(r *http.Request) []byte {
		return jCategoryItems(r.PathValue("slug"))
	}))
	mux.HandleFunc("GET /api/v1/search", jsonH(200, bodySearch))
	mux.HandleFunc("GET /api/v1/static/{filepath...}", textParam(func(r *http.Request) []byte {
		return jStatic(r.PathValue("filepath"))
	}))
	mux.HandleFunc("GET /api/v2/users/{id}", jsonParam(func(r *http.Request) []byte {
		return jUserV2(r.PathValue("id"))
	}))
	mux.HandleFunc("GET /api/v2/orders/{order_id}/items/{item_id}", jsonParam(func(r *http.Request) []byte {
		return jOrderItem(r.PathValue("order_id"), r.PathValue("item_id"))
	}))
	mux.HandleFunc("GET /admin", jsonH(200, bodyAdmin))
	mux.HandleFunc("GET /admin/users", jsonH(200, bodyUsers))
	mux.HandleFunc("POST /admin/users", readBody(201, bodyPostCreated))
	mux.HandleFunc("GET /admin/users/{id}", jsonParam(func(r *http.Request) []byte {
		return jID(r.PathValue("id"))
	}))
	mux.HandleFunc("DELETE /admin/users/{id}", noContent)
	mux.HandleFunc("GET /admin/stats", jsonH(200, bodyStats))
	mux.HandleFunc("GET /admin/logs", jsonH(200, bodyLogs))
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) { writeText(w, bodyMetrics) })
	mux.HandleFunc("GET /version", jsonH(200, bodyVersion))
	mux.HandleFunc("GET /api/v1/tags", jsonH(200, bodyTags))
	mux.HandleFunc("GET /api/v1/tags/{id}", jsonParam(func(r *http.Request) []byte {
		return jID(r.PathValue("id"))
	}))
	mux.HandleFunc("GET /api/v1/notifications", jsonH(200, bodyNotifications))
	mux.HandleFunc("GET /api/v1/notifications/{id}", jsonParam(func(r *http.Request) []byte {
		return jID(r.PathValue("id"))
	}))
	mux.HandleFunc("GET /api/v1/media/{id}", jsonParam(func(r *http.Request) []byte {
		return jID(r.PathValue("id"))
	}))
	mux.HandleFunc("GET /api/v1/media/{id}/download", jsonParam(func(r *http.Request) []byte {
		return jDownload(r.PathValue("id"))
	}))
	mux.HandleFunc("GET /api/v1/feeds", jsonH(200, bodyFeeds))
	mux.HandleFunc("GET /api/v1/feeds/{id}", jsonParam(func(r *http.Request) []byte {
		return jID(r.PathValue("id"))
	}))
	mux.HandleFunc("GET /api/v1/teams", jsonH(200, bodyTeams))
	mux.HandleFunc("GET /api/v1/teams/{id}/members", jsonParam(func(r *http.Request) []byte {
		return jTeamMembers(r.PathValue("id"))
	}))
	mux.HandleFunc("GET /api/v1/orgs/{org}/repos/{repo}", jsonParam(func(r *http.Request) []byte {
		return jOrgRepo(r.PathValue("org"), r.PathValue("repo"))
	}))
	mux.HandleFunc("GET /api/v1/orgs/{org}/repos/{repo}/issues", jsonParam(func(r *http.Request) []byte {
		return jOrgRepoIssues(r.PathValue("org"), r.PathValue("repo"))
	}))
	mux.HandleFunc("GET /assets/{path...}", textParam(func(r *http.Request) []byte {
		return jAsset(r.PathValue("path"))
	}))

	return http.ListenAndServe(addr, &stdlibMux{mux: mux})
}

func runFiber(addr string) error {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			if errors.Is(err, fiber.ErrNotFound) {
				c.Set("Content-Type", ctJSON)
				return c.Status(fiber.StatusNotFound).Send(bodyNotFound)
			}
			if errors.Is(err, fiber.ErrMethodNotAllowed) {
				c.Set("Content-Type", ctJSON)
				return c.Status(fiber.StatusMethodNotAllowed).Send(bodyMethodNotAllowed)
			}
			code := fiber.StatusInternalServerError
			var fe *fiber.Error
			if errors.As(err, &fe) && fe != nil {
				code = fe.Code
			}
			c.Set("Content-Type", ctJSON)
			return c.Status(code).SendString(err.Error())
		},
	})
	ok := func(c fiber.Ctx, status int, body []byte) error {
		c.Set("Content-Type", ctJSON)
		return c.Status(status).Send(body)
	}
	txt := func(c fiber.Ctx, body []byte) error {
		c.Set("Content-Type", ctText)
		return c.Status(fiber.StatusOK).Send(body)
	}
	empty := func(c fiber.Ctx) error {
		c.Status(fiber.StatusNoContent)
		return nil
	}

	app.Get("/health", func(c fiber.Ctx) error { return txt(c, bodyOK) })
	app.Get("/api/v1/users", func(c fiber.Ctx) error { return ok(c, 200, bodyUsers) })
	app.Post("/api/v1/users", func(c fiber.Ctx) error {
		_ = c.Body()
		return ok(c, 201, bodyUserCreated)
	})
	app.Get("/api/v1/users/me", func(c fiber.Ctx) error { return ok(c, 200, bodyUserMe) })
	app.Get("/api/v1/users/:id", func(c fiber.Ctx) error { return ok(c, 200, jID(c.Params("id"))) })
	app.Put("/api/v1/users/:id", func(c fiber.Ctx) error { return ok(c, 200, jUpdated(c.Params("id"))) })
	app.Patch("/api/v1/users/:id", func(c fiber.Ctx) error { return ok(c, 200, jPatched(c.Params("id"))) })
	app.Delete("/api/v1/users/:id", func(c fiber.Ctx) error { return empty(c) })
	app.Get("/api/v1/users/:id/posts", func(c fiber.Ctx) error {
		return ok(c, 200, jUserPosts(c.Params("id")))
	})
	app.Get("/api/v1/users/:id/posts/:post_id", func(c fiber.Ctx) error {
		return ok(c, 200, jUserPost(c.Params("id"), c.Params("post_id")))
	})
	app.Get("/api/v1/users/:id/settings", func(c fiber.Ctx) error {
		return ok(c, 200, jUser(c.Params("id")))
	})
	app.Get("/api/v1/posts", func(c fiber.Ctx) error { return ok(c, 200, bodyPosts) })
	app.Post("/api/v1/posts", func(c fiber.Ctx) error {
		_ = c.Body()
		return ok(c, 201, bodyPostCreated)
	})
	app.Get("/api/v1/posts/:id", func(c fiber.Ctx) error { return ok(c, 200, jID(c.Params("id"))) })
	app.Put("/api/v1/posts/:id", func(c fiber.Ctx) error { return ok(c, 200, jUpdated(c.Params("id"))) })
	app.Delete("/api/v1/posts/:id", func(c fiber.Ctx) error { return empty(c) })
	app.Get("/api/v1/posts/:id/comments", func(c fiber.Ctx) error {
		return ok(c, 200, jPostComments(c.Params("id")))
	})
	app.Post("/api/v1/posts/:id/comments", func(c fiber.Ctx) error {
		_ = c.Body()
		return ok(c, 201, jPostCommentCreated(c.Params("id")))
	})
	app.Get("/api/v1/comments/:id", func(c fiber.Ctx) error { return ok(c, 200, jID(c.Params("id"))) })
	app.Get("/api/v1/categories", func(c fiber.Ctx) error { return ok(c, 200, bodyCategories) })
	app.Get("/api/v1/categories/:slug", func(c fiber.Ctx) error {
		return ok(c, 200, jCategory(c.Params("slug")))
	})
	app.Get("/api/v1/categories/:slug/items", func(c fiber.Ctx) error {
		return ok(c, 200, jCategoryItems(c.Params("slug")))
	})
	app.Get("/api/v1/search", func(c fiber.Ctx) error { return ok(c, 200, bodySearch) })
	app.Get("/api/v1/static/*", func(c fiber.Ctx) error {
		return txt(c, jStatic(strings.TrimPrefix(c.Params("*"), "/")))
	})
	app.Get("/api/v2/users/:id", func(c fiber.Ctx) error { return ok(c, 200, jUserV2(c.Params("id"))) })
	app.Get("/api/v2/orders/:order_id/items/:item_id", func(c fiber.Ctx) error {
		return ok(c, 200, jOrderItem(c.Params("order_id"), c.Params("item_id")))
	})
	app.Get("/admin", func(c fiber.Ctx) error { return ok(c, 200, bodyAdmin) })
	app.Get("/admin/users", func(c fiber.Ctx) error { return ok(c, 200, bodyUsers) })
	app.Post("/admin/users", func(c fiber.Ctx) error {
		_ = c.Body()
		return ok(c, 201, bodyPostCreated)
	})
	app.Get("/admin/users/:id", func(c fiber.Ctx) error { return ok(c, 200, jID(c.Params("id"))) })
	app.Delete("/admin/users/:id", func(c fiber.Ctx) error { return empty(c) })
	app.Get("/admin/stats", func(c fiber.Ctx) error { return ok(c, 200, bodyStats) })
	app.Get("/admin/logs", func(c fiber.Ctx) error { return ok(c, 200, bodyLogs) })
	app.Get("/metrics", func(c fiber.Ctx) error { return txt(c, bodyMetrics) })
	app.Get("/version", func(c fiber.Ctx) error { return ok(c, 200, bodyVersion) })
	app.Get("/api/v1/tags", func(c fiber.Ctx) error { return ok(c, 200, bodyTags) })
	app.Get("/api/v1/tags/:id", func(c fiber.Ctx) error { return ok(c, 200, jID(c.Params("id"))) })
	app.Get("/api/v1/notifications", func(c fiber.Ctx) error { return ok(c, 200, bodyNotifications) })
	app.Get("/api/v1/notifications/:id", func(c fiber.Ctx) error {
		return ok(c, 200, jID(c.Params("id")))
	})
	app.Get("/api/v1/media/:id", func(c fiber.Ctx) error { return ok(c, 200, jID(c.Params("id"))) })
	app.Get("/api/v1/media/:id/download", func(c fiber.Ctx) error {
		return ok(c, 200, jDownload(c.Params("id")))
	})
	app.Get("/api/v1/feeds", func(c fiber.Ctx) error { return ok(c, 200, bodyFeeds) })
	app.Get("/api/v1/feeds/:id", func(c fiber.Ctx) error { return ok(c, 200, jID(c.Params("id"))) })
	app.Get("/api/v1/teams", func(c fiber.Ctx) error { return ok(c, 200, bodyTeams) })
	app.Get("/api/v1/teams/:id/members", func(c fiber.Ctx) error {
		return ok(c, 200, jTeamMembers(c.Params("id")))
	})
	app.Get("/api/v1/orgs/:org/repos/:repo", func(c fiber.Ctx) error {
		return ok(c, 200, jOrgRepo(c.Params("org"), c.Params("repo")))
	})
	app.Get("/api/v1/orgs/:org/repos/:repo/issues", func(c fiber.Ctx) error {
		return ok(c, 200, jOrgRepoIssues(c.Params("org"), c.Params("repo")))
	})
	app.Get("/assets/*", func(c fiber.Ctx) error {
		return txt(c, jAsset(strings.TrimPrefix(c.Params("*"), "/")))
	})

	return app.Listen(addr, fiber.ListenConfig{DisableStartupMessage: true})
}

func main() {
	framework := flag.String("framework", "gin", "gin|chi|httprouter|stdlib|fiber")
	addr := flag.String("addr", "127.0.0.1:18080", "listen address")
	flag.Parse()

	var err error
	switch *framework {
	case "gin":
		err = runGin(*addr)
	case "chi":
		err = runChi(*addr)
	case "httprouter":
		err = runHttprouter(*addr)
	case "stdlib":
		err = runStdlib(*addr)
	case "fiber":
		err = runFiber(*addr)
	default:
		_, _ = fmt.Fprintf(flag.CommandLine.Output(), "unknown framework: %s\n", *framework)
		flag.Usage()
		return
	}
	if err != nil {
		_, _ = fmt.Fprintln(flag.CommandLine.Output(), err)
	}
}
