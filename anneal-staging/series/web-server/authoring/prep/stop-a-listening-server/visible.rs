#[test]
fn it_answers() {
    let s = plain();
    let mut c = Client::connect(s.addr());
    check!("two lines", (c.ask("a"), c.ask("b")), ("A\n".to_string(), "B\n".to_string()));
}

#[test]
fn clients_are_served_at_the_same_time() {
    let s = plain();
    let mut first = Client::connect(s.addr());
    first.send(b"half a line");
    let mut second = Client::connect(s.addr());
    check!("second while first is quiet", second.ask("x"), "X\n".to_string());
}

#[test]
fn stop_with_no_clients() {
    check!("returns 0", stopping(plain()).recv_timeout(PATIENCE).ok(), Some(0));
}

#[test]
fn stop_closes_quiet_clients_and_counts_them() {
    let s = plain();
    let mut a = Client::connect(s.addr());
    let mut b = Client::connect(s.addr());
    a.ask("a");
    b.ask("b");
    check!("two connections", stopping(s).recv_timeout(PATIENCE).ok(), Some(2));
    check!("both closed", (a.rest(), b.rest()), (String::new(), String::new()));
}

#[test]
fn a_reply_in_progress_is_delivered() {
    let hold = Hold::default();
    let s = server(&hold, &Arc::new(()));
    let addr = s.addr();
    let mut c = Client::connect(addr);
    c.send(b"hold this\n");
    hold.wait_for(1);
    let done = stopping(s);
    wait_until_refused(addr);
    hold.open();
    check!("the reply", c.rest(), "HOLD THIS\n".to_string());
    check!("stop returns", done.recv_timeout(PATIENCE).is_ok(), true);
}
