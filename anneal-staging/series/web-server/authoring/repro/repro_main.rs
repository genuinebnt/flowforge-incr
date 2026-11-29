
fn say(name: &str, found: bool, detail: String) {
    println!("{} {name}: {detail}", if found { "REPRODUCED    " } else { "not reproduced" });
}

fn main() {
    let lim = test_cfg().limits;

    // 1. request line exactly at the limit, cut between its CR and LF
    let line = format!("GET /{} HTTP/1.1", "a".repeat(2048 - 14));
    let whole = format!("{line}\r\nHost: h\r\n\r\n");
    let cut = &whole.as_bytes()[..line.len() + 1];
    let (a, b) = (parse_request(whole.as_bytes(), &lim), parse_request(cut, &lim));
    say("1 request-line limit depends on the split", matches!(a, Parsed::Done(..)) && matches!(b, Parsed::Bad(_)), format!("line of {} bytes: whole is {}, prefix ending in CR is {:?}", line.len(), if matches!(a, Parsed::Done(..)) { "Done" } else { "not Done" }, b));

    // 2. chunk size line with a long extension
    let head = "POST / HTTP/1.1\r\nHost: h\r\nTransfer-Encoding: chunked\r\n\r\n";
    let whole = format!("{head}1;{}\r\nz\r\n0\r\n\r\n", "e".repeat(100));
    let a = parse_request(whole.as_bytes(), &lim);
    let b = parse_request(&whole.as_bytes()[..head.len() + 60], &lim);
    say("2 chunk-line cap depends on the split", matches!(a, Parsed::Done(..)) && matches!(b, Parsed::Bad(_)), format!("whole accepted: {}, prefix: {:?}", matches!(a, Parsed::Done(..)), b));

    // 3. trailers are unbounded
    let mut buf = format!("{head}0\r\n").into_bytes();
    while buf.len() < 4 * 1024 * 1024 {
        buf.extend_from_slice(b"T: 0123456789012345678901234567890123456789\r\n");
    }
    let r = parse_request(&buf, &lim);
    say("3 unbounded trailer section", matches!(r, Parsed::Incomplete { .. }), format!("{} bytes of trailers (body limit {}): {:?}", buf.len(), lim.max_body, matches!(r, Parsed::Incomplete { .. }).then_some("still Incomplete")));

    // 4. only the first Transfer-Encoding is read
    let r = parse_request(b"POST / HTTP/1.1\r\nHost: h\r\nTransfer-Encoding: chunked\r\nTransfer-Encoding: gzip\r\n\r\n0\r\n\r\n", &lim);
    say("4 second Transfer-Encoding ignored", matches!(r, Parsed::Done(..)), format!("accepted: {}", matches!(r, Parsed::Done(..))));

    // 5. percent decoding accepts a sign
    say("5 pct_decode accepts %+5", pct_decode("a%+5").is_some(), format!("pct_decode(\"a%+5\") = {:?}", pct_decode("a%+5")));

    // 6. histogram `le` is inclusive in Prometheus
    let m = Metrics::new();
    m.latency.record(100);
    let text = m.render();
    let l = text.lines().find(|l| l.contains("le=\"100\"")).unwrap_or("").to_string();
    say("6 le bucket misses a value equal to the bound", l.ends_with(" 0"), format!("after record(100): {l}"));

    // 7. quantile above 2^40
    let h = Histogram::new();
    h.record(1 << 50);
    h.record(u64::MAX);
    let q = h.quantile(0.5);
    say("7 quantile of values above 2^40 is below the value", q < (1u64 << 50), format!("p50 of [2^50, u64::MAX] = {q} (2^50 = {}); NB covers up to 2^40 as its comment says", 1u64 << 50));

    // servers
    let (base, public) = make_site();
    let (ctl, _slow) = new_ctl();

    // 8. Range on HEAD
    let srv = Server::start(test_cfg(), build_app(&public, ctl.clone())).unwrap();
    let mut c = Client::connect(srv.addr);
    let r = c.request("HEAD", "/static/big.bin", &[("Range", "bytes=0-9")], b"");
    say("8 Range honoured on HEAD", r.status == 206, format!("HEAD with Range -> {}", r.status));
    // 9. chunked reply to HTTP/1.0
    let mut c = Client::connect(srv.addr);
    c.send(b"GET /stream/2 HTTP/1.0\r\n\r\n");
    let mut raw = Vec::new();
    let _ = c.s.read_to_end(&mut raw);
    let text = String::from_utf8_lossy(&raw).into_owned();
    say("9 chunked reply to an HTTP/1.0 client", text.contains("Transfer-Encoding: chunked"), format!("{:?}", text));
    drop(c);
    srv.shutdown();

    // 10. dripping client never gets 408, and holds up shutdown
    let mut cfg = test_cfg();
    cfg.request_timeout = Duration::from_millis(300);
    cfg.idle_timeout = Duration::from_millis(300);
    let srv = Server::start(cfg, build_app(&public, ctl.clone())).unwrap();
    let mut c = Client::connect(srv.addr);
    c.send(b"GET /hello HTTP/1.1\r\nX: ");
    c.s.set_read_timeout(Some(Duration::from_millis(10))).unwrap();
    let began = Instant::now();
    let mut got = Vec::new();
    let stopper = {
        let (tx, rx) = mpsc::channel();
        let t = thread::spawn(move || {
            thread::sleep(Duration::from_millis(500));
            let r = srv.shutdown();
            let _ = tx.send(r.elapsed);
        });
        let mut finished = None;
        while began.elapsed() < Duration::from_secs(4) {
            let _ = c.s.write_all(b"a");
            let mut tmp = [0u8; 512];
            if let Ok(n) = c.s.read(&mut tmp) {
                if n > 0 {
                    got.extend_from_slice(&tmp[..n]);
                    break;
                }
            }
            if let Ok(d) = rx.try_recv() {
                finished = Some(d);
                break;
            }
        }
        (t, finished)
    };
    say("10a no 408 while bytes keep arriving", got.is_empty() && began.elapsed() >= Duration::from_secs(4), format!("after {:?} of one byte every ~10 ms (request_timeout 300 ms): {} response bytes", began.elapsed(), got.len()));
    say("10b shutdown blocked by the dripping client", stopper.1.is_none(), format!("shutdown() called at 500 ms had not returned after {:?}", began.elapsed()));
    drop(c);
    let _ = stopper.0.join();

    // 11. reject_503: a request that arrives after the refusal was written
    let (ctl2, _rx) = new_ctl();
    let mut cfg = test_cfg();
    cfg.workers = 1;
    cfg.queue_cap = 1;
    let srv = Server::start(cfg, build_app(&public, ctl2.clone())).unwrap();
    let mut busy = Client::connect(srv.addr);
    busy.send(b"GET /block HTTP/1.1\r\nHost: t\r\n\r\n");
    wait_until("worker busy", || ctl2.gate.entered.load(SeqCst) == 1);
    let queued = Client::connect(srv.addr);
    wait_until("queued", || srv.metrics().queued.load(SeqCst) == 1);
    let tries = 20;
    let mut lost = 0;
    let mut kinds = std::collections::BTreeMap::new();
    for _ in 0..tries {
        let mut c = Client::connect(srv.addr);
        thread::sleep(Duration::from_millis(20)); // the 503 has been written and the socket dropped
        let _ = c.s.write_all(b"GET /hello HTTP/1.1\r\nHost: t\r\n\r\n");
        thread::sleep(Duration::from_millis(20)); // the reset, if any, has come back
        let mut raw = Vec::new();
        match c.s.read_to_end(&mut raw) {
            Ok(_) if raw.starts_with(b"HTTP/1.1 503") => *kinds.entry("503 then clean end".to_string()).or_insert(0) += 1,
            other => {
                lost += 1;
                *kinds.entry(format!("{:?} with {} bytes", other.map_err(|e| e.kind()), raw.len())).or_insert(0) += 1;
            }
        }
    }
    say("11 refusal followed by a reset", lost > 0, format!("{lost}/{tries} late senders did not get a clean 503: {kinds:?}"));
    ctl2.gate.open();
    drop((busy, queued));
    srv.shutdown();
    let _ = fs::remove_dir_all(&base);

    println!("done");
    std::process::exit(0);
}
