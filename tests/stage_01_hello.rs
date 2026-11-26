//! STAGE 1: parse a workflow file and count its tasks.
//! You learn: serde derive, reading a file, structs for your domain, printing from main.
mod support;
use support::cli::run_file;
use support::workloads::*;

#[test]
fn s01_t1_one_task_prints_ok() {
    let r = run_file(
        "validate",
        r#"{"name":"w","tasks":[{"id":"a","duration_ms":1}]}"#,
    );
    assert_eq!(
        r.code,
        Some(0),
        "STAGE 1 HINT: `flowforge validate <file>` should exit 0 for this file. stderr={:?}",
        r.stderr
    );
    assert_eq!(
        r.stdout.trim(),
        "ok: 1 tasks",
        "STAGE 1 HINT: print exactly `ok: <N> tasks` to stdout (N = number of tasks)"
    );
}

#[test]
fn s01_t2_count_follows_the_file() {
    for n in [0usize, 2, 5, 40] {
        let wf = chain(n);
        let r = run_file("validate", &wf.to_json());
        assert_eq!(r.code, Some(0), "n={n} stderr={:?}", r.stderr);
        assert_eq!(
            r.stdout.trim(),
            format!("ok: {n} tasks"),
            "STAGE 1 HINT: don't hardcode the count, derive it from the parsed file"
        );
    }
}
