# The PEBBLE language server

`pebble-tools lsp` speaks JSON-RPC 2.0 over stdio with `Content-Length` framing, implemented on std + `serde_json` (`src/lsp/`). `lsp::Server` is a pure message processor (`process(Vec<Value>) -> Vec<Value>`) so it can be driven in-process; `lsp::serve` adds the stdio loop.

## Supported features

| Feature | Method | Notes |
|---------|--------|-------|
| lifecycle | `initialize`, `initialized`, `shutdown`, `exit` | requests before `initialize`: -32002; after `shutdown`: -32600; `exit` code 0 after `shutdown`, else 1 |
| errors | any | unknown method -32601, malformed JSON -32700 (id null), bad shape -32600, bad params -32602, cancelled -32800, handler panic -32603 |
| cancellation | `$/cancelRequest` | applies to requests queued in the same batch |
| document sync | `textDocument/didOpen`, `didChange`, `didClose`, `didSave` | FULL and INCREMENTAL (range edits in UTF-16 units, several per notification); `--sync=` picks what is advertised, both are always accepted; stale versions are ignored |
| diagnostics | `textDocument/publishDiagnostics` | UTF-16 ranges, severity, code, `source: pebble`, related information for secondary labels, notes/help appended, Unnecessary tag for unused/unreachable |
| hover | `textDocument/hover` | declaration and doc comment of the definition, `here:` instantiated type of generic calls, expression type, built-in docs |
| navigation | `definition`, `references` | via a sorted name table |
| rename | `prepareRename`, `rename` | edits every reference; understands shorthand `Point { x }` patterns; refuses keywords, bad identifiers, item name clashes and tuple-field names |
| outline | `documentSymbol` | hierarchical: struct fields, enum variants and their fields |
| completion | `completion`, `completionItem/resolve` | scope-aware locals/params/items/built-ins; fields and built-in methods after `.`; variants after `Enum::`; keyword snippets; resolve adds signature and doc comment; triggers `.` `:` |
| signature help | `signatureHelp` | user functions and built-ins, active parameter from commas at depth 0; triggers `(` `,` |
| semantic tokens | `semanticTokens/full` | legend: function, variable, parameter, type, enumMember, property, keyword, string, number, operator, comment; modifiers declaration, readonly, mutable, defaultLibrary, deprecated, unused; delta encoded, split per line |
| formatting | `formatting`, `rangeFormatting` | the formatter, one minimal edit; -32803 when the file has syntax errors |
| code actions | `codeAction` | quick fixes from compiler suggestions ("did you mean", parenthesise); `isPreferred` for machine-applicable ones |
| inlay hints | `inlayHint` | inferred `let` types, parameter names at call sites |
| folding | `foldingRange` | blocks, struct/enum bodies, `match`, comment runs |
| configuration | `workspace/didChangeConfiguration` | accepted with any payload and stored |

Not implemented: workspace symbols, semantic token ranges/deltas, multi-file projects (one file is one program), pull diagnostics, `$/progress`, lone-`\r` line endings (CRLF is handled).

## Design notes

* **Document store.** `HashMap<uri, Document { text, version, snapshot }>`. Edits apply to the text and drop the snapshot.
* **Analysis cache keyed by version.** A `Snapshot` (text, `LineIndex`, `pebble::Analysis`, sorted `NameTable`) is built lazily by the first request or diagnostics flush after an edit and reused by every later request until the next edit (`Server::analyses` counts builds; tests assert one build per burst).
* **Debounce / latest version wins.** Edits only mark a document dirty. `Server::process` handles a whole batch and publishes diagnostics once per dirty document at the end, for its newest text. `serve` forms batches from whatever the reader thread has queued and, when the batch holds only edits, waits up to 15 ms for more (the 15 ms window is a constant in `main.rs`). So 100 keystrokes in one batch cost one analysis and one `publishDiagnostics`.
* **UTF-16.** LSP columns count UTF-16 code units while the compiler uses byte offsets. Every conversion goes through `LineIndex::{offset_from_utf16, line_col_utf16}` in `snapshot.rs`; a column inside a surrogate pair rounds down, a column past the line end clamps to it.
* **Broken code.** Everything runs on the recoverable parser's tree. Completion after `.` falls back to the declared type of a variable receiver when the checker skipped the half-typed field access.
* **Robustness.** Each message runs under `catch_unwind`; `Server::internal_errors` stays 0 in the 5000-message fuzz test. Requests answer from the same thread, no locks.
* **Stack.** The checker recurses deeply on nested programs; `main` runs everything on a 256 MiB thread and tests use the same.

## Connecting an editor

Build once: `cargo build --release -p cb-compiler-tools` (binary `target/release/pebble-tools`).

**VS Code**: open `crates/cb-compiler-tools/editors/vscode` as an extension folder (`npm install`, then "Run Extension"). Setting `pebble.server.path` points at the binary.

**Neovim** (0.10+):

```lua
vim.filetype.add({ extension = { peb = 'pebble' } })
vim.api.nvim_create_autocmd('FileType', {
  pattern = 'pebble',
  callback = function(args)
    vim.lsp.start({ name = 'pebble', cmd = { 'pebble-tools', 'lsp' },
                    root_dir = vim.fs.dirname(args.file) })
  end,
})
```

**Helix** (`languages.toml`):

```toml
[language-server.pebble]
command = "pebble-tools"
args = ["lsp"]

[[language]]
name = "pebble"
scope = "source.pebble"
file-types = ["peb"]
comment-tokens = ["//", "///"]
block-comment-tokens = { start = "/*", end = "*/" }
indent = { tab-width = 4, unit = "    " }
language-servers = ["pebble"]
auto-format = true
```

## Tests

`tests/lsp_golden.rs` replays `tests/lsp/*.jsonl` transcripts (`{"->": request}` then the expected `{"<-": response}` lines, ids normalised; `BLESS=1` rewrites them). `tests/lsp.rs` holds the property tests listed in the README.
