//! STAGE 2: fail gracefully on bad input. Never panic.
//! You learn: Result, `?`, a custom error enum (thiserror), mapping errors to exit codes in main.
mod support;
use support::cli::{run_file, run_raw};

fn assert_clean_failure(r: &support::cli::Raw, why: &str) {
    assert_ne!(
        r.code,
        Some(101),
        "STAGE 2 HINT: that is a panic (exit 101). Remove unwrap()/expect() on user input: {why}"
    );
    assert_eq!(
        r.code,
        Some(1),
        "STAGE 2 HINT: user errors exit with code 1 ({why}). stderr={:?}",
        r.stderr
    );
    assert!(
        r.stdout.is_empty(),
        "errors go to stderr, stdout must stay empty ({why})"
    );
}

#[test]
fn s02_t1_no_path_argument() {
    let r = run_raw(&["validate"]);
    assert_clean_failure(&r, "missing path");
    assert!(!r.stderr.is_empty(), "print a usage message to stderr");
}

#[test]
fn s02_t2_file_does_not_exist() {
    let r = run_raw(&["validate", "/definitely/not/here.json"]);
    assert_clean_failure(&r, "missing file");
    assert!(
        r.stderr.contains("/definitely/not/here.json"),
        "STAGE 2 HINT: the message should name the path so the user can fix it. got {:?}",
        r.stderr
    );
}

#[test]
fn s02_t3_malformed_json() {
    let r = run_file("validate", "{ this is not json");
    assert_clean_failure(&r, "malformed json");
    assert!(
        r.stderr.contains("invalid"),
        "STAGE 2 HINT: parse failures should say `invalid ...`. got {:?}",
        r.stderr
    );
}

#[test]
fn s02_t4_empty_file() {
    let r = run_file("validate", "");
    assert_clean_failure(&r, "empty file");
    assert!(r.stderr.contains("invalid"));
}
