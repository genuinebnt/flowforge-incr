use std::collections::VecDeque;
use std::io::{self, Read, Write};

/// One thing the client does.
#[derive(Clone)]
enum Step {
    Send(Vec<u8>),
    /// The client sends nothing more until the server's output contains this many replies (interim ones included).
    AwaitReplies(usize),
    Fail(io::ErrorKind),
}

/// A scripted client. It notices a server that waits for input while the client is waiting for the server.
struct Script {
    steps: VecDeque<Step>,
    out: Vec<u8>,
    flushed: usize,
    reads_after_end: usize,
}

impl Script {
    fn new(steps: Vec<Step>) -> Script {
        Script { steps: steps.into(), out: Vec::new(), flushed: 0, reads_after_end: 0 }
    }
    fn replies_seen(&self) -> usize {
        String::from_utf8_lossy(&self.out[..self.flushed]).matches("HTTP/1.1 ").count()
    }
    fn output(&self) -> String {
        String::from_utf8_lossy(&self.out).into_owned()
    }
    /// "200 keep-alive body" for each reply, "100" for permissions.
    fn replies(&self) -> Vec<String> {
        let output = self.output();
        let mut out = Vec::new();
        let mut rest = output.as_str();
        while !rest.is_empty() {
            let (head, after) = rest.split_once("\r\n\r\n").unwrap_or_else(|| panic!("incomplete reply: {rest:?}"));
            let status = head.split(' ').nth(1).expect("status");
            let length: usize = head.lines().find_map(|l| l.strip_prefix("Content-Length: ")).map_or(0, |v| v.parse().unwrap());
            let connection = head.lines().find_map(|l| l.strip_prefix("Connection: ")).map_or(String::new(), |v| format!(" {v}"));
            let body = &after[..length];
            out.push(format!("{status}{connection}{}{body}", if body.is_empty() { "" } else { " " }));
            rest = &after[length..];
        }
        out
    }
}

impl Read for Script {
    fn read(&mut self, buf: &mut [u8]) -> io::Result<usize> {
        loop {
            match self.steps.front_mut() {
                None => {
                    self.reads_after_end += 1;
                    assert!(self.reads_after_end < 5, "the server keeps reading after the end of the stream");
                    return Ok(0);
                }
                Some(Step::AwaitReplies(n)) => {
                    let n = *n;
                    assert!(self.replies_seen() >= n, "the server reads for more input, but the client is waiting for reply number {n}; flushed output so far: {:?}", String::from_utf8_lossy(&self.out[..self.flushed]));
                    self.steps.pop_front();
                }
                Some(Step::Fail(kind)) => {
                    let kind = *kind;
                    self.steps.pop_front();
                    return Err(kind.into());
                }
                Some(Step::Send(bytes)) => {
                    let n = bytes.len().min(buf.len());
                    buf[..n].copy_from_slice(&bytes[..n]);
                    bytes.drain(..n);
                    if bytes.is_empty() {
                        self.steps.pop_front();
                    }
                    return Ok(n);
                }
            }
        }
    }
}

impl Write for Script {
    fn write(&mut self, b: &[u8]) -> io::Result<usize> {
        // a few bytes at a time, as a socket may
        let n = b.len().min(11);
        self.out.extend_from_slice(&b[..n]);
        Ok(n)
    }
    fn flush(&mut self) -> io::Result<()> {
        self.flushed = self.out.len();
        Ok(())
    }
}

fn send(text: impl AsRef<[u8]>) -> Step {
    Step::Send(text.as_ref().to_vec())
}

fn get(path: &str) -> String {
    format!("GET {path} HTTP/1.1\r\nHost: h\r\n\r\n")
}

fn run(steps: Vec<Step>, max: usize) -> (Option<usize>, Vec<String>) {
    let mut script = Script::new(steps);
    let served = serve(&mut script, max, |r| format!("{}:{}", r.path, String::from_utf8_lossy(&r.body))).ok();
    (served, script.replies())
}

fn list(items: &[&str]) -> Vec<String> {
    items.iter().map(|s| s.to_string()).collect()
}
