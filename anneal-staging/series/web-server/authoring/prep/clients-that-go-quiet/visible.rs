#[test]
fn lines_are_answered() {
    let r = run(vec![at(50, "one\ntwo\n"), close(80)], 1000, 1000);
    check!("two lines then goodbye", (r.output.as_str(), r.ending), ("ok one\nok two\n", Ending::ClientLeft));
}

#[test]
fn a_silent_client_is_idle() {
    let r = run(vec![], 500, 2000);
    check!("nothing sent", (r.ending, r.output.as_str()), (Ending::Idle, ""));
    on_time(&r, 500);
}

#[test]
fn a_half_line_followed_by_silence_is_too_slow() {
    let r = run(vec![at(100, "hal")], 5000, 700);
    check!("half a line", (r.ending, r.output.as_str()), (Ending::TooSlow, "err too slow\n"));
    on_time(&r, 800);
}

#[test]
fn a_dripping_client_is_too_slow() {
    let r = run(drip(0, 50, 1000), 300, 1000);
    check!("a byte every 50 ms", r.ending, Ending::TooSlow);
    on_time(&r, 1000);
}

#[test]
fn the_answer_comes_at_once() {
    let r = run(vec![at(200, "now\n")], 1000, 1000);
    check!("when the reply was sent", r.sent.first().cloned(), Some((200, "ok now\n".to_string())));
}
