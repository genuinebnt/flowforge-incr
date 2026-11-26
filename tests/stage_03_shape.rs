//! STAGE 3: the schema, defaults and types.
//! You learn: serde field attributes, why `u64` rejects negatives for free, making invalid states unrepresentable.
mod support;
use support::cli::run_file;

#[test]
fn s03_t1_depends_on_is_optional() {
    let r = run_file(
        "validate",
        r#"{"name":"w","tasks":[{"id":"a","duration_ms":1}]}"#,
    );
    assert_eq!(
        r.code,
        Some(0),
        "STAGE 3 HINT: a task without `depends_on` means no dependencies (look up serde `default`). stderr={:?}",
        r.stderr
    );
    assert_eq!(r.stdout.trim(), "ok: 1 tasks");
}

#[test]
fn s03_t2_missing_id() {
    let r = run_file("validate", r#"{"name":"w","tasks":[{"duration_ms":1}]}"#);
    assert_eq!(r.code, Some(1), "{:?}", r.stderr);
    assert!(r.stderr.contains("invalid"));
}

#[test]
fn s03_t3_negative_duration() {
    let r = run_file(
        "validate",
        r#"{"name":"w","tasks":[{"id":"a","duration_ms":-5}]}"#,
    );
    assert_eq!(
        r.code,
        Some(1),
        "STAGE 3 HINT: which Rust integer type can't hold -5? {:?}",
        r.stderr
    );
    assert!(r.stderr.contains("invalid"));
}

#[test]
fn s03_t4_wrong_types() {
    for body in [
        r#"{"name":"w","tasks":[{"id":7,"duration_ms":1}]}"#,
        r#"{"name":"w","tasks":"nope"}"#,
        r#"{"name":"w","tasks":[{"id":"a","duration_ms":1,"depends_on":"b"}]}"#,
        r#"[]"#,
    ] {
        let r = run_file("validate", body);
        assert_eq!(r.code, Some(1), "should reject {body}: {:?}", r.stderr);
        assert!(r.stderr.contains("invalid"), "{body}");
    }
}
