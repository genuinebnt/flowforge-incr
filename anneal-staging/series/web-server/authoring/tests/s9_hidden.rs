use std::sync::Arc;
use std::time::{Duration, Instant};

fn value(report: &str, name: &str) -> Option<i64> {
    report.lines().find_map(|l| l.strip_prefix(name)?.strip_prefix(' ')?.trim().parse().ok())
}

/// Waits for a number that changes when the server finishes something the client cannot see.
fn settles(metrics: &Metrics, name: &str, want: i64) {
    let deadline = Instant::now() + PATIENCE;
    while value(&metrics.render(), name) != Some(want) {
        assert!(Instant::now() < deadline, "{name} never became {want}: {:?}", value(&metrics.render(), name));
        std::thread::sleep(Duration::from_millis(2));
    }
}

fn start(config: Config, gate: Gate) -> (Server, Arc<Metrics>) {
    let metrics = config.metrics.clone();
    let mut r = Router::new();
    r.add("GET", "/hello", |_, _| Response::text(200, "hello"));
    r.add("GET", "/block", move |_, _| {
        gate.pass();
        Response::text(200, "released")
    });
    r.add("GET", "/boom", |_, _| panic!("x"));
    r.add("GET", "/metrics", metrics_handler(metrics.clone()));
    (Server::start(config, App::new(r).wrap(catch_panics())).unwrap(), metrics)
}

#[test]
fn nearest_rank_within_an_eighth_for_random_values() {
    let mut rng = anneal_prelude::Rng::new(81009);
    for _ in 0..200 {
        let h = Histogram::default();
        let n = 1 + rng.below(60);
        let scale = rng.below(60);
        let mut values: Vec<u64> = (0..n).map(|_| rng.next_u64() >> (4 + rng.below(1 + scale))).collect();
        for &v in &values {
            h.record(v);
        }
        values.sort_unstable();
        for q in [0.0, 0.25, 0.5, 0.9, 0.99, 1.0] {
            let rank = ((q * n as f64).ceil() as usize).max(1);
            let exact = values[rank - 1];
            let got = h.quantile(q);
            let top = exact.saturating_add(exact / 8).min(values[n - 1]);
            check!(format!("q={q} of {n} values, exact {exact}, got {got}"), got >= exact && got <= top, true);
        }
    }
}

#[test]
fn the_whole_range_of_u64_is_accepted() {
    let h = Histogram::default();
    for v in [0, 1, 15, 16, 1 << 40, 1 << 50, u64::MAX / 2, u64::MAX] {
        h.record(v);
    }
    check!("extremes", (h.quantile(1.0), h.quantile(0.0), h.count(), h.sum()), (u64::MAX, 0, 8, u64::MAX));
    let h = Histogram::default();
    h.record(1 << 50);
    h.record(u64::MAX);
    let low = h.quantile(0.5);
    check!(format!("a large value stays close: {low}"), (1u64 << 50..=(1u64 << 50) + (1 << 47)).contains(&low), true);
}

#[test]
fn an_empty_histogram() {
    check!("empty", (Histogram::default().quantile(0.5), Histogram::default().count()), (0, 0));
}

#[test]
fn recording_from_many_threads_loses_nothing() {
    let h = Arc::new(Histogram::default());
    let hs: Vec<_> = (0..4).map(|_| { let h = h.clone(); std::thread::spawn(move || for i in 0..20_000u64 { h.record(i % 500) }) }).collect();
    for t in hs {
        t.join().unwrap();
    }
    check!("count and sum", (h.count(), h.sum()), (80_000, 4 * 40 * (0..500u64).sum::<u64>()));
}

#[test]
fn buckets_are_cumulative_and_never_decrease() {
    let (server, metrics) = start(Config::default(), Gate::default());
    for _ in 0..20 {
        fetch(server.addr(), "/hello");
    }
    let report = metrics.render();
    let buckets: Vec<(String, i64)> = report
        .lines()
        .filter(|l| l.starts_with("http_request_duration_us_bucket"))
        .map(|l| {
            let (name, v) = l.rsplit_once(' ').unwrap();
            (name.to_string(), v.parse().unwrap())
        })
        .collect();
    let names: Vec<String> = ["100", "250", "500", "1000", "2500", "5000", "10000", "50000", "100000", "+Inf"].iter().map(|le| format!("http_request_duration_us_bucket{{le=\"{le}\"}}")).collect();
    check!("bucket lines in order", buckets.iter().map(|(n, _)| n.clone()).collect::<Vec<_>>(), names);
    check!(format!("never decreasing: {buckets:?}"), buckets.windows(2).all(|w| w[0].1 <= w[1].1), true);
    check!("last is the count", buckets.last().map(|b| b.1), value(&report, "http_request_duration_us_count"));
    // handlers that only build a short string take far less than 100 ms
    check!("all within the largest bound", buckets[8].1, 20);
}

