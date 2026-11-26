# Stage 1: Hello, workflow

**Goal:** `flowforge validate <file>` reads a workflow file and prints how many tasks it has.

## Where this fits
Everything in FlowForge consumes a `Workflow` value: the validator, the scheduler, the executor, the API
and the CLI. This stage creates that value. Real engines (Temporal, Airflow, Argo) all start the same way: a
definition written as data, loaded into typed structures.

## Why it matters
Programs are easier to get right when they work with *types* instead of raw text. Once the JSON is a
`Workflow`, the compiler checks every later use of it. This is also your first contact with `serde`, the
library behind almost all Rust data handling.

## Concepts you will meet
- **serde derive:** `#[derive(Deserialize)]` generates parsing code *at compile time* from your struct
  definition. No reflection, no runtime schema. Field names in the struct must match JSON keys.
- **Structs as domain model:** name things after the problem (`Workflow`, `Task`), not after the JSON.
- **Program arguments:** `std::env::args()` yields the command line; the first item is the program name.
- **Cargo dependencies:** `cargo add` edits `Cargo.toml` for you; features like `derive` turn on optional code.

## Background
A workflow is a JSON list of tasks. Each task has an `id`, a `duration_ms`, and optionally the ids it
`depends_on`. Right now we only care that the file can be read into Rust values.

## Your task
1. `cargo add serde --features derive`, `cargo add serde_json`
2. Define Rust types for a workflow and a task.
3. Read the file named by the first CLI argument after `validate`, parse it, print `ok: <N> tasks`.

## Example
```
$ flowforge validate video.json
ok: 3 tasks
```

## How to approach it
1. Add the dependencies. 2. Write the two structs. 3. Get the path from the arguments. 4. Read the file into a
`String`. 5. Parse it into a `Workflow`. 6. Print the count. Use `unwrap()` for now; stage 2 removes it.
Keep parsing in a function that returns a `Workflow`; `main` just calls it.

## Tests (`./ff test 1`)
- one task prints `ok: 1 tasks`
- the count follows the file (0, 2, 5, 40 tasks)

## Hints
### Hint 1
Which fields does each JSON object have? Mirror them with a struct. What does `#[derive(Deserialize)]` give you?
### Hint 2
`std::env::args()`, `std::fs::read_to_string`, `serde_json::from_str::<T>`. Don't worry about errors yet.
### Hint 3
```
args -> path
text = read(path)
workflow = parse(text)
print "ok: {len(workflow.tasks)} tasks"
```

## Reading
- https://serde.rs/derive.html
- Rust Book ch. 12 (reading args and files): https://doc.rust-lang.org/book/ch12-00-an-io-project.html

## More reading
- serde_json docs: https://docs.rs/serde_json/latest/serde_json/

## Rust craft
**Separate data types from I/O.** Define your domain types (`Workflow`, `Task`) in their own module with no
file or CLI code in it. Look at how ripgrep's entry point only declares modules and delegates:
https://github.com/BurntSushi/ripgrep/blob/master/crates/core/main.rs (see the `mod` list at the top).
Also skim how serde-rs/serde keeps derive macros separate from the data format crates: https://github.com/serde-rs/serde

## Cookbook
Runnable examples in `cookbook/` for this stage: serde_defaults (serde), io_files_paths (files/paths/IO), modules_visibility (modules), ndjson_serde (serde enums, NDJSON). Full list: `cookbook/INDEX.md`. Run with `cd cookbook && cargo run --release --example <name>`.
They use other domains on purpose: learn the technique, then apply it to FlowForge yourself.
