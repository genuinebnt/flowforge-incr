fn app() -> App {
    let mut r = Router::new();
    r.add("GET", "/hello", |_, _| Response::text(200, "hello"));
    r.add("POST", "/echo", |req, _| Response::new(200).bytes(req.body.clone()));
    r.add("GET", "/count", |_, _| Response::new(200).stream((0..3).map(|i| format!("{i};").into_bytes())));
    r.add("GET", "/boom", |_, _| panic!("handler bug"));
    App::new(r)
}

fn start() -> Server {
    Server::start(Config::default(), app()).expect("start")
}

#[test]
fn a_large_body_arrives_whole() {
    let server = start();
    let body: Vec<u8> = (0..60_000u32).map(|i| (i % 251) as u8).collect();
    let mut bytes = format!("POST /echo HTTP/1.1\r\nHost: t\r\nConnection: close\r\nContent-Length: {}\r\n\r\n", body.len()).into_bytes();
    bytes.extend_from_slice(&body);
    check!("60000 bytes there and back", exchange(server.addr(), &bytes).body == body, true);
}

#[test]
fn a_chunked_upload_sent_in_parts() {
    let server = start();
    let mut c = Client::connect(server.addr());
    for part in ["POST /echo HTTP/1.1\r\nHost: t\r\nConnection: close\r\nTransfer-Encoding: chunked\r\n\r\n", "5\r\nhel", "lo\r\n6\r\n world\r\n", "0\r\n\r\n"] {
        c.send(part.as_bytes());
    }
    check!("chunked", decode(&c.everything(), false).text(), "hello world".to_string());
}

#[test]
fn a_streamed_response() {
    let server = start();
    let w = fetch(server.addr(), "/count");
    check!("chunked reply", (w.header("transfer-encoding"), w.text()), (Some("chunked"), "0;1;2;".to_string()));
}

#[test]
fn an_http_1_0_client_gets_no_chunks() {
    let server = start();
    let w = exchange(server.addr(), b"GET /count HTTP/1.0\r\n\r\n");
    check!("HTTP/1.0 and a stream", (w.header("transfer-encoding"), w.header("content-length"), w.text()), (None, Some("6"), "0;1;2;".to_string()));
}

#[test]
fn the_error_reply_survives_unread_input() {
    let server = start();
    for _ in 0..5 {
        let mut c = Client::connect(server.addr());
        let mut bytes = b"GET / HTTP/1.1\r\nHost: t\r\nX-Big: ".to_vec();
        bytes.extend_from_slice(&[b'b'; 60_000]);
        bytes.extend_from_slice(b"\r\n\r\n");
        // the server may refuse long before all of this is read
        let _ = c.try_send(&bytes);
        check!("431 then a clean end", decode(&c.everything(), false).status, 431);
    }
}

#[test]
fn a_reply_survives_bytes_sent_after_the_request() {
    let server = start();
    for _ in 0..5 {
        let mut c = Client::connect(server.addr());
        let mut bytes = b"GET /hello HTTP/1.1\r\nHost: t\r\nConnection: close\r\n\r\n".to_vec();
        bytes.extend_from_slice(&[b'z'; 60_000]);
        let _ = c.try_send(&bytes);
        check!("200 then a clean end", decode(&c.everything(), false).status, 200);
    }
}

#[test]
fn a_client_that_leaves_early_does_not_stop_the_server() {
    let server = start();
    drop(Client::connect(server.addr()));
    let mut half = Client::connect(server.addr());
    half.send(b"GET /hel");
    drop(half);
    let mut quiet = Client::connect(server.addr());
    quiet.send(b"GET /hello HTTP/1.1\r\n");
    quiet.finish_sending();
    check!("an unfinished request gets no reply", quiet.everything(), Vec::new());
    check!("the next client", fetch(server.addr(), "/hello").status, 200);
}

#[test]
fn a_panicking_handler_does_not_stop_the_server() {
    let server = start();
    let mut c = Client::connect(server.addr());
    c.send(b"GET /boom HTTP/1.1\r\nHost: t\r\nConnection: close\r\n\r\n");
    drop(c.everything());
    check!("after the panic", fetch(server.addr(), "/hello").status, 200);
}

#[test]
#[allow(clippy::needless_update)]
fn the_configured_limits_are_used() {
    let config = Config { limits: Limits { max_body: 4, ..Limits::default() }, ..Config::default() };
    let server = Server::start(config, app()).unwrap();
    check!("body over the limit", exchange(server.addr(), b"POST /echo HTTP/1.1\r\nHost: t\r\nContent-Length: 5\r\n\r\nhello").status, 413);
}

#[test]
fn the_server_listens_on_loopback() {
    let server = start();
    check!("address", (server.addr().ip().is_loopback(), server.addr().port() != 0), (true, true));
}

#[test]
fn two_servers_run_side_by_side() {
    let (a, b) = (start(), start());
    check!("different ports", a.addr() != b.addr(), true);
    check!("both serve", (fetch(a.addr(), "/hello").status, fetch(b.addr(), "/nope").status), (200, 404));
}

#[test]
fn random_requests_split_at_random_points() {
    let server = start();
    let mut rng = anneal_prelude::Rng::new(81006);
    for _ in 0..40 {
        let len = rng.below(200);
        let body: Vec<u8> = rng.vec(len, 0, 255);
        let mut bytes = format!("POST /echo HTTP/1.1\r\nHost: t\r\nConnection: close\r\nContent-Length: {len}\r\n\r\n").into_bytes();
        bytes.extend_from_slice(&body);
        let mut c = Client::connect(server.addr());
        let mut at = 0;
        while at < bytes.len() {
            let n = (1 + rng.below(60)).min(bytes.len() - at);
            c.send(&bytes[at..at + n]);
            at += n;
        }
        check!(format!("{len} bytes in pieces"), decode(&c.everything(), false).body, body);
    }
}
