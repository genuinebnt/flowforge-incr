use std::time::{Duration, Instant};

fn app() -> App {
    let mut r = Router::new();
    r.add("GET", "/echo/:word", |_, p| Response::text(200, p.get("word").unwrap_or("").to_string()));
    r.add("POST", "/echo", |req, _| Response::new(200).bytes(req.body.clone()));
    r.add("GET", "/count", |_, _| Response::new(200).stream((0..3).map(|i| format!("{i};").into_bytes())));
    App::new(r)
}

fn start(config: Config) -> Server {
    Server::start(config, app()).expect("start")
}

fn get(path: &str) -> Vec<u8> {
    format!("GET {path} HTTP/1.1\r\nHost: t\r\n\r\n").into_bytes()
}

/// Sends one byte every 25 ms, keeping the connection busy, until a response starts to arrive.
fn drip_until_answered(addr: std::net::SocketAddr, first: &[u8], then: u8) -> (Wire, usize) {
    let mut c = Client::connect(addr);
    c.send(first);
    c.reader.source.set_read_timeout(Some(Duration::from_millis(25))).unwrap();
    let mut sent = 0;
    while c.reader.fill().is_err() {
        assert!(sent < 120, "no reply although {sent} single bytes were sent, 25 ms apart");
        let _ = c.try_send(&[then]);
        sent += 1;
    }
    c.reader.source.set_read_timeout(Some(PATIENCE)).unwrap();
    (c.response(), sent)
}

#[test]
fn a_client_dripping_header_bytes_gets_408_while_still_sending() {
    let server = start(Config { request_timeout: Duration::from_millis(300), ..Config::default() });
    let (w, _) = drip_until_answered(server.addr(), b"GET / HTTP/1.1\r\nX: ", b'a');
    check!("dripped header", w.status, 408);
}

#[test]
fn a_client_dripping_body_bytes_gets_408_too() {
    let server = start(Config { request_timeout: Duration::from_millis(300), ..Config::default() });
    let (w, _) = drip_until_answered(server.addr(), b"POST /echo HTTP/1.1\r\nHost: t\r\nContent-Length: 1000\r\n\r\n", b'b');
    check!("dripped body", w.status, 408);
}

#[test]
fn the_request_clock_starts_with_the_request_not_the_connection() {
    // idle for longer than the request timeout, then send a request in two parts
    let server = start(Config { request_timeout: Duration::from_millis(500), idle_timeout: Duration::from_secs(5), ..Config::default() });
    let mut c = Client::connect(server.addr());
    std::thread::sleep(Duration::from_millis(650));
    c.send(b"GET /echo/late HTTP/1.1\r\n");
    std::thread::sleep(Duration::from_millis(50));
    c.send(b"Host: t\r\n\r\n");
    check!("not timed out", c.response().text(), "late".to_string());
}

#[test]
fn a_request_may_take_longer_than_the_idle_timeout() {
    let server = start(Config { idle_timeout: Duration::from_millis(200), request_timeout: Duration::from_secs(3), ..Config::default() });
    let mut c = Client::connect(server.addr());
    c.send(b"GET /echo/slow HTTP/1.1\r\n");
    std::thread::sleep(Duration::from_millis(450));
    c.send(b"Host: t\r\n\r\n");
    check!("still served", c.response().text(), "slow".to_string());
}

#[test]
fn a_connection_that_never_sends_is_closed_after_the_idle_timeout() {
    let server = start(Config { idle_timeout: Duration::from_millis(250), workers: 1, ..Config::default() });
    let mut silent = Client::connect(server.addr());
    // the only worker is with the silent client; this one is served once it has been dropped
    let began = Instant::now();
    check!("the next client gets its turn", fetch(server.addr(), "/echo/next").status, 200);
    assert!(began.elapsed() < Duration::from_secs(3));
    check!("silent one closed without a response", silent.closed(), true);
}

#[test]
fn the_last_allowed_request_says_close() {
    let server = start(Config { max_requests_per_conn: 3, ..Config::default() });
    let mut c = Client::connect(server.addr());
    c.send(&[get("/echo/1"), get("/echo/2"), get("/echo/3"), get("/echo/4")].concat());
    let got: Vec<(String, String)> = (0..3)
        .map(|_| {
            let w = c.response();
            (w.text(), w.header("connection").unwrap_or("").to_string())
        })
        .collect();
    let want = [("1", "keep-alive"), ("2", "keep-alive"), ("3", "close")].map(|(a, b)| (a.to_string(), b.to_string())).to_vec();
    check!("three of four", got, want);
    check!("then closed, the fourth unanswered", c.everything(), Vec::new());
}

