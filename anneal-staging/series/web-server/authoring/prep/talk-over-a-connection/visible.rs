#[test]
fn one_line() {
    check!("hello", exchange(shout(64), b"hello\n"), "HELLO\n".to_string());
}

#[test]
fn many_lines_in_one_write() {
    check!("three lines", exchange(shout(64), b"a\nb\r\nc\n"), "A\nB\nC\n".to_string());
}

#[test]
fn a_reply_comes_before_more_input_is_sent() {
    let mut c = Client::connect(shout(64));
    for word in ["one", "two"] {
        c.send(format!("{word}\n").as_bytes());
        check!(word, c.line(), format!("{}\n", word.to_uppercase()));
    }
}

#[test]
fn clients_are_served_in_turn() {
    let addr = shout(64);
    for i in 0..5 {
        check!(format!("client {i}"), exchange(addr, b"x\n"), "X\n".to_string());
    }
}

#[test]
fn a_line_that_is_too_long() {
    check!("9 bytes, limit 8", exchange(shout(8), b"123456789\n"), "ERR too long\n".to_string());
}
