
FlowForge --- Rust Distributed Workflow Orchestration Platform

A flagship Rust backend project for learning API design, 
microservices, GCP, distributed systems, Tokio, concurrency, graph 
algorithms, DAG scheduling, and dynamic programming.

1. Project vision

Build a distributed workflow orchestration platform inspired by systems 
such as Temporal and cloud workflow engines.

Users define workflows as directed acyclic graphs (DAGs). FlowForge 
validates the graph, schedules eligible tasks, executes independent 
tasks concurrently, tracks state, retries failures, and exposes 
execution progress through an API and a CLI.

The project should begin as a modular monolith and evolve into 
independently deployable services only after the domain boundaries and 
failure modes are understood.

Example workflow

A video-processing workflow might look like this:

                    Upload
                       |
                    Validate
                       |
          +------------+------------+
          |            |            |
       Metadata     Transcode    Thumbnail
          |            |            |
          +------------+------------+
                       |
                    Publish

Tasks after Validate can run concurrently. Publish becomes eligible 
only after all its dependencies complete.

2. Learning outcomes

By completing the project, you should gain practical experience in:

Rust and asynchronous programming

- Ownership, borrowing, lifetimes, traits, generics, and error 
- handling.
- Future, async/await, and how futures are polled.
- Tokio runtime, tasks, JoinHandle, and JoinSet.
- Tokio channels: mpsc, oneshot, watch, and broadcast.
- select!, cancellation, timeouts, and graceful shutdown.
- Semaphore, Mutex, RwLock, and bounded channels.
- CPU-bound versus I/O-bound workloads and spawn_blocking.

Algorithms and data structures

- Adjacency lists, BFS, DFS, and graph traversal.
- Cycle detection and topological sorting.
- Kahn's algorithm and dependency resolution.
- DAG dynamic programming and critical-path analysis.
- Heaps, priority queues, hash maps, and hash sets.
- Reachability, strongly connected components, and dependency impact 
- analysis.
- Scheduling heuristics and, as an advanced extension, matching or 
- resource-allocation algorithms.

Backend and distributed systems

- REST API design, API versioning, pagination, authentication, and 
- authorization.
- SSE for live execution updates.
- gRPC for selected internal service contracts.
- Microservice boundaries and service-to-service communication.
- Pub/Sub, task queues, retries, acknowledgements, and dead-letter 
- handling.
- Idempotency, transactional outbox, eventual consistency, and 
- Saga-style compensation.
- Distributed tracing, metrics, structured logs, and failure recovery.

GCP and infrastructure

- Cloud Run, Cloud Tasks, Pub/Sub, GKE, Cloud SQL, and Cloud Storage.
- Secret Manager, IAM, Cloud Logging, and Cloud Monitoring.
- Artifact Registry, Cloud Build, Docker, and Terraform.
- Horizontal scaling, health checks, deployment strategies, and 
- operational monitoring.

3. Proposed architecture

Logical architecture

                     FlowForge CLI
                          |
                    HTTPS / REST
                          |
                GCP Load Balancer
                          |
                    API Gateway
                          |
                 Axum API service
                          |
             +------------+------------+
             |                         |
       Workflow module           Execution module
             |                         |
             +------------+------------+
                          |
                    PostgreSQL
                          |
                    Outbox relay
                          |
                       Pub/Sub
                   /      |       \
                  /       |        \
          Worker service  Audit  Notification
                  |
             Cloud Tasks
        (delayed/scheduled work)

      Cloud Storage: task artifacts and larger outputs
      Cloud Logging/Monitoring: logs, metrics and alerts
      OpenTelemetry: traces across service boundaries

This is a logical view, not a requirement to deploy every box as a 
separate service immediately.

Suggested service boundaries

---

Component                           Responsibilities

---

API Gateway / API service           Public API, authentication, 
validation, rate limiting, SSE

Workflow service                    Workflow definitions, versions, 
graph validation

Execution service                   Execution lifecycle, scheduler, 
task state transitions

Worker service                      Executes task types and reports 
outcomes

Notification service                Webhooks and notification delivery

Audit consumer                      Records important domain events


Start with these as modules in one Rust application. Extract a service 
when independent scaling, deployment, security, or failure isolation 
justifies it.

4. API design

Design the API around resources and stable contracts.

---

Method                  Endpoint                          Purpose

---

