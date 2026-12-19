package main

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
	bodyBadRequest       = []byte(`{"error":"bad request"}`)
	bodyTooLarge         = []byte(`{"error":"payload too large"}`)
	bodyExpectFailed     = []byte(`{"error":"expectation failed"}`)
	bodyHeadersTooLarge  = []byte(`{"error":"headers too large"}`)
)

const (
	kindStatic = iota
	kindID
	kindUpdated
	kindPatched
	kindUserPosts
	kindUserPost
	kindUser
	kindPostComments
	kindPostCommentCreated
	kindCategory
	kindCategoryItems
	kindUserV2
	kindOrderItem
	kindDownload
	kindTeamMembers
	kindOrgRepo
	kindOrgRepoIssues
	kindStaticPath
	kindAssetPath
)

type routeDef struct {
	id     int
	method int
	path   string
	kind   int
	status string
	ctype  string
	body   []byte
	pre    respSet
}

var routes []routeDef

func initRoutes() {
	add := func(method int, path string, kind int, status, ctype string, body []byte) {
		routes = append(routes, routeDef{
			id:     len(routes) + 1,
			method: method,
			path:   path,
			kind:   kind,
			status: status,
			ctype:  ctype,
			body:   body,
		})
	}
	add(miGet, "/health", kindStatic, "200 OK", ctText, bodyOK)
	add(miGet, "/api/v1/users", kindStatic, "200 OK", ctJSON, bodyUsers)
	add(miPost, "/api/v1/users", kindStatic, "201 Created", ctJSON, bodyUserCreated)
	add(miGet, "/api/v1/users/me", kindStatic, "200 OK", ctJSON, bodyUserMe)
	add(miGet, "/api/v1/users/:id", kindID, "200 OK", ctJSON, nil)
	add(miPut, "/api/v1/users/:id", kindUpdated, "200 OK", ctJSON, nil)
	add(miPatch, "/api/v1/users/:id", kindPatched, "200 OK", ctJSON, nil)
	add(miDelete, "/api/v1/users/:id", kindStatic, "204 No Content", "", nil)
	add(miGet, "/api/v1/users/:id/posts", kindUserPosts, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/users/:id/posts/:post_id", kindUserPost, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/users/:id/settings", kindUser, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/posts", kindStatic, "200 OK", ctJSON, bodyPosts)
	add(miPost, "/api/v1/posts", kindStatic, "201 Created", ctJSON, bodyPostCreated)
	add(miGet, "/api/v1/posts/:id", kindID, "200 OK", ctJSON, nil)
	add(miPut, "/api/v1/posts/:id", kindUpdated, "200 OK", ctJSON, nil)
	add(miDelete, "/api/v1/posts/:id", kindStatic, "204 No Content", "", nil)
	add(miGet, "/api/v1/posts/:id/comments", kindPostComments, "200 OK", ctJSON, nil)
	add(miPost, "/api/v1/posts/:id/comments", kindPostCommentCreated, "201 Created", ctJSON, nil)
	add(miGet, "/api/v1/comments/:id", kindID, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/categories", kindStatic, "200 OK", ctJSON, bodyCategories)
	add(miGet, "/api/v1/categories/:slug", kindCategory, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/categories/:slug/items", kindCategoryItems, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/search", kindStatic, "200 OK", ctJSON, bodySearch)
	add(miGet, "/api/v1/static/*filepath", kindStaticPath, "200 OK", ctText, nil)
	add(miGet, "/api/v2/users/:id", kindUserV2, "200 OK", ctJSON, nil)
	add(miGet, "/api/v2/orders/:order_id/items/:item_id", kindOrderItem, "200 OK", ctJSON, nil)
	add(miGet, "/admin", kindStatic, "200 OK", ctJSON, bodyAdmin)
	add(miGet, "/admin/users", kindStatic, "200 OK", ctJSON, bodyUsers)
	add(miPost, "/admin/users", kindStatic, "201 Created", ctJSON, bodyPostCreated)
	add(miGet, "/admin/users/:id", kindID, "200 OK", ctJSON, nil)
	add(miDelete, "/admin/users/:id", kindStatic, "204 No Content", "", nil)
	add(miGet, "/admin/stats", kindStatic, "200 OK", ctJSON, bodyStats)
	add(miGet, "/admin/logs", kindStatic, "200 OK", ctJSON, bodyLogs)
	add(miGet, "/metrics", kindStatic, "200 OK", ctText, bodyMetrics)
	add(miGet, "/version", kindStatic, "200 OK", ctJSON, bodyVersion)
	add(miGet, "/api/v1/tags", kindStatic, "200 OK", ctJSON, bodyTags)
	add(miGet, "/api/v1/tags/:id", kindID, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/notifications", kindStatic, "200 OK", ctJSON, bodyNotifications)
	add(miGet, "/api/v1/notifications/:id", kindID, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/media/:id", kindID, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/media/:id/download", kindDownload, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/feeds", kindStatic, "200 OK", ctJSON, bodyFeeds)
	add(miGet, "/api/v1/feeds/:id", kindID, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/teams", kindStatic, "200 OK", ctJSON, bodyTeams)
	add(miGet, "/api/v1/teams/:id/members", kindTeamMembers, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/orgs/:org/repos/:repo", kindOrgRepo, "200 OK", ctJSON, nil)
	add(miGet, "/api/v1/orgs/:org/repos/:repo/issues", kindOrgRepoIssues, "200 OK", ctJSON, nil)
	add(miGet, "/assets/*path", kindAssetPath, "200 OK", ctText, nil)
}
