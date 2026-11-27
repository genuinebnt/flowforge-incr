# 50: A bytecode VM

**Goal:** the same language, compiled. DSL batch 2 of 4.

```sh
flowforge disassemble examples/video-processing.flow
```

## What moved

| | Tree-walker | Compiler + VM |
|---|---|---|
| Structure | followed at run time | turned into instruction order |
| Variables | looked up by name | numbered slots |
| Unknown names | found when reached | found before running |

## The invariant that makes it work

**Each expression leaves exactly one value on the stack, and each statement
leaves none.** The VM trusts the compiler on this.

## Measured

One run on an Apple M4 Pro, a program of 500 arithmetic statements, execution
only: the VM took about 22 µs against 50 µs, and allocated 17 KB against 91 KB.
Run `go test ./internal/dsl/ -run '^$' -bench Execute -benchmem` yourself.

## The most useful test in this step

The tree-walker stays as an **oracle**. `TestDifferential` runs 20,000 random
programs through both and requires identical results or identical errors.
`FuzzDifferential` does the same with fuzzed input.

## Port note

An enum instruction type carrying its operand is natural in Rust. Measure it
against a packed byte encoding before choosing.
