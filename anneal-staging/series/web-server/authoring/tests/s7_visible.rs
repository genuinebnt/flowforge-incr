use std::time::Duration;

fn app() -> App {
    let mut r = Router::new();
    r.add("GET", "/echo/:word", |_, p| Response::text(200, p.get("word").unwrap_or("").to_string()));
    r.add("POST", "/echo", |req, _| Response::new(200).bytes(req.body.clone()));
    App::new(r)
}

fn start(config: Config) -> Server {
    Server::start(config, app()).expect("start")
}

fn get(path: &str) -> Vec<u8> {
    format!("GET {path} HTTP/1.1\r\nHost: t\r\n\r\n").into_bytes()
}

#[test]
fn several_requests_on_one_connection() {
    let server = start(Config::default());
    let mut c = Client::connect(server.addr());
    for i in 0..5 {
        c.send(&get(&format!("/echo/{i}")));
        let w = c.response();
        check!(format!("request {i}"), (w.text(), w.header("connection").map(str::to_string)), (i.to_string(), Some("keep-alive".to_string())));
    }
}

#[test]
fn pipelined_requests_are_answered_in_order() {
    let server = start(Config::default());
    let mut c = Client::connect(server.addr());
    c.send(&[get("/echo/one"), get("/echo/two"), get("/echo/three")].concat());
    let got: Vec<String> = (0..3).map(|_| c.response().text()).collect();
    check!("three in one write", got, vec!["one".to_string(), "two".to_string(), "three".to_string()]);
}

#[test]
fn connection_close_is_honoured() {
    let server = start(Config::default());
    let mut c = Client::connect(server.addr());
    c.send(b"GET /echo/bye HTTP/1.1\r\nHost: t\r\nConnection: Close\r\n\r\n");
    check!("says close", c.response().header("connection").map(str::to_string), Some("close".to_string()));
    check!("and closes", c.closed(), true);
}

#[test]
fn an_idle_connection_is_closed_quietly() {
    let server = start(Config { idle_timeout: Duration::from_millis(250), ..Config::default() });
    let mut c = Client::connect(server.addr());
    c.send(&get("/echo/x"));
    check!("served", c.response().status, 200);
    check!("closed without another response", c.closed(), true);
}

#[test]
fn half_a_request_times_out_with_408() {
    let server = start(Config { request_timeout: Duration::from_millis(250), ..Config::default() });
    let mut c = Client::connect(server.addr());
    c.send(b"GET /echo/x HTTP/1.1\r\nX-Slow: ");
    check!("408", c.response().status, 408);
    check!("then closed", c.closed(), true);
}

#[test]
fn continue_is_sent_before_the_body() {
    let server = start(Config::default());
    let mut c = Client::connect(server.addr());
    c.send(b"POST /echo HTTP/1.1\r\nHost: t\r\nContent-Length: 5\r\nExpect: 100-continue\r\n\r\n");
    check!("interim reply", c.response().status, 100);
    c.send(b"hello");
    check!("final reply", c.response().text(), "hello".to_string());
}
