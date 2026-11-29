/// A folder of files for one test, removed when dropped.
struct Site {
    base: std::path::PathBuf,
    root: std::path::PathBuf,
}

impl Site {
    fn new() -> Site {
        static NEXT: std::sync::atomic::AtomicUsize = std::sync::atomic::AtomicUsize::new(0);
        let n = NEXT.fetch_add(1, std::sync::atomic::Ordering::SeqCst);
        let nanos = std::time::SystemTime::now().duration_since(std::time::UNIX_EPOCH).unwrap().as_nanos();
        let base = std::env::temp_dir().join(format!("site-{}-{n}-{nanos}", std::process::id()));
        let root = base.join("public");
        std::fs::create_dir_all(root.join("sub")).unwrap();
        std::fs::create_dir_all(base.join("public-private")).unwrap();
        std::fs::write(root.join("index.txt"), "hello from a file\n").unwrap();
        std::fs::write(root.join("page.html"), "<p>hi</p>").unwrap();
        std::fs::write(root.join("sub/nested.json"), "{}").unwrap();
        std::fs::write(root.join("with space.bin"), [1u8, 2, 3]).unwrap();
        std::fs::write(root.join("big.bin"), Site::big()).unwrap();
        std::fs::write(root.join("empty.bin"), "").unwrap();
        std::fs::write(base.join("secret.txt"), "TOP SECRET").unwrap();
        std::fs::write(base.join("public-private/key.txt"), "TOP SECRET").unwrap();
        std::os::unix::fs::symlink(base.join("secret.txt"), root.join("escape.txt")).unwrap();
        std::os::unix::fs::symlink(base.join("public-private"), root.join("neighbour")).unwrap();
        std::os::unix::fs::symlink(root.join("index.txt"), root.join("alias.txt")).unwrap();
        Site { base, root }
    }

    fn big() -> Vec<u8> {
        (0..1000u32).map(|i| (i % 251) as u8).collect()
    }

    fn get(&self, raw: &str, headers: &[(&str, &str)]) -> Response {
        serve_static(&self.root, raw, &request("GET", "/static", headers))
    }
}

impl Drop for Site {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.base);
    }
}

fn data(r: &Response) -> Vec<u8> {
    match &r.body {
        Body::Bytes(b) => b.clone(),
        Body::Empty => Vec::new(),
        Body::Stream(_) => panic!("unexpected stream"),
    }
}

fn header(r: &Response, name: &str) -> String {
    r.header_value(name).unwrap_or("").to_string()
}
