# Stage 4: Dangling references and duplicates

**Goal:** after parsing, check the workflow makes sense.

## Where this fits
This is the second validation layer: JSON can have the right *shape* and still be meaningless. Later the API will
return these as 422-style validation errors, and the scheduler will assume this layer already ran.

## Why it matters
A task that depends on an id that does not exist would wait forever, and the engine would sit idle with no
explanation. Rejecting that when the workflow is *submitted* is far cheaper than debugging a stuck run at 3am.

## Concepts you will meet
- **HashSet / HashMap:** O(1) average membership tests. Prefer them over scanning a `Vec` for each lookup.
- **Two-pass validation:** you cannot check a reference until every definition has been seen, so collect first, check second.
- **Errors that carry data:** `UnknownDependency(String)` lets the message name the culprit; messages without
  specifics are hard to act on.
- **Report one vs all errors:** a design choice (see Rust craft below).

## Background
A file can be well-formed JSON and still be nonsense: a task may depend on an id that does not exist, or
two tasks may share an id. Parsing (shape) and validation (meaning) are separate steps.

## Your task
`validate` fails with exit 1 and:
- `unknown dependency: <id>` when a dependency names no task (stderr must contain `unknown dependency` and the id)
- `duplicate task: <id>` when two tasks share an id (contain `duplicate` and the id)

## How to approach it
1. Decide what ids you need to remember. 2. Pass one: build that collection and catch duplicates. 3. Pass two:
check every dependency against it. 4. Add two variants to your error enum and make sure the message text contains the
phrases the tests look for.

## Tests (`./ff test 4`)
Valid references pass; unknown dependency named; duplicate named; a 300-task chain with one bad edge.

## Hints
### Hint 1
What data structure answers "have I seen this id?" in O(1)?
### Hint 2
Two passes: first collect all ids (detecting duplicates), then check every dependency against that set.
### Hint 3
```
ids = empty set
for t in tasks: if !ids.insert(t.id) -> Duplicate(t.id)
for t in tasks: for d in t.depends_on: if !ids.contains(d) -> Unknown(d)
```
Your error enum grows two variants. Bonus: what should the error carry?

## Reading
- https://doc.rust-lang.org/std/collections/struct.HashSet.html

## Rust craft
**Errors that carry data and read well.** The API Guidelines say error messages should be concise, lowercase,
without trailing punctuation (C-GOOD-ERR): https://rust-lang.github.io/api-guidelines/interoperability.html#error-types-are-meaningful-and-well-behaved-c-good-err.
See how dtolnay/thiserror formats fields into messages: https://github.com/dtolnay/thiserror.
**Exercise:** should `validate` report the *first* problem or *all* problems? Argue both sides, then pick one.
(Compilers report many errors; BurntSushi's `regex-syntax` returns one with a span. Skim
https://github.com/rust-lang/regex for how errors point at where the problem is.)

## Cookbook
Runnable examples in `cookbook/` for this stage: error_enum (errors that carry data), collections_tour (HashSet/HashMap tour), diagnostics_spans (diagnostics with spans), dp_edit_distance (edit distance: "did you mean?"). Full list: `cookbook/INDEX.md`. Run with `cd cookbook && cargo run --release --example <name>`.
They use other domains on purpose: learn the technique, then apply it to FlowForge yourself.
