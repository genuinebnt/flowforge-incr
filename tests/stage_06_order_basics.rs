//! STAGE 6: `flowforge order <file>` prints a safe execution order, one id per line.
//! You learn: reusing your validation, producing the order as a by-product of Kahn's algorithm, VecDeque.
mod support;
use support::checks::assert_valid_order;
use support::cli::CliEngine;
use support::contract::*;
use support::workloads::*;

#[test]
fn s06_t1_single_task() {
    let wf = workflow(vec![task("only", &[])]);
    assert_eq!(
        CliEngine.order(&wf).map_err(|f| f.message),
        Ok(vec!["only".to_string()]),
        "STAGE 6 HINT: add an `order` subcommand that prints one id per line"
    );
}

#[test]
fn s06_t2_chain_has_exactly_one_answer() {
    let mut wf = chain(6);
    wf.tasks.reverse(); // declared backwards on purpose
    let order = CliEngine.order(&wf).expect("valid chain");
    assert_eq!(order, ["c0", "c1", "c2", "c3", "c4", "c5"]);
}

#[test]
fn s06_t3_diamond_respects_dependencies() {
    let wf = workflow(vec![
        task("publish", &["metadata", "transcode", "thumbnail"]),
        task("thumbnail", &["validate"]),
        task("transcode", &["validate"]),
        task("metadata", &["validate"]),
        task("validate", &["upload"]),
        task("upload", &[]),
    ]);
    let order = CliEngine.order(&wf).expect("valid");
    assert_valid_order(&wf, &order);
    assert_eq!(order.first().unwrap(), "upload");
    assert_eq!(order.last().unwrap(), "publish");
}

#[test]
fn s06_t4_order_rejects_invalid_workflows_too() {
    let cyc = workflow(vec![task("a", &["b"]), task("b", &["a"])]);
    assert_eq!(
        CliEngine.order(&cyc).unwrap_err().kind,
        FailureKind::Cycle,
        "STAGE 6 HINT: `order` must not print a partial order for a cyclic graph"
    );
    let unk = workflow(vec![task("a", &["nope"])]);
    assert_eq!(
        CliEngine.order(&unk).unwrap_err().kind,
        FailureKind::UnknownDependency
    );
}

#[test]
fn s06_t5_independent_tasks_all_appear() {
    let wf = workflow(vec![task("x", &[]), task("y", &[]), task("z", &[])]);
    let order = CliEngine.order(&wf).expect("valid");
    assert_valid_order(&wf, &order);
}
