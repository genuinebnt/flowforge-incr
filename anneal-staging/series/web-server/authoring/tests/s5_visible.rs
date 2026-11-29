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
fn serves_a_request() {
    let server = start();
    let w = fetch(server.addr(), "/hello");
    check!("GET /hello", (w.status, w.text(), w.header("connection")), (200, "hello".to_string(), Some("close")));
}

#[test]
fn serves_one_client_after_another() {
    let server = start();
    for _ in 0..5 {
        check!("again", fetch(server.addr(), "/hello").status, 200);
    }
}

#[test]
fn a_request_that_arrives_in_pieces() {
    let server = start();
    let mut c = Client::connect(server.addr());
    for byte in b"GET /hello HTTP/1.1\r\nHost: t\r\nConnection: close\r\n\r\n" {
        c.send(&[*byte]);
    }
    check!("one byte per write", decode(&c.everything(), false).text(), "hello".to_string());
}

#[test]
fn a_bad_request_gets_its_status() {
    let server = start();
    check!("garbage", exchange(server.addr(), b"BOGUS\r\n\r\n").status, 400);
}

#[test]
fn head_has_no_body() {
    let server = start();
    let mut c = Client::connect(server.addr());
    c.send(b"HEAD /hello HTTP/1.1\r\nHost: t\r\nConnection: close\r\n\r\n");
    let w = decode(&c.everything(), true);
    check!("HEAD /hello", (w.status, w.header("content-length")), (200, Some("5")));
}