#[test]
fn a_slow_handler_lands_above_the_small_buckets() {
    let gate = Gate::default();
    let (server, metrics) = start(Config::default(), gate.clone());
    let mut c = Client::connect(server.addr());
    c.send(b"GET /block HTTP/1.1\r\nHost: t\r\n\r\n");
    gate.wait_for(1);
    std::thread::sleep(Duration::from_millis(15));
    gate.open();
    c.response();
    let report = metrics.render();
    check!("not in le=10000", value(&report, "http_request_duration_us_bucket{le=\"10000\"}"), Some(0));
    check!("sum is at least 15 ms", value(&report, "http_request_duration_us_sum").is_some_and(|s| s >= 15_000), true);
    check!("p99 too", value(&report, "http_request_duration_us_p99").is_some_and(|s| s >= 15_000), true);
}

#[test]
fn every_final_response_is_counted_including_refusals() {
    let config = Config { request_timeout: Duration::from_millis(200), ..Config::default() };
    let (server, metrics) = start(config, Gate::default());
    exchange(server.addr(), b"BAD\r\n\r\n");
    exchange(server.addr(), b"GET /slow HTTP/1.1\r\n");
    fetch(server.addr(), "/boom");
    let mut c = Client::connect(server.addr());
    c.send(b"POST /hello HTTP/1.1\r\nHost: t\r\nContent-Length: 1\r\nExpect: 100-continue\r\nConnection: close\r\n\r\n");
    check!("interim", c.response().status, 100);
    c.send(b"x");
    check!("405", c.response().status, 405);
    let report = metrics.render();
    check!("four final responses", value(&report, "http_requests_total"), Some(4));
    check!("4xx and 5xx", (value(&report, "http_responses_total{class=\"4xx\"}"), value(&report, "http_responses_total{class=\"5xx\"}"), value(&report, "http_responses_total{class=\"1xx\"}")), (Some(3), Some(1), Some(0)));
}

#[test]
fn gauges_follow_open_and_waiting_connections() {
    let gate = Gate::default();
    let (server, metrics) = start(Config { workers: 2, queue_cap: 2, ..Config::default() }, gate.clone());
    let mut busy = Vec::new();
    for n in 1..=2 {
        let mut c = Client::connect(server.addr());
        c.send(b"GET /block HTTP/1.1\r\nHost: t\r\nConnection: close\r\n\r\n");
        busy.push(c);
        gate.wait_for(n);
    }
    settles(&metrics, "http_queue_depth", 0);
    check!("two active", value(&metrics.render(), "http_connections_active"), Some(2));
    let waiting: Vec<Client> = (0..2)
        .map(|_| {
            let mut c = Client::connect(server.addr());
            c.send(b"GET /hello HTTP/1.1\r\nHost: t\r\nConnection: close\r\n\r\n");
            c
        })
        .collect();
    settles(&metrics, "http_queue_depth", 2);
    let refused = Client::connect(server.addr()).everything();
    check!("refused", decode(&refused, false).status, 503);
    let report = metrics.render();
    check!("one refusal", (value(&report, "http_connections_rejected_total"), value(&report, "http_connections_accepted_total"), value(&report, "http_requests_total"), value(&report, "http_responses_total{class=\"5xx\"}")), (Some(1), Some(5), Some(1), Some(1)));
    gate.open();
    for c in busy.into_iter().chain(waiting) {
        c.everything();
    }
    settles(&metrics, "http_connections_active", 0);
    settles(&metrics, "http_queue_depth", 0);
}

#[test]
fn the_report_does_not_count_the_request_that_asks_for_it() {
    let (server, _) = start(Config::default(), Gate::default());
    let first = fetch(server.addr(), "/metrics").text();
    let second = fetch(server.addr(), "/metrics").text();
    check!("0 then 1", (value(&first, "http_requests_total"), value(&second, "http_requests_total")), (Some(0), Some(1)));
}

#[test]
fn the_report_names_and_types() {
    let report = Metrics::default().render();
    for line in ["# TYPE http_requests_total counter", "# TYPE http_connections_active gauge", "# TYPE http_queue_depth gauge", "# TYPE http_request_duration_us histogram"] {
        check!(line, report.lines().any(|l| l == line), true);
    }
    let w = {
        let (server, _) = start(Config::default(), Gate::default());
        fetch(server.addr(), "/metrics")
    };
    check!("content type", w.header("content-type").map(str::to_string), Some("text/plain; version=0.0.4".to_string()));
}
