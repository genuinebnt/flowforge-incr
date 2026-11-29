#[test]
fn stop_waits_for_every_reply_in_progress() {
    let hold = Hold::default();
    let alive = Arc::new(());
    let s = server(&hold, &alive);
    let addr = s.addr();
    let mut clients: Vec<Client> = (0..3).map(|i| {
        let mut c = Client::connect(addr);
        c.send(format!("hold {i}\n").as_bytes());
        c
    }).collect();
    hold.wait_for(3);
    let done = stopping(s);
    wait_until_refused(addr);
    check!("not back while lines are being answered", done.recv_timeout(Duration::from_millis(150)).is_err(), true);
    hold.open();
    for (i, c) in clients.iter_mut().enumerate() {
        check!(format!("client {i}"), c.rest(), format!("HOLD {i}\n"));
    }
    check!("then back", done.recv_timeout(PATIENCE).is_ok(), true);
    check!("answer released", Arc::strong_count(&alive), 1);
}

#[test]
fn answer_is_released_when_stop_returns() {
    for _ in 0..5 {
        let alive = Arc::new(());
        let s = server(&Hold::default(), &alive);
        let mut clients: Vec<Client> = (0..6).map(|_| Client::connect(s.addr())).collect();
        for c in &mut clients {
            c.ask("x");
        }
        check!("returns", stopping(s).recv_timeout(PATIENCE).is_ok(), true);
        check!("owners of what answer holds", Arc::strong_count(&alive), 1);
    }
}

#[test]
fn a_half_line_does_not_hold_it_up_and_is_not_answered() {
    let s = plain();
    let mut c = Client::connect(s.addr());
    c.ask("whole");
    c.send(b"half");
    check!("returns", stopping(s).recv_timeout(PATIENCE).is_ok(), true);
    check!("nothing more", c.rest(), String::new());
}

#[test]
fn a_client_that_never_stops_dripping() {
    let s = plain();
    let mut c = Client::connect(s.addr());
    c.ask("first");
    let done = stopping(s);
    let mut returned = false;
    for _ in 0..120 {
        c.try_send(b"a");
        if done.recv_timeout(Duration::from_millis(10)).is_ok() {
            returned = true;
            break;
        }
    }
    check!("returned while bytes kept coming", returned, true);
}

#[test]
fn drop_stops_it_too() {
    let hold = Hold::default();
    let alive = Arc::new(());
    let s = server(&hold, &alive);
    let addr = s.addr();
    let mut c = Client::connect(addr);
    c.send(b"hold\n");
    hold.wait_for(1);
    let (done, dropped) = channel();
    std::thread::spawn(move || {
        drop(s);
        let _ = done.send(());
    });
    check!("drop waits", dropped.recv_timeout(Duration::from_millis(150)).is_err(), true);
    hold.open();
    check!("drop returns", dropped.recv_timeout(PATIENCE).is_ok(), true);
    check!("reply", c.rest(), "HOLD\n".to_string());
    check!("released", Arc::strong_count(&alive), 1);
    wait_until_refused(addr);
}

#[test]
fn clients_that_left_are_counted_and_do_no_harm() {
    let s = plain();
    for i in 0..10 {
        let mut c = Client::connect(s.addr());
        check!(format!("client {i}"), c.ask("x"), "X\n".to_string());
    }
    check!("ten", stopping(s).recv_timeout(PATIENCE).ok(), Some(10));
}

#[test]
fn a_panic_costs_only_its_connection() {
    let alive = Arc::new(());
    let s = server(&Hold::default(), &alive);
    let mut other = Client::connect(s.addr());
    other.ask("before");
    let mut bad = Client::connect(s.addr());
    bad.send(b"panic\n");
    let mut out = Vec::new();
    let _ = bad.0.read_to_end(&mut out);
    check!("the other goes on", other.ask("after"), "AFTER\n".to_string());
    check!("new clients too", Client::connect(s.addr()).ask("new"), "NEW\n".to_string());
    check!("stop", stopping(s).recv_timeout(PATIENCE).ok(), Some(3));
    check!("released", Arc::strong_count(&alive), 1);
}

#[test]
fn many_stops_in_a_row() {
    for round in 0..30 {
        let s = plain();
        let mut c = Client::connect(s.addr());
        check!(format!("round {round}"), c.ask("r"), "R\n".to_string());
        check!(format!("round {round} stops"), stopping(s).recv_timeout(PATIENCE).ok(), Some(1));
    }
}

#[test]
fn one_server_stopping_leaves_another() {
    let (a, b) = (plain(), plain());
    let mut c = Client::connect(b.addr());
    check!("a stops", stopping(a).recv_timeout(PATIENCE).ok(), Some(0));
    check!("b answers", c.ask("b"), "B\n".to_string());
}
