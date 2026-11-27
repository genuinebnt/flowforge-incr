# The workflow language

A small, **statically typed** language that describes a workflow. It runs inside
the `flowforge` command and produces the same JSON you could write by hand.

```
workflow("deploy")

let regions = ["eu", "us", "ap"]
let build = task("build", 800ms, weight: 2)

fn deploy(region: string) -> task {
  let push = task("push-" + region, 400ms, after: [build], retries: 2, backoff: 100ms)
  return task("verify-" + region, 150ms, after: [push], timeout: 5s)
}

let verified: list[task] = []
for region in regions {
  verified = append(verified, deploy(region))
}

if len(verified) > 1 {
  task("announce", 100ms, after: verified)
}
```

`flowforge validate | order | compile | disassemble file.flow`, and
`flowforge workflow create file.flow`.

## Types

`int`, `duration`, `bool`, `string`, `task`, `list[T]`. There are no implicit
conversions. Function parameters and results are annotated. A variable takes its
type from its first value, and needs an annotation only when the value cannot
say, as with `[]`. A function without `-> type` returns nothing.

## Statements

```
let name = value          let name: type = value        name = value
if cond { } else if cond { } else { }
for item in list { }
fn name(p: type, ...) -> type { return value }
```

One statement per line. `#` starts a comment. Functions are declared at the top
level, can call themselves, see only what is declared above them and cannot
change outer variables.

## Operators

| Operator | Operands | Result |
|---|---|---|
| `+ - * / %` | int, int | int |
| `+ -` | duration, duration | duration |
| `* /` | duration, int (and int `*` duration) | duration |
| `+` | string, string | string |
| `< <= > >=` | two ints, durations or strings | bool |
| `== !=` | two values of one type | bool |
| `&& \|\| !` | bool | bool, short-circuit |

## Built-ins

| | |
|---|---|
| `workflow(name)` | name the workflow, exactly once |
| `task(id, duration, deps?, ...)` | declare a task, returns it |
| `len(list or string)` | length |
| `append(list, item)` | a new list; the old one is unchanged |
| `range(end)`, `range(start, end)` | list of ints |
| `str(value)` | text of a number, duration, bool, string or task |

Options of `task`: `after`, `retries`, `backoff`, `timeout`, `weight`, `fail`.
Dependencies are tasks or task ids.

## What the types guarantee

A program that passes the checker **never fails because a value has the wrong
type**. It can still fail on values: division by zero, overflow, an index out of
range, an option out of range, a duplicate task, a cycle, or the limits (work,
call depth 200, 100,000 items or bytes per value, 10,000 tasks).

This is tested, not proved.
