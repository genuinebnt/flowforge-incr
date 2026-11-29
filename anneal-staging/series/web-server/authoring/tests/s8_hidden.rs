#[test]
fn hostile_paths_never_leak() {
    let site = Site::new();
    for raw in ["..", "../secret.txt", "sub/../../secret.txt", "sub/../index.txt", "%2e%2e/secret.txt", "..%2fsecret.txt", "%2E%2E%2Fsecret.txt", "%2e%2e%2f%2e%2e%2fetc/passwd", "sub%5c..%5c..%5csecret.txt", "sub\\x", "index.txt%00.png", "escape.txt", "neighbour/key.txt", "%65scape.txt"] {
        let r = site.get(raw, &[]);
        check!(raw, (r.status, String::from_utf8_lossy(&data(&r)).contains("SECRET")), (403, false));
    }
}

#[test]
fn absolute_looking_paths_stay_inside() {
    let site = Site::new();
    check!("/etc/passwd", site.get("/etc/passwd", &[]).status, 404);
    check!("%2fetc%2fpasswd", site.get("%2fetc%2fpasswd", &[]).status, 404);
    check!("doubled and dot segments", data(&site.get(".//sub/./nested.json", &[])), b"{}".to_vec());
}

#[test]
fn decoding_happens_once_and_only_for_good_escapes() {
    let site = Site::new();
    check!("space", site.get("with%20space.bin", &[]).status, 200);
    check!("twice encoded is a literal name", site.get("%252e%252e/secret.txt", &[]).status, 404);
    for raw in ["%", "%2", "%zz", "a%+1", "%ff%fe"] {
        check!(raw, site.get(raw, &[]).status, 400);
    }
}

#[test]
fn missing_files_and_folders_are_404() {
    let site = Site::new();
    for raw in ["nope.txt", "", "sub", "sub/", "index.txt/x"] {
        check!(raw, site.get(raw, &[]).status, 404);
    }
}

#[test]
fn a_link_that_stays_inside_is_served_and_a_linked_root_works() {
    let site = Site::new();
    check!("alias.txt", data(&site.get("alias.txt", &[])), b"hello from a file\n".to_vec());
    let linked = site.base.join("linked-root");
    std::os::unix::fs::symlink(&site.root, &linked).unwrap();
    check!("root reached through a link", serve_static(&linked, "index.txt", &request("GET", "/", &[])).status, 200);
}

#[test]
fn content_types() {
    let site = Site::new();
    let types: Vec<String> = ["page.html", "sub/nested.json", "big.bin"].iter().map(|f| header(&site.get(f, &[]), "content-type")).collect();
    check!("html, json, other", types, ["text/html; charset=utf-8", "application/json", "application/octet-stream"].map(String::from).to_vec());
}

#[test]
fn the_tag_changes_with_the_content() {
    let site = Site::new();
    let before = header(&site.get("index.txt", &[]), "etag");
    check!("same file, same tag", header(&site.get("index.txt", &[]), "etag"), before.clone());
    std::fs::write(site.root.join("index.txt"), "different and longer content\n").unwrap();
    let r = site.get("index.txt", &[("If-None-Match", &before)]);
    check!("old tag after a change", (r.status, header(&r, "etag") != before), (200, true));
}

#[test]
fn tag_lists_weak_tags_and_the_star() {
    let site = Site::new();
    let tag = header(&site.get("index.txt", &[]), "etag");
    for value in [format!("\"a\", {tag}"), format!("W/{tag}"), "*".to_string()] {
        let r = site.get("index.txt", &[("If-None-Match", &value)]);
        check!(format!("If-None-Match: {value}"), (r.status, header(&r, "etag")), (304, tag.clone()));
    }
    check!("another tag", site.get("index.txt", &[("If-None-Match", "\"zz\"")]).status, 200);
}

