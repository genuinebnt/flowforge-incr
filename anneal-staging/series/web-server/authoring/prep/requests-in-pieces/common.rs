fn message(verb: &str, name: &str, headers: &[(&str, &str)], body: &[u8]) -> Message {
    Message { verb: verb.into(), name: name.into(), headers: headers.iter().map(|(a, b)| (a.to_string(), b.to_string())).collect(), body: body.to_vec() }
}

fn show(bytes: &[u8]) -> String {
    format!("{:?}", String::from_utf8_lossy(&bytes[..bytes.len().min(300)]))
}
