//! STAGE 8: performance and robustness at scale.
//! You learn: why recursion overflows the stack, O(V+E) vs O(V^2), release builds, profiling basics.
//! Tip: these run in debug mode. If one is slow, `cargo test --release --test stage_08_scale` and then
//! learn to profile it (ask me about flamegraph/criterion).
mod support;
use std::time::{Duration, Instant};
use support::checks::assert_valid_order;
use support::cli::CliEngine;
use support::contract::*;
use support::workloads::*;

fn timed<T>(limit: Duration, f: impl FnOnce() -> T) -> T {
    let s = Instant::now();
    let v = f();
    assert!(
        s.elapsed() < limit,
        "took {:?}, limit {:?}",
        s.elapsed(),
        limit
    );
    v
}

#[test]
fn s08_t1_deep_chain_no_stack_overflow() {
    let mut wf = chain(20_000);
    wf.tasks.reverse();
    let order = timed(Duration::from_secs(5), || CliEngine.order(&wf)).unwrap_or_else(|f| {
        panic!(
            "STAGE 8 HINT: a recursive DFS 20k deep overflows the stack. {}",
            f.message
        )
    });
    assert_eq!(order.first().unwrap(), "c0");
    assert_eq!(order.last().unwrap(), "c19999");
}

#[test]
fn s08_t2_wide_graph() {
    let tasks: Vec<TaskSpec> = (0..20_000).map(|i| task(&format!("w{i}"), &[])).collect();
    let wf = workflow(tasks);
    let order = timed(Duration::from_secs(5), || CliEngine.order(&wf)).expect("valid");
    assert_valid_order(&wf, &order);
}

#[test]
fn s08_t3_dense_random_dag() {
    let wf = random_dag(&mut Rng::new(3), 1500, 3);
    let order = timed(Duration::from_secs(10), || CliEngine.order(&wf))
        .unwrap_or_else(|f| panic!("{}", f.message));
    assert_valid_order(&wf, &order);
}

#[test]
fn s08_t4_big_cycle_still_detected_fast() {
    let mut wf = chain(20_000);
    wf.tasks[0].depends_on.push("c19999".into());
    let f = timed(Duration::from_secs(5), || CliEngine.validate(&wf)).expect_err("ring");
    assert_eq!(f.kind, FailureKind::Cycle, "{}", f.message);
}
