use std::io::{ErrorKind, Read, Write};
use std::sync::mpsc::{channel, Receiver};
use std::time::{Duration, Instant};

const PATIENCE: Duration = Duration::from_secs(3);

/// A thread that calls `pass` once, and reports when it gets through.
fn walker(gate: &Gate) -> Receiver<()> {
    let gate = gate.clone();
    let (done, through) = channel();
    std::thread::spawn(move || {
        gate.pass();
        let _ = done.send(());
    });
    through
}

/// One channel for many walkers.
fn walkers(gate: &Gate, count: usize) -> Receiver<()> {
    let (done, through) = channel();
    for _ in 0..count {
        let (gate, done) = (gate.clone(), done.clone());
        std::thread::spawn(move || {
            gate.pass();
            let _ = done.send(());
        });
    }
    through
}

fn count_through(rx: &Receiver<()>, expected: usize) -> usize {
    let mut got = 0;
    while got < expected && rx.recv_timeout(PATIENCE).is_ok() {
        got += 1;
    }
    // and no more than that
    while rx.recv_timeout(Duration::from_millis(100)).is_ok() {
        got += 1;
    }
    got
}

/// What one read into a buffer of `size` bytes gives.
fn read(script: &mut Script, size: usize) -> Result<Vec<u8>, ErrorKind> {
    let mut buf = vec![0u8; size];
    script.read(&mut buf).map(|n| buf[..n].to_vec()).map_err(|e| e.kind())
}

fn data(bytes: &str) -> Event {
    Event::Data(bytes.as_bytes().to_vec())
}
