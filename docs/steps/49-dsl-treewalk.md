# 49: A workflow language, walking the tree

**Goal:** describe workflows with a small program. This is DSL batch 1 of 4.

```
workflow("pipeline")
let build = task("build", 500)
task("test", 900, [build])
```

## The language so far

Numbers, strings, lists, `let`, `+ - * /`, and calls to `workflow` and `task`.
It is **dynamically typed**. One statement per line, `#` for comments.

`flowforge validate|order|compile x.flow`, and `workflow create x.flow`.

## The pipeline

| File | Stage |
|---|---|
| `lexer.go` | characters to tokens |
| `parser.go` | recursive descent, and Pratt parsing for operators |
| `interp.go` | evaluate the tree directly |
| `value.go` | what values and built-ins mean |

## Design choices

- The program runs **in the command line**. The server never runs user code.
- A program only produces a `Definition`. Validation is the same as for JSON.
- `task()` returns a value, so a misspelled dependency fails on its line.
- Nesting and operator chains are bounded, or hostile input would exhaust the
  stack.

## Read

- *Crafting Interpreters*, part II: https://craftinginterpreters.com/
- matklad on Pratt parsing:
  https://matklad.github.io/2020/04/13/simple-but-powerful-pratt-parsing.html
