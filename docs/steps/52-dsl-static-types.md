# 52: Static types

**Goal:** reject type errors before anything runs. DSL batch 4 of 4. The
language reference is `docs/dsl.md`.

## Breaking changes from step 51

- `task("a", 400)` must be `task("a", 400ms)`.
- Parameters need types, and a function that returns a value needs `-> type`.

## Design

- **Bidirectional checking:** `infer` works out a type, `check` is told the type
  to expect. That is how `[]` gets one. Read the comment on `checker`.
- **Signatures first,** so recursion needs no special work.
- **"Does every path return?"** is a separate, deliberately strict analysis.
- The checker sits in `CompileBytecode`, so no public path can skip it.
- Run-time type checks remain, marked as **faults**.

## Testing a type system

Soundness is a sentence you can test: **if the checker accepts a program, running
it never reaches a fault.**

| Test | Guards against |
|---|---|
| `TestSoundness` | accepting something dangerous |
| `TestWellTypedProgramsAreAccepted` | being "safe" by rejecting everything |
| `TestRejectedBeforeRunning` | specific rules and their messages |
| `FuzzSoundness` | shapes the generator would not produce |

### A lesson worth keeping

The soundness test passed at once. But when holes were **planted** in the
checker on purpose, several survived: the program generator always ended
functions with a plain `return`, never passed a wrong type to a named option,
and never wrote a bad dependency list. A passing property test says only as
much as its generator explores. After the generator was extended, all nine
planted holes were caught. Plant a few in your own port.

## Further reading

- *Crafting Interpreters* does not cover static types. For bidirectional
  typing, search for Dunfield and Krishnaswami's survey "Bidirectional Typing".
- Next ideas: records, `const` evaluation of durations, better errors that show
  the source line, and a language server.
