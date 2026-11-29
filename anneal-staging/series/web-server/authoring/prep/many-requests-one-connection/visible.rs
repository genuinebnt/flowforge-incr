#[test]
fn two_requests_one_after_the_other() {
    let got = run(vec![send(get("/a")), Step::AwaitReplies(1), send(get("/b")), Step::AwaitReplies(2)], 10);
    check!("a, wait, b", got, (Some(2), list(&["200 keep-alive /a:", "200 keep-alive /b:"])));
}

#[test]
fn two_requests_in_one_piece() {
    let got = run(vec![send(get("/a") + &get("/b")), Step::AwaitReplies(2)], 10);
    check!("pipelined", got, (Some(2), list(&["200 keep-alive /a:", "200 keep-alive /b:"])));
}

#[test]
fn close_ends_the_connection() {
    let first = "GET /a HTTP/1.1\r\nConnection: close\r\n\r\n";
    let got = run(vec![send(first.to_string() + &get("/b"))], 10);
    check!("close, then another", got, (Some(1), list(&["200 close /a:"])));
}

#[test]
fn the_limit_ends_it_too() {
    let got = run(vec![send(get("/1") + &get("/2") + &get("/3"))], 2);
    check!("limit 2", got, (Some(2), list(&["200 keep-alive /1:", "200 close /2:"])));
}

#[test]
fn permission_before_the_body() {
    let head = "POST /p HTTP/1.1\r\nExpect: 100-continue\r\nContent-Length: 2\r\n\r\n";
    let got = run(vec![send(head), Step::AwaitReplies(1), send("ok"), Step::AwaitReplies(2)], 10);
    check!("100 then 200", got, (Some(1), list(&["100", "200 keep-alive /p:ok"])));
}

#[test]
fn invalid_gets_400() {
    check!("junk", run(vec![send("junk\r\n\r\n")], 10), (Some(0), list(&["400 close bad request"])));
}
