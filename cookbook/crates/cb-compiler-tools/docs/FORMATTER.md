# The PEBBLE formatter

`pebble_tools::fmt::format(&str) -> Result<String, FormatError>`; CLI `pebble-tools fmt FILE [--check]`. Line width 100, indent 4 spaces.

## Pipeline

1. `pebble::syntax::parse` gives the AST and the comment side table (comments are not tokens).
2. `fmt/build.rs` walks the AST **in source order** and builds a `Doc`.
3. `fmt/doc.rs` prints the `Doc` at the target width.
4. Safety net: the output is parsed again; if it has errors or a different comment count, `FormatError::Internal` is returned instead of damaged text.

## Broken input

A file with any lexer or parser error returns `FormatError::Syntax(diagnostics)`; nothing is written. The alternative (best effort, error regions kept verbatim) would let the formatter move code the user is still typing around; editors already show the diagnostics. The LSP answers formatting requests on such files with error -32803 (RequestFailed).

## The document algebra

```text
Doc = Nil | Text(s) | Line | SoftLine | HardLine | BreakParent
    | Concat([Doc]) | Nest(n, Doc) | Group(Doc) | IfBreak(broken, flat)
```

`Group` is the only choice. The printer tries the group flat; if everything up to the next possible line break (including text after the group) fits in the remaining columns it stays flat, otherwise its direct `Line`/`SoftLine` become newlines, and nested groups decide again. `Line` is a space when flat, `SoftLine` nothing. `HardLine` is always a newline and `BreakParent` is invisible but makes every enclosing group break; both make `fits` fail, which is how a `//` comment forces its list onto separate lines. `IfBreak(",", "")` gives trailing commas only in the broken layout. Indentation is written lazily so blank lines never contain spaces.

Layout rules: calls, arrays, tuples, struct literals, parameter lists and struct/enum bodies are groups with `SoftLine`/`Line` inside `Nest(4)`; operator chains of one precedence level form one group that breaks before every operator; `let x = value` keeps the value on the `=` line when it can break itself (call, struct literal, `if`, `match`, ...) and otherwise breaks after `=`; blocks are always multi-line except `if`/`else` and match-arm blocks holding only a tail expression (`{ x }`) that fit; `match` arms are one per line; a block-bodied arm has no trailing comma. Parentheses are never added or removed (the AST keeps `Paren` nodes), so precedence cannot change. Literals are copied from the source (`1_000`, escapes). Top-level items are separated by exactly one blank line (consecutive `const`s keep the source spacing).

## Comment attachment

The builder holds a cursor into the comment table that only moves forward.

| Kind | Rule |
|------|------|
| leading | Before an item, statement, field, variant, parameter, argument or arm: every not-yet-printed comment that ends before it goes on its own line(s) above it. |
| trailing | A comment that starts on the line where an element ends, before the next element or the closing delimiter, stays on that line (`let x = 1; // why`). A line comment forces the surrounding group to break. |
| dangling | Comments left before a closing `}`, `)` or `]` (including inside an empty block) are printed last, inside the delimiters. |
| leftover | A comment in a position the builder does not visit (inside a type, between `}` and `else`) is printed by the next leading/dangling flush, i.e. it moves down to the next sensible place. |

Blank lines between statements, fields, variants and arms are preserved but collapsed to at most one; blank lines after `{` or before `}` are dropped. Because the cursor never moves backwards and everything left is flushed at the end of the module, comments cannot be lost or reordered. `//` comment trailing whitespace is trimmed; block comment text (even multi-line) is verbatim.

## Idempotence

Layout depends only on the AST, comment positions relative to elements, and blank-line counts; all three are reproduced by the output. The one trap found by the property tests: choosing the compact `{ tail }` block form must not depend on whether a *leftover* comment gets flushed inside the block, so the builder tries the compact form on a scratch cursor and falls back when it consumed a comment.

## Range formatting

Layout is global (a line's indent depends on its ancestors), so `rangeFormatting` formats the whole file, reduces the difference to one minimal edit (common prefix/suffix trimmed) and returns it only if it touches the requested range.
