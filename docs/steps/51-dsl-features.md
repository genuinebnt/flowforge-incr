# 51: A fuller language

**Goal:** describe repetitive workflows briefly. DSL batch 3 of 4.

```
fn deploy(region) {
  let push = task("push-" + region, 400ms, after: [build], retries: 2)
  return task("verify-" + region, 150ms, after: [push])
}
for region in ["eu", "us"] { deploy(region) }
```

## Added

Booleans, comparisons, `&& || !`, `%`, `if`/`else`, `for`, assignment,
functions with recursion, indexing, durations (`ms s m h`), `len`, `append`,
`range`, `str`, and named options on `task`: `after`, `retries`, `backoff`,
`timeout`, `weight`, `fail`.

## Design choices to understand

- **A duration is not a number.** `2s + 5` is an error.
- **Lists never change.** `append` returns a new one, so nothing changes behind
  your back.
- **No `while`.** A `for` over a list that already exists always ends. Recursion
  can still run away, so it is bounded.
- **Fuel** meters loop turns, calls, the size of every new value and items
  compared. Counting only steps is not enough: study the hostile programs in
  `features_test.go`, especially the exponential comparison.
- **Functions see only what is above them**, and cannot change outer variables.

## In the VM

Control flow became jumps, patched once the target is known. A call pushes a
frame instead of recursing in Go.

## What differential testing is for

While writing this step, the two implementations disagreed about scope: the
interpreter let a function see variables that merely existed when it was
**called**. The fix was lexical scoping in the interpreter.
`TestFunctionScopeIsLexical` keeps it fixed.

## Still dynamic

`let x = 1 + "a"` inside a branch that never runs is accepted. Step 52 ends that.
