#[test]
fn no_steps() {
    check!("/a", Pipeline::new(handler).run(&call("/a")), answer(200, "/a []"));
}

#[test]
fn the_first_step_is_outermost() {
    let log = Log::default();
    let p = Pipeline::new(handler).wrap(log.step("a")).wrap(log.step("b"));
    let out = p.run(&call("/x"));
    check!("answer", out, answer(200, "/x [a,b] +b +a"));
    check!("order", log.lines(), ["a>", "b>", "<b 200", "<a 200"].map(String::from).to_vec());
}

#[test]
fn a_step_may_answer_itself() {
    let p = Pipeline::new(handler).wrap(|c: &Call, next: Next<'_>| if c.path == "/private" { answer(403, "no") } else { next(c) });
    check!("blocked and not", (p.run(&call("/private")).status, p.run(&call("/open")).status), (403, 200));
}

#[test]
fn the_shield_turns_a_panic_into_500() {
    let log = Log::default();
    let p = Pipeline::new(handler).wrap(log.shield());
    check!("/boom", p.run(&call("/boom")), answer(500, "internal error"));
    check!("reported", log.lines(), vec!["panic: secret 4242".to_string()]);
}

#[test]
fn it_works_after_a_panic() {
    let p = Pipeline::new(handler).wrap(Log::default().shield());
    p.run(&call("/boom"));
    check!("afterwards", p.run(&call("/fine")).status, 200);
}
