fn send(response: Response, head_only: bool, keep_alive: bool) -> Vec<u8> {
    let mut out = Vec::new();
    let n = write_response(&mut out, response, head_only, keep_alive).expect("writing to a Vec");
    assert_eq!(n as usize, out.len(), "returned byte count");
    out
}

#[test]
fn a_text_response() {
    let w = decode(&send(Response::text(200, "hi"), false, true), false);
    check!("200 text", (w.status, w.text(), w.header("content-length"), w.header("connection")), (200, "hi".to_string(), Some("2"), Some("keep-alive")));
}

#[test]
fn the_status_line_has_the_reason() {
    let out = send(Response::new(404), false, false);
    check!("first line", String::from_utf8_lossy(&out).lines().next().map(str::to_string), Some("HTTP/1.1 404 Not Found".to_string()));
    check!("closing", decode(&out, false).header("connection").map(str::to_string), Some("close".to_string()));
}

#[test]
fn head_sends_the_length_but_no_body() {
    let w = decode(&send(Response::text(200, "hello"), true, true), true);
    check!("HEAD", (w.header("content-length"), w.body.len()), (Some("5"), 0));
}

#[test]
fn a_stream_is_sent_in_chunks() {
    let pieces = (0..3).map(|i| format!("line {i}\n").into_bytes());
    let w = decode(&send(Response::new(200).stream(pieces), false, true), false);
    check!("three pieces", (w.header("transfer-encoding"), w.header("content-length"), w.text()), (Some("chunked"), None, "line 0\nline 1\nline 2\n".to_string()));
}

#[test]
fn error_responses_carry_their_status() {
    check!("431", decode(&send(error_response(HttpError::HeaderTooLarge), false, false), false).status, 431);
}
