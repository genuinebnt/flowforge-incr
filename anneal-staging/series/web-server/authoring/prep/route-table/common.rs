fn table(routes: &[(&str, &str)]) -> Table<String> {
    let mut t = Table::new();
    for (i, (method, pattern)) in routes.iter().enumerate() {
        t.add(method, pattern, format!("{i}"));
    }
    t
}

/// "2 id=7" for route number 2, "405 GET,PUT", or "404".
fn ask(t: &Table<String>, method: &str, path: &str, names: &[&str]) -> String {
    match t.find(method, path) {
        Found::Route(value, params) => {
            let mut out = value.clone();
            for n in names {
                if let Some(v) = params.get(n) {
                    out.push_str(&format!(" {n}={v}"));
                }
            }
            out
        }
        Found::WrongMethod(allowed) => format!("405 {}", allowed.join(",")),
        Found::Nothing => "404".to_string(),
    }
}