POST                  /v1/workflows                   Create a workflow

GET                   /v1/workflows                   List workflows

GET                   /v1/workflows/{id}              Retrieve a workflow

PUT                   /v1/workflows/{id}              Update a workflow

POST                  /v1/workflows/{id}/executions   Start an execution

GET                   /v1/executions/{id}             Get execution status

GET                   /v1/executions/{id}/tasks       List task statuses

POST                  /v1/executions/{id}/cancel      Request cancellation

GET                   /v1/executions/{id}/events      Stream execution events 
using SSE


API concerns to implement

- Consistent error format and meaningful HTTP status codes.
- Request validation and clear validation errors.
- API versioning.
- Pagination, filtering, and stable sorting.
- Authentication and authorization.
- Idempotency keys for execution creation.
- Optimistic concurrency control for workflow updates.
- Rate limiting and request timeouts.
- OpenAPI documentation.
- Correlation IDs propagated across services.

5. CLI as the first client

Build a Rust CLI before building a web dashboard. The CLI should use 
only documented APIs, keeping it independent of backend implementation 
details.

Example commands:

# Create a workflow from a JSON definition
flowforge workflow create video-processing.json

# List workflows
flowforge workflow list

# Start an execution
flowforge run video-processing

# Inspect an execution
flowforge execution get ex-123

# Stream live execution events
flowforge execution watch ex-123

# Cancel an execution
flowforge execution cancel ex-123

Suggested libraries:

---

Need                                Library

---

CLI arguments                       clap

HTTP client                         reqwest

Async runtime                       tokio

JSON                                serde

SSE client                          eventsource-stream or an 
equivalent maintained SSE client

Terminal UI (optional)              ratatui

Error handling                      thiserror and anyhow


6. SSE, WebSockets, and communication choices

Use REST for commands and resource queries, and Server-Sent Events (SSE) 
for live execution updates.

Why SSE first?

Execution progress is primarily server-to-client communication. SSE uses 
HTTP, supports event IDs, and has browser reconnection support. A CLI 
can also consume an SSE stream.

Example:

id: 101
event: workflow.started
data: {"execution_id":"ex-123"}

id: 102
event: task.started
data: {"task_id":"task-1"}

id: 103
event: task.completed
data: {"task_id":"task-1","duration_ms":1200}

id: 104
event: workflow.completed
data: {"execution_id":"ex-123"}

Important SSE engineering requirements: - Persist events so clients can 
replay after disconnects. - Support Last-Event-ID or an equivalent 
cursor. - Define ordering guarantees, at least per execution. - Send 
heartbeats where appropriate. - Handle slow clients and bounded 
buffering. - Authorize access to each execution stream.

Use WebSockets only if a later feature needs genuinely bidirectional, 
interactive sessions, such as live debugging or collaborative editing.

These components solve different problems

---

Component                           Responsibility

---

API Gateway                         API entry point, routing and policy 
enforcement

Load balancer                       Distributes incoming 
connections/requests across healthy 
instances

Pub/Sub                             Distributes events between backend 
components

Cloud Tasks                         Delivers targeted HTTP tasks with 
scheduling and retry controls

SSE                                 Streams server-to-client updates to 
a connected client


Do not confuse a client-facing SSE stream with internal event 
distribution. They are separate parts of the architecture.

7. Graph and DAG engine

A workflow is a directed graph: - Vertex: a task. - Directed edge 
A -> B: task B depends on task A. - DAG: a directed graph with no 
cycles.

Core graph features

---

Algorithm / concept                 Use in FlowForge

---

Adjacency list                      Store dependency edges

BFS / DFS                           Traverse dependencies

Cycle detection                     Reject invalid workflow definitions

Topological sort                    Produce a valid dependency order

Kahn's algorithm                    Find tasks whose dependencies are 
satisfied

Reachability                        Find downstream tasks affected by a 
change

Strongly connected components       Diagnose cycles in richer 
dependency graphs

Priority queue                      Choose among eligible tasks using a 
scheduling policy


A simple initial representation:

struct Graph {
    adjacency: Vec<Vec<usize>>,
}

A production workflow model will likely use stable task IDs and maps 
rather than assuming task IDs are dense integer indices.

Topological scheduling

Kahn's algorithm is a natural starting point:

