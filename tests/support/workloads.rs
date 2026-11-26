//! Deterministic random workflow generators (no external crates, reproducible by seed).

use super::contract::*;

pub struct Rng(u64);

impl Rng {
    pub fn new(seed: u64) -> Self {
        Rng(seed.wrapping_mul(0x9E3779B97F4A7C15) | 1)
    }
    pub fn next(&mut self) -> u64 {
        // xorshift64*
        let mut x = self.0;
        x ^= x >> 12;
        x ^= x << 25;
        x ^= x >> 27;
        self.0 = x;
        x.wrapping_mul(0x2545F4914F6CDD1D)
    }
    pub fn below(&mut self, n: usize) -> usize {
        (self.next() % n as u64) as usize
    }
    pub fn chance(&mut self, percent: u64) -> bool {
        self.next() % 100 < percent
    }
    pub fn shuffle<T>(&mut self, v: &mut [T]) {
        for i in (1..v.len()).rev() {
            v.swap(i, self.below(i + 1));
        }
    }
}

/// Random valid DAG with `n` tasks. Declaration order is shuffled so it is NOT already topological.
pub fn random_dag(rng: &mut Rng, n: usize, edge_percent: u64) -> WorkflowSpec {
    let mut hidden: Vec<usize> = (0..n).collect(); // hidden topological order
    rng.shuffle(&mut hidden);
    let mut tasks: Vec<TaskSpec> = (0..n)
        .map(|i| TaskSpec {
            id: format!("t{i}"),
            duration_ms: 1 + rng.below(50) as u64,
            depends_on: vec![],
        })
        .collect();
    for (pos, &v) in hidden.iter().enumerate() {
        for &u in &hidden[..pos] {
            if rng.chance(edge_percent) {
                tasks[v].depends_on.push(format!("t{u}"));
            }
        }
    }
    rng.shuffle(&mut tasks);
    WorkflowSpec {
        name: format!("dag-{n}"),
        tasks,
    }
}

pub fn chain(n: usize) -> WorkflowSpec {
    let tasks = (0..n)
        .map(|i| TaskSpec {
            id: format!("c{i}"),
            duration_ms: 1,
            depends_on: if i == 0 {
                vec![]
            } else {
                vec![format!("c{}", i - 1)]
            },
        })
        .collect();
    WorkflowSpec {
        name: "chain".into(),
        tasks,
    }
}

pub fn task(id: &str, deps: &[&str]) -> TaskSpec {
    TaskSpec {
        id: id.into(),
        duration_ms: 1,
        depends_on: deps.iter().map(|d| d.to_string()).collect(),
    }
}

pub fn workflow(tasks: Vec<TaskSpec>) -> WorkflowSpec {
    WorkflowSpec {
        name: "w".into(),
        tasks,
    }
}
