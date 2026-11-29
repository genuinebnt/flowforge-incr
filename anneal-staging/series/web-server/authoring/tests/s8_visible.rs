#[test]
fn a_file_is_served_with_validators() {
    let site = Site::new();
    let r = site.get("index.txt", &[]);
    check!("index.txt", (r.status, data(&r), header(&r, "content-type"), header(&r, "accept-ranges")), (200, b"hello from a file\n".to_vec(), "text/plain; charset=utf-8".to_string(), "bytes".to_string()));
    check!("quoted ETag and a GMT date", (header(&r, "etag").starts_with('"'), header(&r, "last-modified").ends_with("GMT")), (true, true));
}

#[test]
fn a_parent_segment_is_forbidden() {
    let site = Site::new();
    check!("../secret.txt", site.get("../secret.txt", &[]).status, 403);
}

#[test]
fn a_link_leading_outside_is_forbidden() {
    let site = Site::new();
    check!("escape.txt", site.get("escape.txt", &[]).status, 403);
}

#[test]
fn a_matching_tag_gives_304() {
    let site = Site::new();
    let tag = header(&site.get("index.txt", &[]), "etag");
    let r = site.get("index.txt", &[("If-None-Match", &tag)]);
    check!("If-None-Match", (r.status, data(&r).len()), (304, 0));
}

#[test]
fn a_range_gives_part_of_the_file() {
    let site = Site::new();
    let r = site.get("big.bin", &[("Range", "bytes=0-9")]);
    check!("first ten bytes", (r.status, data(&r), header(&r, "content-range")), (206, Site::big()[..10].to_vec(), "bytes 0-9/1000".to_string()));
}

#[test]
fn through_the_server() {
    let site = Site::new();
    let mut router = Router::new();
    let root = site.root.clone();
    router.add("GET", "/static/*path", move |req, p| serve_static(&root, p.get("path").unwrap_or(""), req));
    let server = Server::start(Config::default(), App::new(router)).unwrap();
    check!("nested file", fetch(server.addr(), "/static/sub/nested.json").text(), "{}".to_string());
    check!("outside", fetch(server.addr(), "/static/%2e%2e/secret.txt").status, 403);
}
