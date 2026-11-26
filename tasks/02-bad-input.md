# Stage 2: Fail like a grown-up

**Goal:** bad input never panics. Errors go to stderr and exit code 1.

## Where this fits
A real orchestrator runs for days and runs many users' workflows. This stage teaches the error handling style
everything later depends on: the API (stage 15) will turn the same errors into HTTP status codes instead of exit codes.

## Why it matters
A panic in a long-running service can take down every workflow it is running. Users make mistakes constantly:
wrong path, half-written file, hand-edited JSON. Good tools explain the mistake and exit cleanly, so scripts and
CI can react to the exit code.

## Concepts you will meet
- **`Result<T, E>`:** a function that can fail returns either `Ok(value)` or `Err(error)`. Failure is a value,
  not an exception.
- **The `?` operator:** "if this is an `Err`, return it from the current function (converting the error type with
  `From`), otherwise unwrap the `Ok`." It replaces nested `match` blocks.
- **panic vs error:** panic means *our* bug (broken invariant); errors mean the *world* misbehaved (bad input).
- **Exit codes and streams:** exit 0 = success, non-zero = failure. Results go to stdout, diagnostics to stderr, so
  `flowforge order f.json | head` never mixes error text into the data.
- **Error enums:** one `enum` listing every way the program can fail; `thiserror` writes the boilerplate (`Display`,
  `From`) for you.

## Background
Users give you missing files, truncated files, and garbage. A panic (exit 101) is a bug in your program,
not the user's mistake. Rust makes you handle this with `Result`.

## Your task
- No path argument: print usage to stderr, exit 1.
- File missing: stderr names the path, exit 1.
- Invalid JSON or an empty file: stderr contains the word `invalid`, exit 1.
- stdout stays empty on every error.

## How to approach it
1. List the failure cases (read the Tests section). 2. Make an error enum with one variant each. 3. Move your
logic into `fn run(args) -> Result<(), Error>` using `?`. 4. Make `main` call `run` and convert `Err` into a printed
message plus exit code 1. Remove every `unwrap()` that touches user input.

## Tests (`./ff test 2`)
Four cases: no argument, missing file, malformed JSON, empty file.

## Hints
### Hint 1
How many different things can go wrong? What if they were all one type?
### Hint 2
Make an error `enum` with `thiserror`. `#[from]` lets `?` convert I/O and serde errors for you.
`fn main() -> ExitCode` lets you choose the exit code.
### Hint 3
```
fn run(args) -> Result<(), Error>      // all logic, uses ?
fn main() -> ExitCode { match run() { Ok => 0, Err(e) => eprintln(e); 1 } }
```

## Reading
- https://doc.rust-lang.org/book/ch09-00-error-handling.html
- https://docs.rs/thiserror
- https://doc.rust-lang.org/std/process/struct.ExitCode.html

## More reading
- `Result` and `?`: https://doc.rust-lang.org/book/ch09-02-recoverable-errors-with-result.html

## Rust craft
**Thin `main`, fat `run`.** ripgrep's `main` calls `run(...)`, which returns a `Result`, and `main` is the
only place that turns an error into an exit code (it even special-cases a broken pipe to exit 0):
https://github.com/BurntSushi/ripgrep/blob/master/crates/core/main.rs
Notice it uses `anyhow` because it's an application. Libraries (your engine) should expose a typed error
enum with `thiserror` so callers can match on it: https://github.com/dtolnay/thiserror and
https://github.com/dtolnay/anyhow. The classic essay on the reasoning behind it is BurntSushi's
https://blog.burntsushi.net/rust-error-handling/ (older, but the concepts of `From` + `?` still hold).
**Exercise:** after your tests pass, tell me why ripgrep returns exit code 2 for errors while we use 1.

## Cookbook
Runnable examples in `cookbook/` for this stage: error_enum (error enum + thin main), anyhow_context (anyhow context), error_chain_retryable (error chains, retryable), option_result_toolbox (Option/Result toolbox), drop_raii (Drop/RAII). Full list: `cookbook/INDEX.md`. Run with `cd cookbook && cargo run --release --example <name>`.
They use other domains on purpose: learn the technique, then apply it to FlowForge yourself.
