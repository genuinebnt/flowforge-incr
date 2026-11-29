fn app(gate: Gate) -> App {
    let mut r = Router::new();
    r.add("GET", "/hello", |_, _| Response::text(200, "hello"));
    r.add("GET", "/echo/:word", |_, p| Response::text(200, p.get("word").unwrap_or("").to_string()));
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
fn exactly_the_queue_waits_and_the_rest_are_refused() {
    let gate = Gate::default();
    let server = start(2, 3, &gate);
    let mut busy = Vec::new();
    for n in 1..=2 {
        busy.push(ask(server.addr(), "/block"));
        gate.wait_for(n);
    }
    let waiting: Vec<Client> = (0..3).map(|i| ask(server.addr(), &format!("/echo/w{i}"))).collect();
    for i in 0..4 {
        check!(format!("extra {i}"), reply(ask(server.addr(), "/hello")).status, 503);
    }
    gate.open();
    for c in busy {
        check!("busy", reply(c).status, 200);
    }
    for (i, c) in waiting.into_iter().enumerate() {
        check!(format!("waiting {i}"), reply(c).text(), format!("w{i}"));
    }
}

#[test]
fn a_refused_client_that_had_already_sent_still_reads_the_whole_reply() {
    let gate = Gate::default();
    let server = start(1, 1, &gate);
    let busy = ask(server.addr(), "/block");
    gate.wait_for(1);
    let waiting = ask(server.addr(), "/hello");
    for _ in 0..8 {
        let mut c = Client::connect(server.addr());
        let mut bytes = b"GET /hello HTTP/1.1\r\nHost: t\r\nX: ".to_vec();
        bytes.extend_from_slice(&[b'y'; 30_000]);
        let _ = c.try_send(&bytes);
        check!("503 then a clean end", reply(c).status, 503);
    }
    gate.open();
    drop((reply(busy), reply(waiting)));
}

#[test]
fn a_refused_client_that_sends_late_still_reads_the_reply() {
    let gate = Gate::default();
    let server = start(1, 1, &gate);
    let busy = ask(server.addr(), "/block");
    gate.wait_for(1);
    let waiting = ask(server.addr(), "/hello");
    for _ in 0..5 {
        let mut c = Client::connect(server.addr());
        // wait until the refusal is on its way, then send the request anyway
        c.reader.fill().expect("the first bytes of the refusal");
        let _ = c.try_send(b"GET /hello HTTP/1.1\r\nHost: t\r\n\r\n");
        let _ = c.try_send(b"more");
        check!("503 then a clean end", reply(c).status, 503);
    }
    gate.open();
    drop((reply(busy), reply(waiting)));
}

#[test]
fn silent_refused_clients_do_not_stop_others_being_answered() {
    let gate = Gate::default();
    let server = start(1, 1, &gate);
    let busy = ask(server.addr(), "/block");
    gate.wait_for(1);
    let waiting = ask(server.addr(), "/hello");
    // these never send and never close
    let mut silent: Vec<Client> = (0..6).map(|_| Client::connect(server.addr())).collect();
    for c in &mut silent {
        check!("each is told", c.response().status, 503);
    }
    gate.open();
    drop((reply(busy), reply(waiting)));
    check!("and the server still serves", fetch(server.addr(), "/hello").status, 200);
}

#[test]
fn many_panics_leave_every_worker() {
    let gate = Gate::default();
    let server = start(3, 16, &gate);
    for _ in 0..12 {
        drop(ask(server.addr(), "/boom").everything());
    }
    let all: Vec<Client> = (0..3).map(|_| ask(server.addr(), "/block")).collect();
    gate.wait_for(3);
    gate.open();
    for c in all {
        check!("released", reply(c).status, 200);
    }
}

#[test]
fn many_clients_each_get_their_own_answer() {
    let gate = Gate::default();
    let server = start(4, 64, &gate);
    let addr = server.addr();
    let threads: Vec<_> = (0..8)
        .map(|t| std::thread::spawn(move || (0..30).all(|i| fetch(addr, &format!("/echo/{t}x{i}")).text() == format!("{t}x{i}"))))
        .collect();
    for (t, h) in threads.into_iter().enumerate() {
        check!(format!("client thread {t}"), h.join().unwrap(), true);
    }
}

#[test]
fn the_error_reply_still_survives_unread_input() {
    let gate = Gate::default();
    let server = start(2, 4, &gate);
    let mut c = Client::connect(server.addr());
    let mut bytes = b"GET / HTTP/1.1\r\nHost: t\r\nX-Big: ".to_vec();
    bytes.extend_from_slice(&[b'b'; 60_000]);
    let _ = c.try_send(&bytes);
    check!("431", reply(c).status, 431);
}

#[test]
fn queued_connections_are_served_even_when_one_before_them_panics() {
    let gate = Gate::default();
    let server = start(1, 8, &gate);
    let busy = ask(server.addr(), "/block");
    gate.wait_for(1);
    let boom = ask(server.addr(), "/boom");
    let after: Vec<Client> = (0..3).map(|i| ask(server.addr(), &format!("/echo/{i}"))).collect();
    gate.open();
    drop((reply(busy), boom.everything()));
    for (i, c) in after.into_iter().enumerate() {
        check!(format!("after the panic {i}"), reply(c).text(), i.to_string());
    }
}

#[test]
fn one_worker_and_a_deep_queue() {
    let gate = Gate::default();
    gate.open();
    let server = start(1, 32, &gate);
    let all: Vec<Client> = (0..20).map(|i| ask(server.addr(), &format!("/echo/{i}"))).collect();
    for (i, c) in all.into_iter().enumerate() {
        check!(format!("{i}"), reply(c).text(), i.to_string());
    }
}
