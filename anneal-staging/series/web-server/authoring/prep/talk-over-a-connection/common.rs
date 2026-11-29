use std::io::{BufRead, BufReader, Read, Write};
use std::net::{Shutdown, SocketAddr, TcpStream};
use std::time::Duration;

/// Only a broken server gets near it.
const PATIENCE: Duration = Duration::from_secs(3);

fn shout(max_line: usize) -> SocketAddr {
    start(max_line, |line| {
        assert!(line != "panic", "asked to panic");
        line.to_uppercase()
    })
    .expect("start")
}

struct Client {
    stream: BufReader<TcpStream>,
}

impl Client {
    fn connect(addr: SocketAddr) -> Client {
        let s = TcpStream::connect_timeout(&addr, PATIENCE).expect("connect");
        s.set_read_timeout(Some(PATIENCE)).unwrap();
        s.set_write_timeout(Some(PATIENCE)).unwrap();
        s.set_nodelay(true).unwrap();
        Client { stream: BufReader::new(s) }
    }
    fn send(&mut self, bytes: &[u8]) {
        self.stream.get_mut().write_all(bytes).expect("client write");
    }
    fn try_send(&mut self, bytes: &[u8]) {
        let _ = self.stream.get_mut().write_all(bytes);
    }
    fn line(&mut self) -> String {
        let mut line = String::new();
        self.stream.read_line(&mut line).unwrap_or_else(|e| panic!("no reply line: {e}"));
        line
    }
    /// Everything until the server closes; a reset or a timeout fails the test.
    fn rest(&mut self) -> String {
        let mut out = String::new();
        if let Err(e) = self.stream.read_to_string(&mut out) {
            panic!("the connection did not end cleanly: {e}; read so far {out:?}");
        }
        out
    }
    fn finish(&mut self) {
        let _ = self.stream.get_ref().shutdown(Shutdown::Write);
    }
}

/// Sends everything, ends this side and returns all the replies.
fn exchange(addr: SocketAddr, bytes: &[u8]) -> String {
    let mut c = Client::connect(addr);
    c.send(bytes);
    c.finish();
    c.rest()
}