1. Calculate each task's indegree (number of unfinished dependencies).
2. Put all zero-indegree tasks into a ready queue.
3. Select an eligible task for execution.
4. When it completes, decrement the indegree of its dependents.
5. Add newly zero-indegree tasks to the ready queue.
6. If not all vertices can be processed, the graph contains a cycle.

In a real workflow engine, distinguish graph validation from runtime 
readiness. A task can be topologically eligible but still be blocked by 
concurrency limits, resource quotas, or retry policy.

8. Dynamic programming and scheduling

DP should be used where it naturally solves an optimization problem, not 
inserted artificially.

Critical path

For each task v, let duration(v) be its estimated duration. For a 
DAG, the earliest finish time can be calculated in topological order:

finish[v] = duration[v] + max(finish[u] for each predecessor u)

The maximum finish time among terminal tasks gives the estimated 
workflow completion time, assuming unlimited resources and fixed task 
durations.

Example:

A (2 sec)
   |
   +----> B (5 sec) ----+
   |                    |
   +----> C (3 sec) ----+----> D (2 sec)

Paths: - A -> B -> D = 9 seconds - A -> C -> D = 7 seconds

The critical path is A -> B -> D, with a duration of 9 seconds.

Further optimization exercises

---

Problem                             Technique

---

Longest path in a DAG               Dynamic programming over 
topological order

Earliest start / finish             DAG dynamic programming

Minimum-cost path in a DAG          DAG shortest-path DP

Task priority                       Critical-path heuristics

Resource-constrained scheduling     Scheduling heuristics; advanced 
optimization

Worker-to-task assignment           Bipartite matching in suitable 
formulations


Important: resource-constrained scheduling can become computationally 
difficult. Start with practical heuristics rather than promising a 
universally optimal schedule.

9. Tokio execution runtime

Build the execution engine in stages. This is where Rust async 
programming, futures, concurrency, and worker design become practical.

Stage A --- Sequential execution

- Execute one task at a time.
- Learn async/await, Future, error propagation, and timeouts.
- Understand what an async function returns and how the runtime polls 
- it.

Stage B --- Concurrent execution

- Execute independent DAG nodes concurrently.
- Use JoinSet to manage a changing set of tasks.
- Use Semaphore to cap in-flight work.
- Use bounded mpsc channels for internal queues.
- Use select! for cancellation and competing events.

Illustrative concurrency limiter:

use std::sync::Arc;
use tokio::sync::Semaphore;
use tokio::task::JoinSet;

async fn execute_tasks(tasks: Vec<Task>) {
    let permits = Arc::new(Semaphore::new(10));
    let mut jobs = JoinSet::new();

    for task in tasks {
        let permits = Arc::clone(&permits);

        jobs.spawn(async move {
            let _permit = permits.acquire_owned().await?;
            execute_task(task).await
        });
    }

    while let Some(result) = jobs.join_next().await {
        // Handle task errors and join errors.
        // A production scheduler must also update durable task state.
        let _ = result;
    }
}

This is a teaching sketch, not the complete DAG scheduler. In 
particular, it launches all supplied tasks; the real scheduler should 
only dispatch tasks whose dependencies have completed and should bound 
queued work as well as running work.

Stage C --- Worker pool

Build: - Bounded work queues. - A fixed number of worker loops. - 
Graceful shutdown. - Cooperative cancellation. - Per-task timeouts. - 
Retry policies. - Backpressure when producers outpace consumers.

Stage D --- Distributed workers

Move task execution across processes and machines: - Pub/Sub delivery. - 
Duplicate message handling. - Idempotent task effects. - Leases or 
claims for task ownership where needed. - Worker crash recovery. - 
Durable state transitions. - Horizontal scaling.

Async concurrency versus CPU parallelism

Async is especially useful for I/O-bound work. It does not automatically 
make CPU-heavy work parallel. Use an appropriate blocking or CPU worker 
strategy for expensive computation, and measure rather than assuming.

10. Messaging and reliability

Use Pub/Sub for asynchronous event distribution and Cloud Tasks for 
targeted scheduled work where its delivery model fits.

Example event flow

1. Execution service commits a task state transition and an outbox 
2. record in one database transaction.
3. An outbox relay publishes the event to Pub/Sub.
4. Worker consumers receive task messages.
5. A worker claims or validates the task, executes it, and persists the 
6. result.
7. The service publishes a completion event.
8. The scheduler marks dependent tasks ready.

