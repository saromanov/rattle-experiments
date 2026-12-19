const JSON_CT: &str = "application/json";
const TEXT_CT: &str = "text/plain";

mod ax {
    use super::*;
    use axum::body::{Body, Bytes};
    use axum::extract::Path;
    use axum::http::{header, HeaderValue, StatusCode};
    use axum::response::{IntoResponse, Response};
    use axum::routing::get;
    use axum::Router;

    fn resp(status: StatusCode, ct: &'static str, body: Body) -> Response {
        let mut r = Response::new(body);
        *r.status_mut() = status;
        r.headers_mut()
            .insert(header::CONTENT_TYPE, HeaderValue::from_static(ct));
        r
    }

    fn ar(status: StatusCode, ct: &'static str, body: &'static str) -> Response {
        resp(status, ct, Body::from(body))
    }

    fn ao(status: StatusCode, ct: &'static str, body: String) -> Response {
        resp(status, ct, Body::from(body))
    }

    fn json_static(body: &'static str) -> Response {
        ar(StatusCode::OK, JSON_CT, body)
    }

    fn json_owned(body: String) -> Response {
        ao(StatusCode::OK, JSON_CT, body)
    }

    async fn not_found() -> Response {
        ar(
            StatusCode::NOT_FOUND,
            JSON_CT,
            r#"{"error":"not found"}"#,
        )
    }

    async fn method_not_allowed() -> Response {
        ar(
            StatusCode::METHOD_NOT_ALLOWED,
            JSON_CT,
            r#"{"error":"method not allowed"}"#,
        )
    }

    async fn health() -> Response {
        ar(StatusCode::OK, TEXT_CT, "ok")
    }