#[test]
fn http_1_0_closes_unless_it_asks_to_stay() {
    let server = start(Config::default());
    check!("plain 1.0", exchange(server.addr(), b"GET /echo/a HTTP/1.0\r\n\r\n").header("connection").map(str::to_string), Some("close".to_string()));
    let mut c = Client::connect(server.addr());
    for _ in 0..2 {
        c.send(b"GET /echo/b HTTP/1.0\r\nConnection: Keep-Alive\r\n\r\n");
        check!("1.0 with keep-alive", c.response().header("connection").map(str::to_string), Some("keep-alive".to_string()));
    }
}

#[test]
fn close_is_found_among_other_tokens() {
    let server = start(Config::default());
    let w = exchange(server.addr(), b"GET /echo/a HTTP/1.1\r\nHost: t\r\nConnection: TE, close\r\n\r\n");
    check!("TE, close", w.header("connection").map(str::to_string), Some("close".to_string()));
}

#[test]
fn head_and_streams_leave_the_connection_usable() {
    let server = start(Config::default());
    let mut c = Client::connect(server.addr());
    c.send(b"HEAD /echo/abc HTTP/1.1\r\nHost: t\r\n\r\n");
    check!("HEAD", c.head_response().header("content-length").map(str::to_string), Some("3".to_string()));
    c.send(&get("/count"));
    check!("stream", c.response().text(), "0;1;2;".to_string());
    c.send(&get("/echo/after"));
    check!("afterwards", c.response().text(), "after".to_string());
}

#[test]
fn a_bad_request_in_a_pipeline_ends_the_connection_after_the_good_ones() {
    let server = start(Config::default());
    let mut c = Client::connect(server.addr());
    c.send(&[get("/echo/good"), b"BAD\r\n\r\n".to_vec(), get("/echo/never")].concat());
    check!("first", c.response().text(), "good".to_string());
    let w = c.response();
    check!("then the refusal", (w.status, w.header("connection").map(str::to_string)), (400, Some("close".to_string())));
    check!("and nothing more", c.everything(), Vec::new());
}

#[test]
fn continue_is_sent_once_however_the_body_arrives() {
    let server = start(Config::default());
    let mut c = Client::connect(server.addr());
    for _ in 0..2 {
        c.send(b"POST /echo HTTP/1.1\r\nHost: t\r\nContent-Length: 4\r\nExpect: 100-continue\r\n\r\n");
        check!("interim", c.response().status, 100);
        for b in b"data" {
            c.send(&[*b]);
            std::thread::sleep(Duration::from_millis(10));
        }
        let w = c.response();
        check!("the next response is the final one", (w.status, w.text()), (200, "data".to_string()));
    }
}

#[test]
fn no_continue_when_the_body_came_with_the_head() {
    let server = start(Config::default());
    let mut c = Client::connect(server.addr());
    c.send(b"POST /echo HTTP/1.1\r\nHost: t\r\nContent-Length: 2\r\nExpect: 100-continue\r\n\r\nok");
    check!("final reply directly", c.response().status, 200);
}

#[test]
fn a_request_split_after_a_pipelined_one() {
    let server = start(Config::default());
    let mut c = Client::connect(server.addr());
    let second = get("/echo/second");
    c.send(&[get("/echo/first"), second[..10].to_vec()].concat());
    check!("first is answered without waiting for the rest", c.response().text(), "first".to_string());
    c.send(&second[10..]);
    check!("second", c.response().text(), "second".to_string());
}

#[test]
fn random_pipelines_split_anywhere() {
    let server = start(Config::default());
    let mut rng = anneal_prelude::Rng::new(81007);
    for _ in 0..30 {
        let count = 1 + rng.below(6);
        let mut bytes = Vec::new();
        let mut want = Vec::new();
        for _ in 0..count {
            let len = 1 + rng.below(30);
            let word = rng.string(len, "abcxyz019");
            if rng.bool() {
                bytes.extend(get(&format!("/echo/{word}")));
            } else {
                bytes.extend(format!("POST /echo HTTP/1.1\r\nHost: t\r\nContent-Length: {len}\r\n\r\n{word}").into_bytes());
            }
            want.push(word);
        }
        let mut c = Client::connect(server.addr());
        let mut at = 0;
        while at < bytes.len() {
            let n = (1 + rng.below(50)).min(bytes.len() - at);
            c.send(&bytes[at..at + n]);
            at += n;
        }
        let got: Vec<String> = (0..count).map(|_| c.response().text()).collect();
        check!(format!("{count} requests"), got, want);
    }
}
