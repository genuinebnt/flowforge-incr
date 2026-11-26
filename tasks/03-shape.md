# Stage 3: The schema

**Goal:** accept exactly the files that match the schema; reject everything else as `invalid`.

## Where this fits
The JSON schema is your public contract. The REST API (stage 15) will accept the same documents, so what you
accept or reject here defines the product's behavior.

## Why it matters
"Parse, don't validate": convert untyped input into a precise type at the edge, then the rest of the program
never re-checks it. If `duration_ms` is a `u64`, no later code can ever see a negative duration.

## Concepts you will meet
- **Integer types:** `u64` is unsigned, so serde refuses `-5` for free.
- **Defaults:** `#[serde(default)]` fills in a missing field using `Default::default()` (an empty `Vec` here).
- **Strictness:** by default serde ignores unknown fields, so a typo like `depend_on` is silently dropped. Decide whether
  you want `deny_unknown_fields` and why.
- **Newtypes (optional now):** `TaskId(String)` prevents mixing ids with other strings.

## Background
`depends_on` may be omitted. `id` is required and a string. `duration_ms` is a non-negative integer.
If your types are right, serde enforces most of this for free: that is *making invalid states
unrepresentable*.

## Your task
- Missing `depends_on` means no dependencies.
- Missing `id`, wrong types, a negative duration, or a top-level array are all rejected with `invalid`.

## How to approach it
1. Run the stage's tests and read which inputs fail. 2. For each one ask: "can I make the type reject it?" before
writing any `if`. 3. Only add manual checks for rules types cannot express.

## Tests (`./ff test 3`)
Optional `depends_on`, missing id, negative duration, and four wrong-type documents.

## Hints
### Hint 1
Which integer type cannot be negative?
### Hint 2
Search serde's `#[serde(default)]` field attribute.
### Hint 3
Nothing more to add: the work is choosing the right field types.

## Reading
- https://serde.rs/field-attrs.html

## More reading
- "Parse, don't validate": https://lexi-lambda.github.io/blog/2019/11/05/parse-don-t-validate/

## Rust craft
**Make invalid states unrepresentable.** The Rust API Guidelines call out newtypes for static guarantees
(C-NEWTYPE): https://rust-lang.github.io/api-guidelines/type-safety.html. Ask yourself: should `id` stay a
`String` everywhere, or become `TaskId(String)`? What bugs would a newtype prevent in stage 4 (mixing a task id
with a workflow name)? Look at how serde handles unknown/extra fields and read about `deny_unknown_fields`:
https://serde.rs/container-attrs.html. Decide whether typos like `"depend_on"` should be silently ignored.

## Cookbook
Runnable examples in `cookbook/` for this stage: serde_defaults (defaults, strictness), newtype_ids (newtype ids), common_traits (common traits), conversions (conversions), ndjson_serde (serde enums). Full list: `cookbook/INDEX.md`. Run with `cd cookbook && cargo run --release --example <name>`.
They use other domains on purpose: learn the technique, then apply it to FlowForge yourself.
