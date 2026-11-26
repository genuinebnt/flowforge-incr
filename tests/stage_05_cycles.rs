//! STAGE 5: cycle detection. The heart of a DAG engine.
//! You learn: graph representation, Kahn's algorithm (indegrees) OR DFS colouring. Pick one, then try the other.
//! Nudge: if you process nodes by "indegree 0" repeatedly, what's left over when there's a cycle?
mod support;
use support::cli::CliEngine;
use support::contract::*;
use support::workloads::*;

fn assert_cycle(wf: &WorkflowSpec, label: &str) {
    let f = match CliEngine.validate(wf) {
        Ok(n) => panic!("STAGE 5 HINT: {label} is a cycle but validate accepted it ({n} tasks)"),
        Err(f) => f,
    };
    assert_eq!(
        f.kind,
        FailureKind::Cycle,
        "{label}: stderr must contain `cycle`. {}",
        f.message
    );
}

#[test]
fn s05_t1_self_dependency() {
    assert_cycle(&workflow(vec![task("a", &["a"])]), "a -> a");
}

#[test]
fn s05_t2_two_node_cycle() {
    assert_cycle(
        &workflow(vec![task("a", &["b"]), task("b", &["a"])]),
        "a <-> b",
    );
}

#[test]
fn s05_t3_ring_of_any_size() {
    for n in [3, 10, 200] {
        let mut wf = chain(n);
        wf.tasks[0].depends_on.push(format!("c{}", n - 1));
        assert_cycle(&wf, &format!("ring of {n}"));
    }
}

#[test]
fn s05_t4_cycle_hiding_next_to_valid_tasks() {
    let wf = workflow(vec![
        task("ok1", &[]),
        task("ok2", &["ok1"]),
        task("x", &["y"]),
        task("y", &["z"]),
        task("z", &["x", "ok2"]),
    ]);
    assert_cycle(&wf, "cycle x->y->z next to valid tasks");
}

#[test]
fn s05_t5_diamond_is_not_a_cycle() {
    // Shared dependencies reach the same node twice. That is NOT a cycle.
    let wf = workflow(vec![
        task("top", &[]),
        task("l", &["top"]),
        task("r", &["top"]),
        task("bottom", &["l", "r"]),
    ]);
    assert_eq!(
        CliEngine.validate(&wf).map_err(|f| f.message),
        Ok(4),
        "STAGE 5 HINT: a diamond revisits `top` but has no cycle. Visited != on the current path"
    );
}

#[test]
fn s05_t6_invariant_valid_dags_pass_and_any_back_edge_breaks_them() {
    let mut rng = Rng::new(2024);
    let mut broken = 0;
    for _ in 0..100 {
        let n = 2 + rng.below(15);
        let mut wf = random_dag(&mut rng, n, 40);
        assert!(
            CliEngine.validate(&wf).is_ok(),
            "random valid DAG rejected: {}",
            wf.to_json()
        );
        let Some(i) = wf.tasks.iter().position(|t| !t.depends_on.is_empty()) else {
            continue;
        };
        let dependent = wf.tasks[i].id.clone();
        let dep = wf.tasks[i].depends_on[0].clone();
        let j = wf.tasks.iter().position(|t| t.id == dep).unwrap();
        wf.tasks[j].depends_on.push(dependent);
        assert_cycle(&wf, "DAG plus a reversed edge");
        broken += 1;
    }
    assert!(broken > 20);
}
