//! STAGE 7: prove your ordering on hundreds of random graphs, and make it deterministic.
//! You learn: why tests over generated inputs find bugs examples miss; tie-breaking (BTreeSet / BinaryHeap / sort).
mod support;
use support::checks::assert_valid_order;
use support::cli::CliEngine;
use support::contract::*;
use support::workloads::*;

#[test]
fn s07_t1_random_dags_of_every_density() {
    let mut rng = Rng::new(42);
    for round in 0..200 {
        let n = rng.below(30);
        let density = [5, 20, 50, 90][rng.below(4)];
        let wf = random_dag(&mut rng, n, density);
        let order = CliEngine.order(&wf).unwrap_or_else(|f| {
            panic!(
                "round {round}: valid DAG rejected: {} wf={}",
                f.message,
                wf.to_json()
            )
        });
        assert_valid_order(&wf, &order);
    }
}

#[test]
fn s07_t2_declaration_order_must_not_matter() {
    let mut rng = Rng::new(7);
    let mut wf = random_dag(&mut rng, 20, 30);
    for _ in 0..20 {
        rng.shuffle(&mut wf.tasks);
        let order = CliEngine.order(&wf).expect("valid dag");
        assert_valid_order(&wf, &order);
    }
}

#[test]
fn s07_t3_same_input_same_output() {
    let wf = random_dag(&mut Rng::new(99), 25, 25);
    let a = CliEngine.order(&wf).expect("valid");
    let b = CliEngine.order(&wf).expect("valid");
    assert_eq!(a.len(), 25, "order must list all 25 tasks, got {a:?}");
    assert_eq!(
        a, b,
        "STAGE 7 HINT: HashMap/HashSet iteration order is random per run in Rust. Pick a deterministic tie-break"
    );
}

#[test]
fn s07_t4_output_does_not_depend_on_declaration_order() {
    // Stronger determinism: same *set* of tasks, different file order => same answer.
    let mut rng = Rng::new(11);
    let mut wf = random_dag(&mut rng, 25, 25);
    let baseline = CliEngine.order(&wf).expect("valid");
    assert_eq!(
        baseline.len(),
        25,
        "order must list all 25 tasks, got {baseline:?}"
    );
    for _ in 0..10 {
        rng.shuffle(&mut wf.tasks);
        assert_eq!(
            CliEngine.order(&wf).expect("valid"),
            baseline,
            "STAGE 7 HINT: break ties by task id (e.g. smallest id first), not by file position"
        );
    }
}
