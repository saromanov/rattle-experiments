use matchit::Router;
use std::time::Instant;

struct Routers {
    get: Router<u32>,
    post: Router<u32>,
    put: Router<u32>,
    patch: Router<u32>,
    delete: Router<u32>,
}

impl Routers {
    fn new() -> Self {
        Self {
            get: Router::new(),
            post: Router::new(),
            put: Router::new(),
            patch: Router::new(),
            delete: Router::new(),
        }
    }

    fn add(&mut self, method: &str, path: &str, id: u32) {
        let r = match method {
            "GET" => &mut self.get,
            "POST" => &mut self.post,
            "PUT" => &mut self.put,
            "PATCH" => &mut self.patch,
            "DELETE" => &mut self.delete,
            _ => panic!("unsupported method"),
        };
        r.insert(path, id).unwrap();
    }

    fn at(&self, method: &str, path: &str) -> Option<(u32, usize)> {
        let r = match method {
            "GET" => &self.get,
            "POST" => &self.post,
            "PUT" => &self.put,
            "PATCH" => &self.patch,
            "DELETE" => &self.delete,
            _ => return None,
        };
        r.at(path).ok().map(|m| (*m.value, m.params.len()))
    }
}

fn build_router() -> Routers {
    let mut r = Routers::new();
    r.add("GET", "/health", 1);
    r.add("GET", "/api/v1/users", 2);
    r.add("POST", "/api/v1/users", 3);
    r.add("GET", "/api/v1/users/me", 4);
    r.add("GET", "/api/v1/users/{id}", 5);
    r.add("PUT", "/api/v1/users/{id}", 6);
    r.add("PATCH", "/api/v1/users/{id}", 7);
    r.add("DELETE", "/api/v1/users/{id}", 8);
    r.add("GET", "/api/v1/users/{id}/posts", 9);
    r.add("GET", "/api/v1/users/{id}/posts/{post_id}", 10);
    r.add("GET", "/api/v1/users/{id}/settings", 11);
    r.add("GET", "/api/v1/posts", 12);
    r.add("POST", "/api/v1/posts", 13);
    r.add("GET", "/api/v1/posts/{id}", 14);
    r.add("PUT", "/api/v1/posts/{id}", 15);
    r.add("DELETE", "/api/v1/posts/{id}", 16);
    r.add("GET", "/api/v1/posts/{id}/comments", 17);
    r.add("POST", "/api/v1/posts/{id}/comments", 18);
    r.add("GET", "/api/v1/comments/{id}", 19);
    r.add("GET", "/api/v1/categories", 20);
    r.add("GET", "/api/v1/categories/{slug}", 21);
    r.add("GET", "/api/v1/categories/{slug}/items", 22);
    r.add("GET", "/api/v1/search", 23);
    r.add("GET", "/api/v1/static/{*filepath}", 24);
    r.add("GET", "/api/v2/users/{id}", 25);
    r.add("GET", "/api/v2/orders/{order_id}/items/{item_id}", 26);
    r.add("GET", "/admin", 27);
    r.add("GET", "/admin/users", 28);
    r.add("POST", "/admin/users", 29);
    r.add("GET", "/admin/users/{id}", 30);
    r.add("DELETE", "/admin/users/{id}", 31);
    r.add("GET", "/admin/stats", 32);
    r.add("GET", "/admin/logs", 33);
    r.add("GET", "/metrics", 34);
    r.add("GET", "/version", 35);
    r.add("GET", "/api/v1/tags", 36);
    r.add("GET", "/api/v1/tags/{id}", 37);
    r.add("GET", "/api/v1/notifications", 38);
    r.add("GET", "/api/v1/notifications/{id}", 39);
    r.add("GET", "/api/v1/media/{id}", 40);
    r.add("GET", "/api/v1/media/{id}/download", 41);
    r.add("GET", "/api/v1/feeds", 42);
    r.add("GET", "/api/v1/feeds/{id}", 43);
    r.add("GET", "/api/v1/teams", 44);
    r.add("GET", "/api/v1/teams/{id}/members", 45);
    r.add("GET", "/api/v1/orgs/{org}/repos/{repo}", 46);
    r.add("GET", "/api/v1/orgs/{org}/repos/{repo}/issues", 47);
    r.add("GET", "/assets/{*path}", 48);
    r
}

fn run_route_bench(iterations: usize) {
    let router = build_router();
    let paths: [&str; 8] = [
        "/api/v1/users/42",
        "/api/v1/users/42/posts",
        "/api/v1/users/42/posts/7",
        "/api/v1/posts/99",
        "/api/v1/static/css/app.css",
        "/api/v1/categories/books/items",
        "/api/v1/users/me",
        "/api/v1/orgs/acme/repos/site/issues",
    ];
    let cycle: [usize; 16] = [0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7];
    let start = Instant::now();
    let mut checksum: usize = 0;
    let mut i = 0usize;
    while i < iterations {
        let idx = cycle[i & 15];
        match router.at("GET", paths[idx]) {
            Some((id, count)) => {
                checksum = checksum.wrapping_add(id as usize);
                checksum = checksum.wrapping_add(count);
            }
            None => {
                checksum = checksum.wrapping_add(1000);
            }
        }
        i += 1;
    }
    let elapsed = start.elapsed().as_nanos();
    let ns = elapsed as f64 / iterations as f64;
    println!(
        "ns_per_match={:.2} matches={} checksum={}",
        ns, iterations, checksum
    );
}

fn main() {
    let iterations = std::env::args()
        .nth(1)
        .and_then(|s| s.parse::<usize>().ok())
        .unwrap_or(1_000_000);
    run_route_bench(iterations);
}
