const SMALL: Limits = Limits { max_line: 30, max_head: 120, max_headers: 3, max_body: 100 };
const WIDE: Limits = Limits { max_line: 2000, max_head: 8000, max_headers: 50, max_body: 10_000 };

fn show(bytes: &[u8]) -> String {
    format!("{:?}", String::from_utf8_lossy(&bytes[..bytes.len().min(200)]))
}

fn status(bytes: &[u8], limits: &Limits) -> Option<u16> {
    check_head(bytes, limits).err().map(Refusal::status)
}

fn accepted(bytes: &[u8], limits: &Limits) -> Head {
    match check_head(bytes, limits) {
        Ok(Some(head)) => head,
        other => panic!("expected {} to be accepted, got {other:?}", show(bytes)),
    }
}

/// Every strict prefix waits; the whole is accepted.
fn waits_then_accepts(bytes: &[u8], limits: &Limits) {
    for cut in 0..bytes.len() {
        check!(format!("first {cut} bytes of {}", show(bytes)), check_head(&bytes[..cut], limits), Ok(None));
    }
    accepted(bytes, limits);
}
