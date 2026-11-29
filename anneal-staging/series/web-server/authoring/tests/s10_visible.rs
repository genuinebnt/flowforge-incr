use std::sync::Arc;
use std::time::{Duration, Instant};

/// A server whose handlers hold `alive`: once every server thread has ended and the server is gone, nothing else does.
fn start(config: Config, gate: Gate, alive: Arc<()>) -> Server {
    let mut r = Router::new();
    r.add("GET", "/hello", move |_, _| {
        let _held = &alive;
        Response::text(200, "hello")
    });
    r.add("GET", "/block", move |_, _| {
        gate.pass();
        Response::text(200, "released")
    });
    Server::start(config, App::new(r)).unwrap()
}

/// Runs `shutdown` elsewhere, so that a test can act while it is under way.
fn shut_down(server: Server) -> std::sync::mpsc::Receiver<()> {
    let (done, finished) = std::sync::mpsc::channel();
    std::thread::spawn(move || {
        server.shutdown();
        let _ = done.send(());
    });
    finished
}

fn wait_until_refused(addr: std::net::SocketAddr) {
    let deadline = Instant::now() + Duration::from_secs(3);
    while std::net::TcpStream::connect_timeout(&addr, Duration::from_millis(200)).is_ok() {
        assert!(Instant::now() < deadline, "new connections are still accepted after shutdown was called");
        std::thread::sleep(Duration::from_millis(5));
    }
}

#[test]
fn shutdown_returns_and_refuses_new_connections() {
    let server = start(Config::default(), Gate::default(), Arc::new(()));
    let addr = server.addr();
    check!("before", fetch(addr, "/hello").status, 200);
    check!("returns", shut_down(server).recv_timeout(Duration::from_secs(3)).is_ok(), true);
    wait_until_refused(addr);
}

#[test]
fn a_request_in_flight_is_finished_and_says_close() {
    let gate = Gate::default();
    let server = start(Config::default(), gate.clone(), Arc::new(()));
    let addr = server.addr();
    let mut c = Client::connect(addr);
    c.send(b"GET /block HTTP/1.1\r\nHost: t\r\n\r\n");
    gate.wait_for(1);
    let finished = shut_down(server);
    wait_until_refused(addr);
    gate.open();
    let w = c.response();
    check!("in flight", (w.text(), w.header("connection").map(str::to_string)), ("released".to_string(), Some("close".to_string())));
    check!("then closed", c.closed(), true);
    check!("shutdown returns", finished.recv_timeout(Duration::from_secs(3)).is_ok(), true);
}

#[test]
fn an_idle_connection_does_not_hold_it_up() {
    let server = start(Config { idle_timeout: Duration::from_secs(60), ..Config::default() }, Gate::default(), Arc::new(()));
    let mut c = Client::connect(server.addr());
    c.send(b"GET /hello HTTP/1.1\r\nHost: t\r\n\r\n");
    c.response();
    check!("returns promptly", shut_down(server).recv_timeout(Duration::from_secs(3)).is_ok(), true);
    check!("the idle client is closed", c.closed(), true);
}

#[test]
fn everything_the_server_held_is_released() {
    let alive = Arc::new(());
    let server = start(Config { idle_timeout: Duration::from_secs(60), ..Config::default() }, Gate::default(), alive.clone());
    let mut c = Client::connect(server.addr());
    c.send(b"GET /hello HTTP/1.1\r\nHost: t\r\n\r\n");
    c.response();
    check!("returns", shut_down(server).recv_timeout(Duration::from_secs(3)).is_ok(), true);
    check!("owners of the handlers' data", Arc::strong_count(&alive), 1);
}

#[test]
fn dropping_the_server_shuts_it_down() {
    let alive = Arc::new(());
    let server = start(Config::default(), Gate::default(), alive.clone());
    let addr = server.addr();
    drop(server);
    check!("released", Arc::strong_count(&alive), 1);
    wait_until_refused(addr);
}
