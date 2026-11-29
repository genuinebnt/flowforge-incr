use std::sync::{Arc, Condvar, Mutex};
use std::time::{Duration, Instant};

/// Items wait here inside the handler until the test lets them go.
/// The flag, and the items that have arrived.
type Held = (Mutex<(bool, Vec<u32>)>, Condvar);

#[derive(Clone, Default)]
struct Hold(Arc<Held>);

impl Hold {
    fn enter(&self, item: u32) {
        let (lock, cv) = &*self.0;
        let mut s = lock.lock().unwrap();
        s.1.push(item);
        cv.notify_all();
        let _ = cv.wait_timeout_while(s, Duration::from_secs(4), |s| !s.0).unwrap();
    }
    fn open(&self) {
        let (lock, cv) = &*self.0;
        lock.lock().unwrap().0 = true;
        cv.notify_all();
    }
    /// Waits until `n` items are inside the handler (or have been), and returns them.
    fn wait_for(&self, n: usize) -> Vec<u32> {
        let (lock, cv) = &*self.0;
        let s = lock.lock().unwrap();
        let (s, _) = cv.wait_timeout_while(s, Duration::from_secs(3), |s| s.1.len() < n).unwrap();
        assert!(s.1.len() >= n, "only {} of {n} items reached a worker", s.1.len());
        s.1.clone()
    }
    fn service(&self, workers: usize, room: usize) -> Service<u32> {
        let hold = self.clone();
        Service::start(workers, room, move |item| hold.enter(item))
    }
}

/// Runs `f` on another thread; `None` if it has not finished within three seconds.
fn within<T: Send + 'static>(f: impl FnOnce() -> T + Send + 'static) -> Option<T> {
    let (tx, rx) = std::sync::mpsc::channel();
    std::thread::spawn(move || {
        let _ = tx.send(f());
    });
    rx.recv_timeout(Duration::from_secs(3)).ok()
}

/// One worker busy with item 0, so that what happens next does not depend on timing.
fn busy(hold: &Hold, workers: usize, room: usize) -> Service<u32> {
    let service = hold.service(workers, room);
    for i in 0..workers {
        assert_eq!(service.offer(i as u32), Ok(()), "offering to an idle service");
        hold.wait_for(i + 1);
    }
    service
}