    async fn users_list() -> Response {
        json_static(r#"{"users":[]}"#)
    }

    async fn create_user(_body: Bytes) -> Response {
        ar(
            StatusCode::CREATED,
            JSON_CT,
            r#"{"id":"1","name":"alice"}"#,
        )
    }

    async fn me_user() -> Response {
        json_static(r#"{"id":"me"}"#)
    }

    async fn get_user(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn put_user(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"updated":"{id}"}}"#))
    }

    async fn patch_user(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"patched":"{id}"}}"#))
    }

    async fn del_user(Path(_id): Path<String>) -> Response {
        StatusCode::NO_CONTENT.into_response()
    }

    async fn user_posts(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"user":"{id}","posts":[]}}"#))
    }

    async fn user_post(Path((id, post_id)): Path<(String, String)>) -> Response {
        json_owned(format!(
            r#"{{"user":"{id}","post":"{post_id}"}}"#
        ))
    }

    async fn user_settings(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"user":"{id}"}}"#))
    }

    async fn posts_list() -> Response {
        json_static(r#"{"posts":[]}"#)
    }

    async fn create_post(_body: Bytes) -> Response {
        ar(StatusCode::CREATED, JSON_CT, r#"{"id":"1"}"#)
    }

    async fn get_post(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn put_post(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"updated":"{id}"}}"#))
    }

    async fn del_post(Path(_id): Path<String>) -> Response {
        StatusCode::NO_CONTENT.into_response()
    }

    async fn post_comments(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"post":"{id}","comments":[]}}"#))
    }

    async fn create_comment(Path(id): Path<String>, _body: Bytes) -> Response {
        ao(
            StatusCode::CREATED,
            JSON_CT,
            format!(r#"{{"post":"{id}","id":"1"}}"#),
        )
    }

    async fn get_comment(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn categories() -> Response {
        json_static(r#"{"categories":[]}"#)
    }

    async fn category(Path(slug): Path<String>) -> Response {
        json_owned(format!(r#"{{"category":"{slug}"}}"#))
    }

    async fn category_items(Path(slug): Path<String>) -> Response {
        json_owned(format!(r#"{{"category":"{slug}","items":[]}}"#))
    }

    async fn search() -> Response {
        json_static(r#"{"results":[]}"#)
    }

    async fn static_file(Path(filepath): Path<String>) -> Response {
        ao(
            StatusCode::OK,
            TEXT_CT,
            format!("static:{filepath}"),
        )
    }

    async fn v2_user(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"id":"{id}","v":2}}"#))
    }

    async fn v2_order_item(
        Path((order_id, item_id)): Path<(String, String)>,
    ) -> Response {
        json_owned(format!(
            r#"{{"order":"{order_id}","item":"{item_id}"}}"#
        ))
    }

    async fn admin() -> Response {
        json_static(r#"{"admin":true}"#)
    }

    async fn admin_users() -> Response {
        json_static(r#"{"users":[]}"#)
    }

    async fn admin_create_user(_body: Bytes) -> Response {
        ar(StatusCode::CREATED, JSON_CT, r#"{"id":"1"}"#)
    }

    async fn admin_user(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn admin_delete_user(Path(_id): Path<String>) -> Response {
        StatusCode::NO_CONTENT.into_response()
    }

    async fn admin_stats() -> Response {
        json_static(r#"{"stats":{}}"#)
    }

    async fn admin_logs() -> Response {
        json_static(r#"{"logs":[]}"#)
    }

    async fn metrics() -> Response {
        ar(StatusCode::OK, TEXT_CT, "metrics")
    }

    async fn version() -> Response {
        json_static(r#"{"version":"1.0"}"#)
    }

    async fn tags_list() -> Response {
        json_static(r#"{"tags":[]}"#)
    }

    async fn get_tag(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn notifications() -> Response {
        json_static(r#"{"notifications":[]}"#)
    }

    async fn get_notification(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn get_media(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn media_download(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"download":"{id}"}}"#))
    }

    async fn feeds() -> Response {
        json_static(r#"{"feeds":[]}"#)
    }

    async fn get_feed(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn teams() -> Response {
        json_static(r#"{"teams":[]}"#)
    }

    async fn team_members(Path(id): Path<String>) -> Response {
        json_owned(format!(r#"{{"team":"{id}","members":[]}}"#))
    }

    async fn org_repo(Path((org, repo)): Path<(String, String)>) -> Response {
        json_owned(format!(r#"{{"org":"{org}","repo":"{repo}"}}"#))
    }

    async fn org_repo_issues(
        Path((org, repo)): Path<(String, String)>,
    ) -> Response {
        json_owned(format!(
            r#"{{"org":"{org}","repo":"{repo}","issues":[]}}"#
        ))
    }

    async fn assets(Path(path): Path<String>) -> Response {
        ao(StatusCode::OK, TEXT_CT, format!("asset:{path}"))
    }

    #[tokio::main]
    pub async fn run(addr: String) {
        let app = Router::new()
            .route("/health", get(health))
            .route("/api/v1/users", get(users_list).post(create_user))
            .route("/api/v1/users/me", get(me_user))
            .route(
                "/api/v1/users/{id}",
                get(get_user).put(put_user).patch(patch_user).delete(del_user),
            )
            .route("/api/v1/users/{id}/posts", get(user_posts))
            .route("/api/v1/users/{id}/posts/{post_id}", get(user_post))
            .route("/api/v1/users/{id}/settings", get(user_settings))
            .route("/api/v1/posts", get(posts_list).post(create_post))
            .route(
                "/api/v1/posts/{id}",
                get(get_post).put(put_post).delete(del_post),
            )
            .route(
                "/api/v1/posts/{id}/comments",
                get(post_comments).post(create_comment),
            )
            .route("/api/v1/comments/{id}", get(get_comment))
            .route("/api/v1/categories", get(categories))
            .route("/api/v1/categories/{slug}", get(category))
            .route("/api/v1/categories/{slug}/items", get(category_items))
            .route("/api/v1/search", get(search))
            .route("/api/v1/static/{*filepath}", get(static_file))
            .route("/api/v2/users/{id}", get(v2_user))
            .route(
                "/api/v2/orders/{order_id}/items/{item_id}",
                get(v2_order_item),
            )
            .route("/admin", get(admin))
            .route("/admin/users", get(admin_users).post(admin_create_user))
            .route(
                "/admin/users/{id}",
                get(admin_user).delete(admin_delete_user),
            )
            .route("/admin/stats", get(admin_stats))
            .route("/admin/logs", get(admin_logs))
            .route("/metrics", get(metrics))
            .route("/version", get(version))
            .route("/api/v1/tags", get(tags_list))
            .route("/api/v1/tags/{id}", get(get_tag))
            .route("/api/v1/notifications", get(notifications))
            .route("/api/v1/notifications/{id}", get(get_notification))
            .route("/api/v1/media/{id}", get(get_media))
            .route("/api/v1/media/{id}/download", get(media_download))
            .route("/api/v1/feeds", get(feeds))
            .route("/api/v1/feeds/{id}", get(get_feed))
            .route("/api/v1/teams", get(teams))
            .route("/api/v1/teams/{id}/members", get(team_members))
            .route("/api/v1/orgs/{org}/repos/{repo}", get(org_repo))
            .route(
                "/api/v1/orgs/{org}/repos/{repo}/issues",
                get(org_repo_issues),
            )
            .route("/assets/{*path}", get(assets))
            .method_not_allowed_fallback(method_not_allowed)
            .fallback(not_found);

        let listener = tokio::net::TcpListener::bind(addr).await.expect("bind");
        axum::serve(listener, app).await.expect("serve");
    }
}

mod actix_s {
    use super::*;
    use actix_web::body::MessageBody;
    use actix_web::http::StatusCode;
    use actix_web::{web, App, HttpResponse, HttpServer};

    fn resp<B: MessageBody + 'static>(
        status: StatusCode,
        ct: &'static str,
        body: B,
    ) -> HttpResponse {
        HttpResponse::build(status).content_type(ct).body(body)
    }

    fn ar(status: StatusCode, ct: &'static str, body: &'static str) -> HttpResponse {
        resp(status, ct, body)
    }

    fn ao(status: StatusCode, ct: &'static str, body: String) -> HttpResponse {
        resp(status, ct, body)
    }

    fn json_static(body: &'static str) -> HttpResponse {
        ar(StatusCode::OK, JSON_CT, body)
    }

    fn json_owned(body: String) -> HttpResponse {
        ao(StatusCode::OK, JSON_CT, body)
    }

    async fn not_found() -> HttpResponse {
        ar(StatusCode::NOT_FOUND, JSON_CT, r#"{"error":"not found"}"#)
    }

    async fn method_not_allowed() -> HttpResponse {
        ar(
            StatusCode::METHOD_NOT_ALLOWED,
            JSON_CT,
            r#"{"error":"method not allowed"}"#,
        )
    }

    async fn health() -> HttpResponse {
        ar(StatusCode::OK, TEXT_CT, "ok")
    }

    async fn users_list() -> HttpResponse {
        json_static(r#"{"users":[]}"#)
    }

    async fn create_user(_body: web::Bytes) -> HttpResponse {
        ar(
            StatusCode::CREATED,
            JSON_CT,
            r#"{"id":"1","name":"alice"}"#,
        )
    }

    async fn me_user() -> HttpResponse {
        json_static(r#"{"id":"me"}"#)
    }

    async fn get_user(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn put_user(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"updated":"{id}"}}"#))
    }

    async fn patch_user(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"patched":"{id}"}}"#))
    }

    async fn del_user(_id: web::Path<String>) -> HttpResponse {
        HttpResponse::NoContent().finish()
    }

    async fn user_posts(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"user":"{id}","posts":[]}}"#))
    }

    async fn user_post(path: web::Path<(String, String)>) -> HttpResponse {
        let (id, post_id) = path.into_inner();
        json_owned(format!(r#"{{"user":"{id}","post":"{post_id}"}}"#))
    }

    async fn user_settings(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"user":"{id}"}}"#))
    }

    async fn posts_list() -> HttpResponse {
        json_static(r#"{"posts":[]}"#)
    }

    async fn create_post(_body: web::Bytes) -> HttpResponse {
        ar(StatusCode::CREATED, JSON_CT, r#"{"id":"1"}"#)
    }

    async fn get_post(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn put_post(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"updated":"{id}"}}"#))
    }

    async fn del_post(_id: web::Path<String>) -> HttpResponse {
        HttpResponse::NoContent().finish()
    }

    async fn post_comments(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"post":"{id}","comments":[]}}"#))
    }

    async fn create_comment(
        id: web::Path<String>,
        _body: web::Bytes,
    ) -> HttpResponse {
        let id = id.into_inner();
        ao(
            StatusCode::CREATED,
            JSON_CT,
            format!(r#"{{"post":"{id}","id":"1"}}"#),
        )
    }

    async fn get_comment(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn categories() -> HttpResponse {
        json_static(r#"{"categories":[]}"#)
    }

    async fn category(slug: web::Path<String>) -> HttpResponse {
        let slug = slug.into_inner();
        json_owned(format!(r#"{{"category":"{slug}"}}"#))
    }

    async fn category_items(slug: web::Path<String>) -> HttpResponse {
        let slug = slug.into_inner();
        json_owned(format!(r#"{{"category":"{slug}","items":[]}}"#))
    }

    async fn search() -> HttpResponse {
        json_static(r#"{"results":[]}"#)
    }

    async fn static_file(filepath: web::Path<String>) -> HttpResponse {
        let filepath = filepath.into_inner();
        ao(StatusCode::OK, TEXT_CT, format!("static:{filepath}"))
    }

    async fn v2_user(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"id":"{id}","v":2}}"#))
    }

    async fn v2_order_item(
        path: web::Path<(String, String)>,
    ) -> HttpResponse {
        let (order_id, item_id) = path.into_inner();
        json_owned(format!(
            r#"{{"order":"{order_id}","item":"{item_id}"}}"#
        ))
    }

    async fn admin() -> HttpResponse {
        json_static(r#"{"admin":true}"#)
    }

    async fn admin_users() -> HttpResponse {
        json_static(r#"{"users":[]}"#)
    }

    async fn admin_create_user(_body: web::Bytes) -> HttpResponse {
        ar(StatusCode::CREATED, JSON_CT, r#"{"id":"1"}"#)
    }

    async fn admin_user(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn admin_delete_user(_id: web::Path<String>) -> HttpResponse {
        HttpResponse::NoContent().finish()
    }

    async fn admin_stats() -> HttpResponse {
        json_static(r#"{"stats":{}}"#)
    }

    async fn admin_logs() -> HttpResponse {
        json_static(r#"{"logs":[]}"#)
    }

    async fn metrics() -> HttpResponse {
        ar(StatusCode::OK, TEXT_CT, "metrics")
    }

    async fn version() -> HttpResponse {
        json_static(r#"{"version":"1.0"}"#)
    }

    async fn tags_list() -> HttpResponse {
        json_static(r#"{"tags":[]}"#)
    }

    async fn get_tag(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn notifications() -> HttpResponse {
        json_static(r#"{"notifications":[]}"#)
    }

    async fn get_notification(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn get_media(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn media_download(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"download":"{id}"}}"#))
    }

    async fn feeds() -> HttpResponse {
        json_static(r#"{"feeds":[]}"#)
    }

    async fn get_feed(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"id":"{id}"}}"#))
    }

    async fn teams() -> HttpResponse {
        json_static(r#"{"teams":[]}"#)
    }

    async fn team_members(id: web::Path<String>) -> HttpResponse {
        let id = id.into_inner();
        json_owned(format!(r#"{{"team":"{id}","members":[]}}"#))
    }

    async fn org_repo(path: web::Path<(String, String)>) -> HttpResponse {
        let (org, repo) = path.into_inner();
        json_owned(format!(r#"{{"org":"{org}","repo":"{repo}"}}"#))
    }

    async fn org_repo_issues(
        path: web::Path<(String, String)>,
    ) -> HttpResponse {
        let (org, repo) = path.into_inner();
        json_owned(format!(
            r#"{{"org":"{org}","repo":"{repo}","issues":[]}}"#
        ))
    }

    async fn assets(path: web::Path<String>) -> HttpResponse {
        let path = path.into_inner();
        ao(StatusCode::OK, TEXT_CT, format!("asset:{path}"))
    }

    macro_rules! res {
        ($path:expr, $($m:ident => $h:ident),+) => {{
            let r = web::resource($path);
            $( let r = r.route(web::$m().to($h)); )+
            r.default_service(web::to(method_not_allowed))
        }};
    }

    #[actix_web::main]
    pub async fn run(addr: String) -> std::io::Result<()> {
        HttpServer::new(|| {
            App::new()
                .service(res!("/health", get => health))
                .service(res!("/api/v1/users", get => users_list, post => create_user))
                .service(res!("/api/v1/users/me", get => me_user))
                .service(res!(
                    "/api/v1/users/{id}",
                    get => get_user,
                    put => put_user,
                    patch => patch_user,
                    delete => del_user
                ))
                .service(res!("/api/v1/users/{id}/posts", get => user_posts))
                .service(res!(
                    "/api/v1/users/{id}/posts/{post_id}",
                    get => user_post
                ))
                .service(res!("/api/v1/users/{id}/settings", get => user_settings))
                .service(res!("/api/v1/posts", get => posts_list, post => create_post))
                .service(res!(
                    "/api/v1/posts/{id}",
                    get => get_post,
                    put => put_post,
                    delete => del_post
                ))
                .service(res!(
                    "/api/v1/posts/{id}/comments",
                    get => post_comments,
                    post => create_comment
                ))
                .service(res!("/api/v1/comments/{id}", get => get_comment))
                .service(res!("/api/v1/categories", get => categories))
                .service(res!("/api/v1/categories/{slug}", get => category))
                .service(res!(
                    "/api/v1/categories/{slug}/items",
                    get => category_items
                ))
                .service(res!("/api/v1/search", get => search))
                .service(res!(
                    "/api/v1/static/{filepath:.*}",
                    get => static_file
                ))
                .service(res!("/api/v2/users/{id}", get => v2_user))
                .service(res!(
                    "/api/v2/orders/{order_id}/items/{item_id}",
                    get => v2_order_item
                ))
                .service(res!("/admin", get => admin))
                .service(res!(
                    "/admin/users",
                    get => admin_users,
                    post => admin_create_user
                ))
                .service(res!(
                    "/admin/users/{id}",
                    get => admin_user,
                    delete => admin_delete_user
                ))
                .service(res!("/admin/stats", get => admin_stats))
                .service(res!("/admin/logs", get => admin_logs))
                .service(res!("/metrics", get => metrics))
                .service(res!("/version", get => version))
                .service(res!("/api/v1/tags", get => tags_list))
                .service(res!("/api/v1/tags/{id}", get => get_tag))
                .service(res!("/api/v1/notifications", get => notifications))
                .service(res!(
                    "/api/v1/notifications/{id}",
                    get => get_notification
                ))
                .service(res!("/api/v1/media/{id}", get => get_media))
                .service(res!(
                    "/api/v1/media/{id}/download",
                    get => media_download
                ))
                .service(res!("/api/v1/feeds", get => feeds))
                .service(res!("/api/v1/feeds/{id}", get => get_feed))
                .service(res!("/api/v1/teams", get => teams))
                .service(res!(
                    "/api/v1/teams/{id}/members",
                    get => team_members
                ))
                .service(res!(
                    "/api/v1/orgs/{org}/repos/{repo}",
                    get => org_repo
                ))
                .service(res!(
                    "/api/v1/orgs/{org}/repos/{repo}/issues",
                    get => org_repo_issues
                ))
                .service(res!("/assets/{path:.*}", get => assets))
                .default_service(web::route().to(not_found))
        })
        .bind(addr)?
        .run()
        .await
    }
}

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let server = args.get(1).map(String::as_str).unwrap_or("axum");
    let addr = args
        .get(2)
        .cloned()
        .unwrap_or_else(|| "127.0.0.1:18080".to_string());
    match server {
        "actix" => {
            actix_s::run(addr).expect("actix server");
        }
        _ => ax::run(addr),
    }
}
