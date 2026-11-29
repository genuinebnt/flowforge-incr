use std::sync::Arc;

/// The value on the line that starts with `name` and a space.
fn value(report: &str, name: &str) -> Option<u64> {
    report.lines().find_map(|l| l.strip_prefix(name)?.strip_prefix(' ')?.trim().parse().ok())
}

fn start(workers: usize) -> (Server, Arc<Metrics>) {
    let metrics = Arc::new(Metrics::default());
    let mut r = Router::new();
    r.add("GET", "/hello", |_, _| Response::text(200, "hello"));
    r.add("GET", "/metrics", metrics_handler(metrics.clone()));
    let server = Server::start(Config { workers, metrics: metrics.clone(), ..Config::default() }, App::new(r)).unwrap();
    (server, metrics)
}

#[test]
fn small_values_are_exact() {
    let h = Histogram::default();
    for v in 1..=10 {
        h.record(v);
    }
    check!("1 to 10", (h.count(), h.sum(), h.quantile(0.5), h.quantile(1.0)), (10, 55, 5, 10));
}

#[test]
fn large_quantiles_are_close() {
    let h = Histogram::default();
    for v in 1..=10_000 {
        h.record(v);
    }
    let p99 = h.quantile(0.99);
    check!(format!("p99 = {p99}, wanted 9900 to 11137"), (9_900..=11_137).contains(&p99), true);
}

#[test]
fn the_report_counts_requests_by_class() {
    let (server, _) = start(4);
    for path in ["/hello", "/hello", "/nope"] {
        fetch(server.addr(), path);
    }
    let report = fetch(server.addr(), "/metrics").text();
    check!("requests", value(&report, "http_requests_total"), Some(3));
    check!("classes", (value(&report, "http_responses_total{class=\"2xx\"}"), value(&report, "http_responses_total{class=\"4xx\"}")), (Some(2), Some(1)));
}

#[test]
fn reused_connections_are_counted() {
    let (server, metrics) = start(4);
    let mut c = Client::connect(server.addr());
    for _ in 0..4 {
        c.send(b"GET /hello HTTP/1.1\r\nHost: t\r\n\r\n");
        c.response();
    }
    let report = metrics.render();
    check!("one connection, four requests", (value(&report, "http_connections_accepted_total"), value(&report, "http_requests_reused_total")), (Some(1), Some(3)));
}

#[test]
fn durations_form_a_histogram() {
    let (server, metrics) = start(4);
    for _ in 0..5 {
        fetch(server.addr(), "/hello");
    }
    let report = metrics.render();
    check!("count and +Inf", (value(&report, "http_request_duration_us_count"), value(&report, "http_request_duration_us_bucket{le=\"+Inf\"}")), (Some(5), Some(5)));
}
