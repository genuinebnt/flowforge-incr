#[test]
fn a_simple_get() {
    let r = whole(b"GET /hello HTTP/1.1\r\nHost: example\r\n\r\n");
    check!("GET /hello", (r.method.as_str(), r.path.as_str(), r.query.as_str(), r.minor, r.body.len()), ("GET", "/hello", "", 1, 0));
}

#[test]
fn headers_are_lower_cased_and_trimmed() {
    let r = whole(b"GET / HTTP/1.1\r\nHost:  a.example \r\nX-Tag:\tone\r\n\r\n");
    check!("two headers", r.headers.clone(), vec![("host".to_string(), "a.example".to_string()), ("x-tag".to_string(), "one".to_string())]);
    check!("lookup in any case", (r.header("X-TAG"), r.header("x-tag"), r.header("missing")), (Some("one"), Some("one"), None));
}

#[test]
fn the_query_is_split_off_at_the_first_question_mark() {
    let r = whole(b"GET /find?q=a?b&x=1 HTTP/1.1\r\nHost: h\r\n\r\n");
    check!("/find?q=a?b&x=1", (r.path.as_str(), r.query.as_str()), ("/find", "q=a?b&x=1"));
}

#[test]
fn a_body_of_the_announced_length() {
    let r = whole(b"POST /up HTTP/1.1\r\nHost: h\r\nContent-Length: 5\r\n\r\nhello");
    check!("POST with 5 bytes", r.body, b"hello".to_vec());
}

#[test]
fn a_request_line_without_a_version_is_bad() {
    bad(400, b"GET /\r\nHost: h\r\n\r\n");
}

#[test]
fn http_1_1_needs_a_host() {
    bad(400, b"GET / HTTP/1.1\r\n\r\n");
}
