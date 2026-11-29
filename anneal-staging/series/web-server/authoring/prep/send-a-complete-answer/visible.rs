#[test]
fn a_full_body() {
    let out = sent(reply(200, &[("X-A", "1")], Content::Full(b"hello".to_vec())), false);
    check!("200 with 5 bytes", out, "HTTP/1.1 200 Reason\r\nX-A: 1\r\nContent-Length: 5\r\n\r\nhello".to_string());
}

#[test]
fn pieces_are_sent_in_chunks() {
    let out = sent(reply(200, &[], pieces(vec![b"hello".to_vec(), b" world, again".to_vec()])), false);
    check!("two pieces", out, "HTTP/1.1 200 Reason\r\nTransfer-Encoding: chunked\r\n\r\n5\r\nhello\r\nd\r\n world, again\r\n0\r\n\r\n".to_string());
}

#[test]
fn head_only_sends_no_body() {
    let out = sent(reply(200, &[], Content::Full(b"hello".to_vec())), true);
    check!("head only", out, "HTTP/1.1 200 Reason\r\nContent-Length: 5\r\n\r\n".to_string());
}

#[test]
fn a_304_has_no_framing() {
    let out = sent(reply(304, &[("ETag", "x")], Content::Full(b"old".to_vec())), false);
    check!("304", out, "HTTP/1.1 304 Reason\r\nETag: x\r\n\r\n".to_string());
}

#[test]
fn a_line_break_in_a_value_is_refused() {
    let mut out = Vec::new();
    let got = send(&mut out, reply(200, &[("Location", "/a\r\nSet-Cookie: x=1")], Content::Full(Vec::new())), false).map_err(|e| e.kind());
    check!("CRLF in a header value", (got, out.len()), (Err(io::ErrorKind::InvalidInput), 0));
}
