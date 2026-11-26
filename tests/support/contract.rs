//! The behavioural contract every stage is tested against.
//!
//! Tests only talk to `Engine`. The default implementation (`cli::CliEngine`) drives your compiled
//! binary, so an unfinished feature produces a failing assertion, never a compile error.
//! Later stages (e.g. the concurrent executor) will extend this trait.

#[derive(Debug, Clone)]
pub struct TaskSpec {
    pub id: String,
    pub duration_ms: u64,
    pub depends_on: Vec<String>,
}

#[derive(Debug, Clone)]
pub struct WorkflowSpec {
    pub name: String,
    pub tasks: Vec<TaskSpec>,
}

impl WorkflowSpec {
    pub fn to_json(&self) -> String {
        let tasks: Vec<String> = self
            .tasks
            .iter()
            .map(|t| {
                let deps: Vec<String> = t.depends_on.iter().map(|d| format!("{d:?}")).collect();
                format!(
                    r#"{{"id":{:?},"duration_ms":{},"depends_on":[{}]}}"#,
                    t.id,
                    t.duration_ms,
                    deps.join(",")
                )
            })
            .collect();
        format!(
            r#"{{"name":{:?},"tasks":[{}]}}"#,
            self.name,
            tasks.join(",")
        )
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum FailureKind {
    UnknownDependency,
    DuplicateTask,
    Cycle,
    /// Anything else: bad JSON, crash, not implemented yet...
    Other,
}

#[derive(Debug, Clone)]
pub struct Failure {
    pub kind: FailureKind,
    /// Raw diagnostic text, shown in assertion messages.
    pub message: String,
}

pub trait Engine {
    /// Ok(task_count) if the workflow is valid.
    fn validate(&self, wf: &WorkflowSpec) -> Result<usize, Failure>;
    /// Ok(ids in an order that is safe to execute).
    fn order(&self, wf: &WorkflowSpec) -> Result<Vec<String>, Failure>;
}
