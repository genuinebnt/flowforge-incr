//! Adapter: implements `Engine` by running the `flowforge` binary.
//! Swap this for an in-process adapter later if you add `src/lib.rs`.

use super::contract::*;
use std::fs;
use std::process::Command;
use std::sync::atomic::{AtomicUsize, Ordering};

static COUNTER: AtomicUsize = AtomicUsize::new(0);

#[derive(Debug)]
pub struct Raw {
    pub code: Option<i32>,
    pub stdout: String,
    pub stderr: String,
}

pub fn run_raw(args: &[&str]) -> Raw {
    let out = Command::new(env!("CARGO_BIN_EXE_flowforge"))
        .args(args)
        .output()
        .expect("failed to run flowforge binary");
    Raw {
        code: out.status.code(),
        stdout: String::from_utf8_lossy(&out.stdout).into_owned(),
        stderr: String::from_utf8_lossy(&out.stderr).into_owned(),
    }
}

/// Writes `contents` to a temp file and runs `flowforge <sub> <file>`.
pub fn run_file(sub: &str, contents: &str) -> Raw {
    let n = COUNTER.fetch_add(1, Ordering::SeqCst);
    let path = std::env::temp_dir().join(format!("flowforge_wf_{}_{}.json", std::process::id(), n));
    fs::write(&path, contents).unwrap();
    let raw = run_raw(&[sub, path.to_str().unwrap()]);
    let _ = fs::remove_file(&path);
    raw
}

pub struct CliEngine;

impl Engine for CliEngine {
    fn validate(&self, wf: &WorkflowSpec) -> Result<usize, Failure> {
        let raw = run_file("validate", &wf.to_json());
        if raw.code != Some(0) {
            return Err(classify(&raw));
        }
        raw.stdout
            .trim()
            .strip_prefix("ok: ")
            .and_then(|r| r.strip_suffix(" tasks"))
            .and_then(|n| n.parse().ok())
            .ok_or(Failure {
                kind: FailureKind::Other,
                message: format!("expected `ok: <N> tasks` on stdout, got {:?}", raw.stdout),
            })
    }

    fn order(&self, wf: &WorkflowSpec) -> Result<Vec<String>, Failure> {
        let raw = run_file("order", &wf.to_json());
        if raw.code != Some(0) {
            return Err(classify(&raw));
        }
        Ok(raw
            .stdout
            .lines()
            .map(|l| l.trim().to_string())
            .filter(|l| !l.is_empty())
            .collect())
    }
}

fn classify(raw: &Raw) -> Failure {
    let lower = raw.stderr.to_lowercase();
    let kind = if lower.contains("unknown dependency") {
        FailureKind::UnknownDependency
    } else if lower.contains("duplicate") {
        FailureKind::DuplicateTask
    } else if lower.contains("cycle") {
        FailureKind::Cycle
    } else {
        FailureKind::Other
    };
    Failure {
        kind,
        message: format!("exit={:?} stderr={:?}", raw.code, raw.stderr),
    }
}
