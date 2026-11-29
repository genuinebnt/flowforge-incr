use std::sync::{Arc, Mutex};

fn call(path: &str) -> Call {
    Call { path: path.into(), notes: Vec::new() }
}

fn answer(status: u16, body: impl Into<String>) -> Answer {
    Answer { status, body: body.into() }
}

/// Echoes the path and notes; `/boom` panics with a formatted message, `/lit` with a literal, `/odd` with a number.
fn handler(c: &Call) -> Answer {
    match c.path.as_str() {
        "/boom" => panic!("secret {}", 4000 + 242),
        "/lit" => panic!("secret literal"),
        "/odd" => std::panic::panic_any(7u64),
        _ => answer(200, format!("{} [{}]", c.path, c.notes.join(","))),
    }
}

#[derive(Clone, Default)]
struct Log(Arc<Mutex<Vec<String>>>);

impl Log {
    fn add(&self, line: impl Into<String>) {
        self.0.lock().unwrap().push(line.into());
    }
    fn lines(&self) -> Vec<String> {
        self.0.lock().unwrap().clone()
    }
    fn step(&self, name: &'static str) -> impl Fn(&Call, Next<'_>) -> Answer + Send + Sync + 'static {
        let log = self.clone();
        move |c, next| {
            log.add(format!("{name}>"));
            let mut inner = c.clone();
            inner.notes.push(name.to_string());
            let out = next(&inner);
            log.add(format!("<{name} {}", out.status));
            answer(out.status, format!("{} +{name}", out.body))
        }
    }
    fn shield(&self) -> impl Fn(&Call, Next<'_>) -> Answer + Send + Sync + 'static {
        let log = self.clone();
        shield(move |message| log.add(format!("panic: {message}")))
    }
}
