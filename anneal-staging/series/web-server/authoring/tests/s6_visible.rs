fn app(gate: Gate) -> App {
    let mut r = Router::new();
    r.add("GET", "/hello", |_, _| Response::text(200, "hello"));
    r.add("GET", "/block", move |_, _| {
        gate.pass();
        Response::text(200, "released")
    });
    r.add("GET", "/boom", |_, _| panic!("handler bug"));
    App::new(r)
}

fn start(workers: usize, queue_cap: usize, gate: &Gate) -> Server {
    Server::start(Config { workers, queue_cap, ..Config::default() }, app(gate.clone())).expect("start")
}

fn ask(addr: std::net::SocketAddr, path: &str) -> Client {
    let mut c = Client::connect(addr);
    c.send(format!("GET {path} HTTP/1.1\r\nHost: t\r\nConnection: close\r\n\r\n").as_bytes());
    c
}

fn reply(c: Client) -> Wire {
    decode(&c.everything(), false)
}

#[test]
fn a_slow_request_does_not_delay_another() {
    let gate = Gate::default();
    let server = start(2, 4, &gate);
    let slow = ask(server.addr(), "/block");
    gate.wait_for(1);
    check!("served while the first is still inside", fetch(server.addr(), "/hello").status, 200);
    gate.open();
    check!("the slow one", reply(slow).text(), "released".to_string());
}

#[test]
fn every_worker_runs_at_once() {
    let gate = Gate::default();
    let server = start(3, 4, &gate);
    let all: Vec<Client> = (0..3).map(|_| ask(server.addr(), "/block")).collect();
    gate.wait_for(3);
    gate.open();
    for c in all {
        check!("released", reply(c).status, 200);
    }
}

#[test]
fn a_full_server_says_so() {
    let gate = Gate::default();
    let server = start(1, 1, &gate);
    let busy = ask(server.addr(), "/block");
    gate.wait_for(1);
    let waiting = ask(server.addr(), "/hello");
    let w = reply(ask(server.addr(), "/hello"));
    check!("the third", (w.status, w.header("retry-after"), w.header("connection")), (503, Some("1"), Some("close")));
    gate.open();
    check!("accepted work is done", (reply(busy).status, reply(waiting).status), (200, 200));
}

#[test]
fn after_the_rush_it_serves_again() {
    let gate = Gate::default();
    let server = start(1, 1, &gate);
    let busy = ask(server.addr(), "/block");
    gate.wait_for(1);
    let waiting = ask(server.addr(), "/hello");
    check!("full", reply(ask(server.addr(), "/hello")).status, 503);
    gate.open();
    drop((reply(busy), reply(waiting)));
    check!("free again", fetch(server.addr(), "/hello").status, 200);
}

#[test]
fn a_panic_does_not_cost_a_worker() {
    let gate = Gate::default();
    let server = start(1, 4, &gate);
    for _ in 0..3 {
        drop(ask(server.addr(), "/boom").everything());
    }
    check!("the only worker is alive", fetch(server.addr(), "/hello").status, 200);
}