Reliability concepts

---

Concept                             Why it matters

---

At-least-once delivery              Messages may be delivered more than 
once

Idempotency                         Repeated delivery should not repeat 
side effects

Transactional outbox                Avoid losing events between 
database commit and publish

Retry with exponential backoff and  Recover from transient failures 
jitter

Dead-letter handling                Isolate messages that repeatedly 
fail

Timeouts                            Bound stalled operations

Leases / claims                     Coordinate ownership of work

Event versioning                    Evolve message contracts safely

Event replay                        Rebuild or inspect state from 
persisted events, if designed for 
it


Do not claim exactly-once execution simply because a broker offers 
deduplication features. Design for duplicate delivery and idempotent 
effects.

11. GCP services and their roles

GCP service            Project use

---

Cloud Run              Deploy stateless APIs and suitable event-driven services 
Pub/Sub                Backend event distribution 
Cloud Tasks            Targeted HTTP tasks, delayed delivery, retries 
GKE                    Kubernetes-based worker workloads and orchestration learning 
Cloud SQL              Managed PostgreSQL for durable state 
Cloud Storage          Task artifacts and larger outputs 
API Gateway            Managed API exposure and policies 
Cloud Load Balancing   Distribute traffic to supported backends 
Secret Manager         Store credentials and secrets 
IAM                    Service identities and least-privilege permissions 
Cloud Logging          Centralized logs 
Cloud Monitoring       Metrics, dashboards, alerts 
Artifact Registry      Store container images 
Cloud Build            Build and deployment automation 
Terraform              Infrastructure as code

Do not deploy everything to GKE just to use Kubernetes. Compare Cloud 
Run and GKE based on workload requirements, operational complexity, 
scaling behavior, and cost.

12. Scaling and performance experiments

Build a repeatable benchmark harness. Record throughput, queue depth, 
task latency, error rate, CPU/memory usage, and resource consumption.

Experiment                             What it teaches

---

10, 100, and 1,000 concurrent tasks    Concurrency behavior 
Increase worker count                  Horizontal scaling 
Increase task arrival rate             Queue buildup and saturation 
Slow down task handlers                Backpressure 
Kill a worker during execution         Crash recovery 
Restart the execution service          Durable state recovery 
Deliver duplicate messages             Idempotency 
Cancel active workflows                Cooperative cancellation 
Mix CPU-heavy and I/O-heavy tasks      Runtime and workload isolation 
Compare bounded and unbounded queues   Memory safety under load

Build a basic autoscaling controller using queue depth and processing 
latency as signals, then compare it with platform-native scaling.

13. Recommended Rust stack

Area             Technology

---

HTTP API         Axum 
Async runtime    Tokio 
gRPC             Tonic 
Database         PostgreSQL + SQLx 
Serialization    Serde 
CLI              Clap 
HTTP client      Reqwest 
API schema       OpenAPI 
Observability    OpenTelemetry 
Testing          cargo-nextest, integration tests 
Containers       Docker 
Infrastructure   Terraform 
Deployment       Cloud Run and GKE

Keep dependencies deliberate. Prefer learning the underlying concepts 
before adding a framework for every subsystem.

14. Implementation roadmap

Phase 1 --- Local core engine

- Define workflow and task schemas.
- Implement graph representation.
- Validate unknown dependencies and cycles.
- Implement topological sorting.
- Build a sequential executor.
- Persist workflow definitions and executions in PostgreSQL.
- Add unit and integration tests.

Exit criterion: A valid workflow can execute locally and its state 
survives process restart.

Phase 2 --- API and CLI

- Build Axum REST endpoints.
- Add request validation and consistent errors.
- Add workflow and execution commands to the CLI.
- Add authentication and authorization basics.
- Document the API with OpenAPI.

Exit criterion: The CLI can create, start, inspect, and cancel 
workflows through the API.

Phase 3 --- Async and concurrent runtime

- Introduce Tokio task management.
- Run independent DAG nodes concurrently.
- Add bounded queues and semaphore limits.
- Add task timeouts and cancellation.
- Implement graceful shutdown.
- Add tests for dependency ordering and concurrent execution.

Exit criterion: Independent tasks run concurrently without violating 
dependencies or configured concurrency limits.

Phase 4 --- Scheduling and graph optimization

