use super::contract::*;
use std::collections::HashMap;

/// Invariant: `order` is a permutation of all ids, and each task comes after all its dependencies.
pub fn assert_valid_order(wf: &WorkflowSpec, order: &[String]) {
    assert_eq!(
        order.len(),
        wf.tasks.len(),
        "order must list every task exactly once, got {order:?}"
    );
    let pos: HashMap<&str, usize> = order
        .iter()
        .enumerate()
        .map(|(i, s)| (s.as_str(), i))
        .collect();
    assert_eq!(
        pos.len(),
        order.len(),
        "order contains a task twice: {order:?}"
    );
    for t in &wf.tasks {
        let p = *pos
            .get(t.id.as_str())
            .unwrap_or_else(|| panic!("task {} is missing from the order", t.id));
        for d in &t.depends_on {
            assert!(
                pos[d.as_str()] < p,
                "`{d}` must come before `{}` (it is a dependency), got {order:?}",
                t.id
            );
        }
    }
}
