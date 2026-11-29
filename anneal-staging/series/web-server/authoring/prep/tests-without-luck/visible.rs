#[test]
fn the_test_can_wait_for_an_arrival() {
    let gate = Gate::new();
    let through = walker(&gate);
    check!("one arrival", gate.wait_for_arrivals(1, PATIENCE), true);
    check!("not through yet", through.recv_timeout(Duration::from_millis(100)).is_err(), true);
    gate.open();
    check!("through after open", through.recv_timeout(PATIENCE).is_ok(), true);
}

#[test]
fn waiting_for_arrivals_gives_up() {
    check!("nobody comes", Gate::new().wait_for_arrivals(1, Duration::from_millis(50)), false);
}

#[test]
fn release_lets_exactly_that_many_through() {
    let gate = Gate::new();
    let through = walkers(&gate, 5);
    gate.wait_for_arrivals(5, PATIENCE);
    gate.release(2);
    check!("two of five", count_through(&through, 2), 2);
    gate.open();
    check!("the other three", count_through(&through, 3), 3);
}

#[test]
fn a_script_delivers_in_pieces() {
    let mut s = Script::new(vec![data("hello"), data("!")]);
    let got = (read(&mut s, 3), read(&mut s, 3), read(&mut s, 3), read(&mut s, 3));
    check!("reads of 3", got, (Ok(b"hel".to_vec()), Ok(b"lo".to_vec()), Ok(b"!".to_vec()), Ok(vec![])));
}

#[test]
fn quiet_and_interrupted() {
    let mut s = Script::new(vec![Event::Quiet, Event::Interrupt, data("a")]);
    let got = (read(&mut s, 9), read(&mut s, 9), read(&mut s, 9));
    check!("three reads", got, (Err(ErrorKind::WouldBlock), Err(ErrorKind::Interrupted), Ok(b"a".to_vec())));
}

#[test]
fn writes_are_collected() {
    let mut s = Script::new(vec![]);
    s.write_all(b"one ").unwrap();
    s.write_all(b"two").unwrap();
    check!("written", s.written().to_vec(), b"one two".to_vec());
}