- Implement critical-path calculation.
- Add task priority policies.
- Add downstream impact analysis.
- Benchmark large workflow graphs.
- Explore resource-aware scheduling heuristics.

Exit criterion: The scheduler can explain why a task is ready, 
blocked, or prioritized.

Phase 5 --- Event-driven execution

- Introduce Pub/Sub.
- Add transactional outbox.
- Implement idempotent consumers.
- Add retry and dead-letter handling.
- Persist execution events.
- Expose SSE with replay support.

Exit criterion: Duplicate delivery and service restarts do not 
corrupt workflow state.

Phase 6 --- Distributed services

- Extract service boundaries deliberately.
- Add service-to-service authentication.
- Add Cloud Tasks for appropriate delayed or targeted work.
- Deploy suitable services to Cloud Run.
- Introduce GKE workers where there is a clear reason.

Exit criterion: Services can be deployed and scaled independently 
with observable failure behavior.

Phase 7 --- Production engineering

- Add distributed traces and metrics.
- Add dashboards and alerts.
- Add load and fault-injection tests.
- Add Terraform and CI/CD.
- Document operational runbooks and architecture decisions.

Exit criterion: You can demonstrate system behavior under load, 
failure, recovery, and deployment.

15. Testing strategy

Test behavior at several levels:

- Unit tests for graph algorithms, state transitions, retry 
- calculations, and validation.
- Property-based tests for graph invariants and scheduler correctness.
- Integration tests using a real PostgreSQL instance.
- Contract tests for API and event schemas.
- Concurrency tests for races, duplicate delivery, and cancellation.
- End-to-end tests for CLI-to-worker execution.
- Load tests for throughput and saturation.
- Failure tests that terminate workers or services at deliberate 
- points.

Useful invariants: - A task never starts before all required 
dependencies have completed successfully. - A task cannot transition 
from a terminal state back to running without an explicit retry 
policy. - A workflow with a cycle is rejected. - The configured 
concurrency limit is never exceeded. - Duplicate messages do not 
duplicate committed task effects. - A restart can recover all 
non-terminal executions from durable state.

16. Architecture decisions worth documenting

Create short Architecture Decision Records (ADRs) for: 1. Why the 
project starts as a modular monolith. 2. Why REST is used for public 
commands and queries. 3. Why SSE is used for execution updates. 4. When 
Pub/Sub versus Cloud Tasks is appropriate. 5. How task idempotency is 
represented. 6. How the transactional outbox works. 7. How task 
ownership and retries work. 8. Why a workload runs on Cloud Run or GKE. 
9. How workflow versioning affects existing executions. 10. What 
ordering guarantees the system provides.

17. Scope control: what not to build initially

Avoid: - A full web dashboard before the engine works. - A 
general-purpose workflow language or compiler. - A custom message 
broker. - A custom Kubernetes scheduler. - Prematurely splitting every 
module into a microservice. - Complex optimal scheduling before a 
correct basic scheduler exists. - Promising exactly-once execution 
across distributed systems.

The goal is a working, observable, reliable workflow platform---not 
recreating every feature of Temporal.

18. Definition of done

A strong portfolio release should demonstrate:

- A CLI that defines, starts, inspects, watches, and cancels 
- workflows.
- A documented REST API and SSE event stream.
- A DAG engine with cycle detection and topological scheduling.
- Concurrent execution with bounded worker capacity.
- Critical-path analysis.
- Durable workflow and task state.
- Pub/Sub-based event distribution.
- Idempotent processing and an outbox.
- Retry, timeout, cancellation, and recovery behavior.
- Deployment on GCP using Cloud Run and/or GKE for justified 
- workloads.
- Terraform, CI/CD, logs, metrics, and distributed traces.
- Benchmarks and documented failure experiments.

Final recommendation

Treat FlowForge as two connected engineering projects:

1. The workflow engine - Rust systems programming. - Futures and 
Tokio. - Graphs, DAGs, and DP. - Scheduling, worker pools, and 
concurrency.

2. The distributed platform - API design and microservices. - 
Pub/Sub and Cloud Tasks. - Cloud Run and GKE. - Reliability, scaling, 
observability, and infrastructure.

Build the engine first, then distribute it. That sequence teaches not 
only how to use cloud services, but why the underlying systems need 
queues, concurrency limits, durable state, retries, and coordination in 
the first place.