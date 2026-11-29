use std::sync::Arc;
use std::time::{Duration, Instant};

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
fn queued_connections_are_served_before_it_ends() {
    let gate = Gate::default();
    let server = start(Config { workers: 1, queue_cap: 4, ..Config::default() }, gate.clone(), Arc::new(()));
    let addr = server.addr();
    let mut busy = Client::connect(addr);
    busy.send(b"GET /block HTTP/1.1\r\nHost: t\r\n\r\n");
    gate.wait_for(1);
    let waiting: Vec<Client> = (0..3)
        .map(|_| {
            let mut c = Client::connect(addr);
            c.send(b"GET /hello HTTP/1.1\r\nHost: t\r\n\r\n");
            c
        })
        .collect();
    // a silent fourth fills the queue; the fifth is refused, which shows that those before it have been accepted
    let _silent = Client::connect(addr);
    check!("fifth connection", Client::connect(addr).response().status, 503);
    let finished = shut_down(server);
    wait_until_refused(addr);
    gate.open();
    check!("busy", busy.response().text(), "released".to_string());
    for (i, mut c) in waiting.into_iter().enumerate() {
        let w = c.response();
        check!(format!("queued {i}"), (w.text(), w.header("connection").map(str::to_string)), ("hello".to_string(), Some("close".to_string())));
    }
    check!("shutdown returns", finished.recv_timeout(Duration::from_secs(3)).is_ok(), true);
}

#[test]
fn it_does_not_return_while_a_request_is_still_inside() {
    let gate = Gate::default();
    let server = start(Config::default(), gate.clone(), Arc::new(()));
    let addr = server.addr();
    let mut c = Client::connect(addr);
    c.send(b"GET /block HTTP/1.1\r\nHost: t\r\n\r\n");
    gate.wait_for(1);
    let finished = shut_down(server);
    wait_until_refused(addr);
    check!("still waiting for the handler", finished.recv_timeout(Duration::from_millis(150)).is_err(), true);
    gate.open();
    check!("then returns", finished.recv_timeout(Duration::from_secs(3)).is_ok(), true);
    check!("with the reply delivered", c.response().status, 200);
}

#[test]
fn a_dripping_client_cannot_hold_it_open() {
    let config = Config { request_timeout: Duration::from_millis(400), idle_timeout: Duration::from_secs(60), ..Config::default() };
    let server = start(config, Gate::default(), Arc::new(()));
    let mut c = Client::connect(server.addr());
    c.send(b"GET /hello HTTP/1.1\r\n");
    let finished = shut_down(server);
    let mut returned = false;
    for _ in 0..100 {
        let _ = c.try_send(b"a");
        if finished.recv_timeout(Duration::from_millis(25)).is_ok() {
            returned = true;
            break;
        }
    }
    check!("returned while bytes were still arriving", returned, true);
}

#[test]
fn a_request_half_sent_when_shutdown_starts_can_still_finish() {
    let server = start(Config::default(), Gate::default(), Arc::new(()));
    let addr = server.addr();
    let mut c = Client::connect(addr);
    c.send(b"GET /hello HTTP/1.1\r\nHost: t\r\n\r\n");
    c.response();
    c.send(b"GET /hello HTTP/1.1\r\n");
    // give the server time to see the first part before it is told to stop
    std::thread::sleep(Duration::from_millis(100));
    let finished = shut_down(server);
    wait_until_refused(addr);
    c.send(b"Host: t\r\n\r\n");
    let w = c.response();
    check!("finished", (w.status, w.header("connection").map(str::to_string)), (200, Some("close".to_string())));
    check!("returns", finished.recv_timeout(Duration::from_secs(3)).is_ok(), true);
}

#[test]
fn many_idle_connections_and_waiting_ones() {
    let alive = Arc::new(());
    let server = start(Config { workers: 4, idle_timeout: Duration::from_secs(60), ..Config::default() }, Gate::default(), alive.clone());
    let clients: Vec<Client> = (0..9).map(|_| Client::connect(server.addr())).collect();
    check!("returns", shut_down(server).recv_timeout(Duration::from_secs(3)).is_ok(), true);
    check!("released", Arc::strong_count(&alive), 1);
    drop(clients);
}

#[test]
fn a_server_nobody_used() {
    for _ in 0..10 {
        let alive = Arc::new(());
        let server = start(Config { workers: 2, ..Config::default() }, Gate::default(), alive.clone());
        check!("returns", shut_down(server).recv_timeout(Duration::from_secs(3)).is_ok(), true);
        check!("released", Arc::strong_count(&alive), 1);
    }
}

#[test]
fn drop_waits_for_the_request_inside() {
    let gate = Gate::default();
    let alive = Arc::new(());
    let server = start(Config::default(), gate.clone(), alive.clone());
    let mut c = Client::connect(server.addr());
    c.send(b"GET /block HTTP/1.1\r\nHost: t\r\n\r\n");
    gate.wait_for(1);
    let (done, finished) = std::sync::mpsc::channel();
    std::thread::spawn(move || {
        drop(server);
        let _ = done.send(());
    });
    check!("drop is waiting", finished.recv_timeout(Duration::from_millis(150)).is_err(), true);
    gate.open();
    check!("drop returns", finished.recv_timeout(Duration::from_secs(3)).is_ok(), true);
    check!("reply", c.response().status, 200);
    check!("released", Arc::strong_count(&alive), 1);
}

#[test]
fn one_server_stopping_leaves_another_running() {
    let a = start(Config::default(), Gate::default(), Arc::new(()));
    let b = start(Config::default(), Gate::default(), Arc::new(()));
    check!("a stops", shut_down(a).recv_timeout(Duration::from_secs(3)).is_ok(), true);
    check!("b serves", fetch(b.addr(), "/hello").status, 200);
}