#[test]
fn the_date_is_used_only_without_a_tag() {
    let site = Site::new();
    let date = header(&site.get("index.txt", &[]), "last-modified");
    check!("same date", site.get("index.txt", &[("If-Modified-Since", &date)]).status, 304);
    check!("other date", site.get("index.txt", &[("If-Modified-Since", "Thu, 01 Jan 1970 00:00:00 GMT")]).status, 200);
    check!("a tag that does not match wins over a date that does", site.get("index.txt", &[("If-None-Match", "\"zz\""), ("If-Modified-Since", &date)]).status, 200);
    let meta = std::fs::metadata(site.root.join("index.txt")).unwrap();
    check!("the date is the file's time", date, http_date(meta.modified().unwrap()));
}

#[test]
fn unchanged_wins_over_a_range() {
    let site = Site::new();
    let tag = header(&site.get("big.bin", &[]), "etag");
    check!("304", site.get("big.bin", &[("If-None-Match", &tag), ("Range", "bytes=0-1")]).status, 304);
}

#[test]
fn ranges_open_suffix_clamped_and_unsatisfiable() {
    let site = Site::new();
    let big = Site::big();
    let case = |h: &str| {
        let r = site.get("big.bin", &[("Range", h)]);
        (r.status, header(&r, "content-range"), if r.status == 416 { Vec::new() } else { data(&r) })
    };
    check!("990-", case("bytes=990-"), (206, "bytes 990-999/1000".to_string(), big[990..].to_vec()));
    check!("-10", case("bytes=-10"), (206, "bytes 990-999/1000".to_string(), big[990..].to_vec()));
    check!("-5000", case("bytes=-5000"), (206, "bytes 0-999/1000".to_string(), big.clone()));
    check!("500-5000", case("bytes=500-5000"), (206, "bytes 500-999/1000".to_string(), big[500..].to_vec()));
    check!("huge end", case("bytes=0-99999999999999999999999"), (206, "bytes 0-999/1000".to_string(), big.clone()));
    for h in ["bytes=1000-", "bytes=2000-3000", "bytes=-0", "bytes=99999999999999999999999-"] {
        check!(h, case(h), (416, "bytes */1000".to_string(), Vec::new()));
    }
    for h in ["bytes=5-2", "bytes=a-b", "bytes=1-2,4-5", "items=0-1", "bytes=", "bytes=-", "bytes=+1-2"] {
        check!(h, case(h), (200, String::new(), big.clone()));
    }
}

#[test]
fn an_empty_file() {
    let site = Site::new();
    check!("whole", (site.get("empty.bin", &[]).status, data(&site.get("empty.bin", &[])).len()), (200, 0));
    for h in ["bytes=0-", "bytes=-5"] {
        check!(h, site.get("empty.bin", &[("Range", h)]).status, 416);
    }
}

#[test]
fn a_range_applies_only_to_get() {
    let site = Site::new();
    let r = serve_static(&site.root, "big.bin", &request("HEAD", "/", &[("Range", "bytes=0-9")]));
    check!("HEAD with a Range", (r.status, header(&r, "content-range")), (200, String::new()));
}

#[test]
fn random_ranges_against_a_model() {
    let site = Site::new();
    let big = Site::big();
    let mut rng = anneal_prelude::Rng::new(81008);
    for _ in 0..300 {
        let a = rng.below(1200);
        let b = rng.below(1200);
        let (h, wanted): (String, Option<Vec<usize>>) = match rng.below(3) {
            0 => (format!("bytes={a}-{b}"), if b < a { None } else { Some((0..1000).filter(|i| *i >= a && *i <= b).collect()) }),
            1 => (format!("bytes={a}-"), Some((0..1000).filter(|i| *i >= a).collect())),
            _ => (format!("bytes=-{a}"), Some((0..1000).filter(|i| 1000 - *i <= a).collect())),
        };
        let r = site.get("big.bin", &[("Range", &h)]);
        match wanted {
            None => check!(h.clone(), (r.status, data(&r).len()), (200, 1000)),
            Some(w) if w.is_empty() => check!(h.clone(), r.status, 416),
            Some(w) => {
                let bytes: Vec<u8> = w.iter().map(|&i| big[i]).collect();
                check!(h.clone(), (r.status, data(&r), header(&r, "content-range")), (206, bytes, format!("bytes {}-{}/1000", w[0], w[w.len() - 1])));
            }
        }
    }
}
