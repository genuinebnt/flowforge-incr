#[test]
fn files_inside_are_found() {
    let s = Site::new();
    check!("a.txt and docs/b.txt", (s.read("a.txt"), s.read("docs/b.txt")), (ok("a"), ok("b")));
}

#[test]
fn escapes_are_decoded() {
    check!("docs/deep/c%20d.txt", Site::new().read("docs/deep/c%20d.txt"), ok("c"));
}

#[test]
fn going_up_is_forbidden() {
    check!("../secret.txt", Site::new().read("../secret.txt"), Err(Denied::Forbidden));
}

#[test]
fn a_link_out_is_forbidden() {
    check!("leak", Site::new().read("leak"), Err(Denied::Forbidden));
}

#[test]
fn a_missing_file_and_a_folder_are_not_found() {
    let s = Site::new();
    check!("nope and docs", (s.read("nope"), s.read("docs")), (Err(Denied::NotFound), Err(Denied::NotFound)));
}

#[test]
fn a_broken_escape_is_a_bad_request() {
    check!("a%2", Site::new().read("a%2"), Err(Denied::BadRequest));
}
