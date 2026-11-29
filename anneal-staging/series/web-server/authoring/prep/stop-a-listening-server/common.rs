use std::io::{BufRead, BufReader, Read, Write};
use std::net::{SocketAddr, TcpStream};
use std::sync::mpsc::{channel, Receiver};
use std::sync::{Arc, Condvar, Mutex};
use std::time::{Duration, Instant};

const PATIENCE: Duration = Duration::from_secs(3);

#[derive(Clone, Default)]
struct Hold(Arc<(Mutex<(bool, usize)>, Condvar)>);

impl Hold {
    fn pass(&self) {
        let (lock, cv) = &*self.0;
        let mut s = lock.lock().unwrap();
        s.1 += 1;
        cv.notify_all();
        let _ = cv.wait_timeout_while(s, PATIENCE, |s| !s.0).unwrap();
    }
    fn open(&self) {
        let (lock, cv) = &*self.0;
        lock.lock().unwrap().0 = true;
        cv.notify_all();
    }
    fn wait_for(&self, n: usize) {
        let (lock, cv) = &*self.0;
        let s = lock.lock().unwrap();
        let (s, _) = cv.wait_timeout_while(s, PATIENCE, |s| s.1 < n).unwrap();
        assert!(s.1 >= n, "only {} of {n} lines reached `answer`", s.1);
    }
}

/// Upper-cases each line; a line starting `hold` waits for the test. `alive` is owned by `answer`.
fn server(hold: &Hold, alive: &Arc<()>) -> Server {
    let (hold, alive) = (hold.clone(), alive.clone());
    Server::start(move |line| {
        let _owned = &alive;
        assert!(line != "panic", "asked to panic");
        if line.starts_with("hold") {
            hold.pass();
        }
        line.to_uppercase()
    })
    .expect("start")
}

fn plain() -> Server {
    server(&Hold::default(), &Arc::new(()))
}

struct Client(BufReader<TcpStream>);

impl Client {
    fn connect(addr: SocketAddr) -> Client {
        let s = TcpStream::connect_timeout(&addr, PATIENCE).expect("connect");
        s.set_read_timeout(Some(PATIENCE)).unwrap();
        s.set_write_timeout(Some(PATIENCE)).unwrap();
        s.set_nodelay(true).unwrap();
        Client(BufReader::new(s))
    }
    fn send(&mut self, bytes: &[u8]) {
        self.0.get_mut().write_all(bytes).expect("client write");
    }
    fn try_send(&mut self, bytes: &[u8]) {
        let _ = self.0.get_mut().write_all(bytes);
    }
    fn line(&mut self) -> String {
        let mut line = String::new();
        self.0.read_line(&mut line).unwrap_or_else(|e| panic!("no reply: {e}"));
        line
    }
    fn ask(&mut self, text: &str) -> String {
        self.send(format!("{text}\n").as_bytes());
        self.line()
    }
    fn rest(&mut self) -> String {
        let mut out = String::new();
        if let Err(e) = self.0.read_to_string(&mut out) {
            panic!("the connection did not end cleanly: {e}");
        }
        out
    }
}

/// Runs `stop` on another thread, so that the test can go on while it works.
fn stopping(server: Server) -> Receiver<usize> {
    let (done, result) = channel();
    std::thread::spawn(move || {
        let _ = done.send(server.stop());
    });
    result
}

fn wait_until_refused(addr: SocketAddr) {
    // shorter than a held line waits, so a server that refuses only after its replies are done is caught
    let deadline = Instant::now() + Duration::from_secs(2);
    while TcpStream::connect_timeout(&addr, Duration::from_millis(200)).is_ok() {
        assert!(Instant::now() < deadline, "connections are still accepted");
        std::thread::sleep(Duration::from_millis(5));
    }
}
