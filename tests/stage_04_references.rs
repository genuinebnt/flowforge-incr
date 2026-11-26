//! STAGE 4: semantic validation: unknown dependencies and duplicate ids.
//! You learn: HashSet/HashMap, validating after parsing, error messages that carry data.
mod support;
use support::cli::CliEngine;
use support::contract::*;
use support::workloads::*;

#[test]
fn s04_t1_valid_references_pass() {
    let wf = workflow(vec![
        task("a", &[]),
        task("b", &["a"]),
        task("c", &["a", "b"]),
    ]);
    assert_eq!(CliEngine.validate(&wf).map_err(|f| f.message), Ok(3));
}

#[test]
fn s04_t2_unknown_dependency_is_named() {
    let wf = workflow(vec![task("a", &[]), task("b", &["ghost"])]);
    let f = CliEngine
        .validate(&wf)
        .expect_err("STAGE 4 HINT: `b` depends on a task that doesn't exist");
    assert_eq!(
        f.kind,
        FailureKind::UnknownDependency,
        "stderr must contain `unknown dependency`. {}",
        f.message
    );
    assert!(
        f.message.contains("ghost"),
        "STAGE 4 HINT: name the missing id in the error. {}",
        f.message
    );
}

#[test]
fn s04_t3_duplicate_id_is_named() {
    let wf = workflow(vec![task("a", &[]), task("dup", &[]), task("dup", &["a"])]);
    let f = CliEngine
        .validate(&wf)
        .expect_err("two tasks share the id `dup`");
    assert_eq!(
        f.kind,
        FailureKind::DuplicateTask,
        "stderr must contain `duplicate`. {}",
        f.message
    );
    assert!(f.message.contains("dup"), "{}", f.message);
}

#[test]
fn s04_t4_unknown_dependency_in_a_large_valid_looking_graph() {
    let mut wf = chain(300);
    wf.tasks[299].depends_on.push("missing-one".into());
    let f = CliEngine.validate(&wf).expect_err("must be rejected");
    assert_eq!(f.kind, FailureKind::UnknownDependency, "{}", f.message);
    assert!(f.message.contains("missing-one"));
}
