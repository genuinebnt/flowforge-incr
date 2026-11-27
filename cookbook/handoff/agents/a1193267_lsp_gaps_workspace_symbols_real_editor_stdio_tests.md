# LSP gaps: workspace symbols, real editor/stdio tests, formatter

- Agent ID: `a1193267a3a75f21e` (type `general-purpose`, spawn depth 1)
- Ran 2026-11-26T02:49:42 to 2026-11-26T03:08:46 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-a1193267a3a75f21e.jsonl`

## Verified state after reboot (2026-11-26)

- `crates/cb-compiler-tools/tests/lsp_stdio.rs`: covered by crate check below
- `crates/cb-compiler-tools/tests/lsp_workspace.rs`: covered by crate check below
- `crates/cb-compiler-tools/tests/fmt_range.rs`: covered by crate check below

crate cb-compiler-tools tests: 4 FAIL lines in output, incl. fmt_range.rs (best_effort_invariants_on_mutated_programs :201, range_formatting_changes_only_the_covered_items :77) and lsp_golden.rs:57 transcripts_match.

"runs ok" means the binary exited 0 once. It does NOT mean the brief is complete.

## How to continue

1. Read the original brief below. It is the definition of done.
2. Compare each deliverable in it against the files on disk. Do not rewrite files that already satisfy it.
3. Fix the failures listed above first. A failing assertion may be a real bug: do not weaken it just to pass.
4. Write whatever is still missing, then run `./check.sh <name-prefix>` and report results truthfully.

### Names in the brief with no matching example file (automatic guess: may include function or crate names)

none

## Original brief and any follow-up messages (verbatim)

````text
You are closing the KNOWN GAPS of the Pebble tooling crate /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler-tools (lib `pebble_tools`, bin `pebble-tools`; read README.md and docs/LSP.md, FORMATTER.md, HIGHLIGHTING.md, src/ and tests/ first). It depends on crates/cb-compiler (lib `pebble`). ANOTHER AGENT is concurrently changing crates/cb-compiler (adding SSA/LICM, VM error spans and a module/import system with `analyze_project(entry, loader)` and cross-file SemanticIndex) so: do NOT edit crates/cb-compiler (a tiny additive public-API tweak is allowed only if strictly needed: re-read the file just before editing, keep it minimal, report it); keep your crate compiling against both the current and the changed API by isolating all pebble calls behind one adapter module (`src/analysis.rs`) so only that file needs updating when the other agent's work lands; a later pass will wire cross-file analysis. SCOPE: only crates/cb-compiler-tools. No new deps beyond serde_json. No `gen` identifiers. Verification: `cd /Users/genuinebasilnt/projects/flowforge/cookbook && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo test -q --release -p cb-compiler-tools` passes, no warnings.
FIX THESE GAPS:
1. EDITORS NOT TESTED. First `command -v code nvim vim hx helix emacs node npm python3` and report what exists (do not install anything). (a) A REAL STDIO TEST in Rust: spawn the built `pebble-tools lsp` binary as a child process, speak Content-Length framing over its stdin/stdout (initialize, open document with an error, expect diagnostics, hover, completion, rename, formatting, shutdown/exit with exit code 0), including partial-read framing (messages split at arbitrary byte boundaries and two messages in one write), huge payloads and a malformed header; no hang (timeouts in the test harness with kill on failure). (b) VS CODE EXTENSION: validate editors/vscode/package.json against the fields VS Code requires (name, publisher, engines.vscode, activationEvents/contributes.languages/grammars/configurationDefaults), check that every file referenced exists, that language-configuration.json and the TextMate grammar are valid JSON and that every scope name used by the grammar is a standard TextMate scope; if node exists, run `node --check` on extension.js and a mock-based test that simulates the vscode API enough to start the client with the right command/args (no vscode-languageclient dependency: either write the client glue with plain child_process or document the dependency in package.json without installing it); (c) if nvim or hx exist, run them HEADLESS against the server (e.g. `nvim --headless -u NONE` with a lua script that starts the client, opens a file, requests diagnostics/hover and exits, printing results; `hx --health` for language config validation) and capture real output; if they do not exist, provide ready-to-copy config snippets and a Python (stdlib only) script `scripts/lsp_smoke.py` that any user can run to check their setup, and say clearly in the docs which editors were really exercised and which were not.
2. WORKSPACE SYMBOLS and multi-document support: `workspace/symbol` (fuzzy ranking: prefix, camelCase/underscore subsequence, case-insensitive), workspace folders discovery (scan *.peb with a cap), `workspace/didChangeWatchedFiles`, per-document analysis cache keyed by version, `textDocument/documentHighlight`, `textDocument/selectionRange`, `callHierarchy` (incoming/outgoing from references), `typeDefinition`, `textDocument/references` with includeDeclaration, `semanticTokens/range` and `semanticTokens/full/delta` (result ids with a bounded cache); each with tests (golden transcripts under tests/lsp/ plus property tests such as fuzzy-match ordering invariants and delta-apply == full recompute on 500 random edits).
3. RANGE FORMATTING: real range formatting (format only the smallest enclosing item(s) of the range, preserving the rest byte-for-byte; property: text outside the covered node range is untouched, idempotent, semantics preserved), plus formatOnType for `}` and `;`. FORMATTER on syntax errors: best-effort mode that formats the error-free items and keeps error regions VERBATIM (document the rule), used by the LSP when the file does not parse; keep the strict mode for `pebble-tools fmt --check`. Lone `\r` and `\r\n` line endings: normalise consistently with positions preserved in LSP edits (tests including emoji and CRLF). 
4. RENAME safety: name-clash detection in ALL scopes (shadowing capture, introducing a conflict with a local, parameter, or item; rename to keyword or invalid identifier rejected with prepareRename error), with tests that a rename never changes program behaviour (run before/after in the interpreter) on random renames over the run-test corpus.
5. Document in docs/LSP.md the exact verification status per editor (what was run, what output). FINAL REPLY (max 8 lines): per item done/not done, which editors were really exercised, tests added, anything unverified.
````

## Its own notes (last 8)

> My sed hit analysis.rs; fix it back.


## Last 10 tool calls with results

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo build -q --release -p cb-compiler 2>&1 | head -3; sed -n 140,184p crates/cb-compiler-tools/tests/lsp.rs"}
--- result ---
Command did not complete within its 120s timeout and was moved to the background (ID: bebkmta2q). Output is being written to: /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/bebkmta2q.output. You will be notified when it completes. It is running now: do not start a second copy while it runs. If it is no longer needed, stop it with TaskStop. No output had been read from it when it was moved. A program that buffers its output, or a pipe into one such as tail, can keep the output file empty until the command finishes. To check interim output, use Read on that file path.
Session cwd remains /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad; directory changes made by the backgrounded command do not apply to subsequent commands.
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler-tools/tests/lsp_workspace.rs", "content": "//! Multi-document and navigation features: workspace symbols (fuzzy ranking), workspace\n//! folders and watched files, the per-version analysis cache, documentHighlight,\n//! selectionRange, call hierarchy, typeDefinition, references and semantic-token\n//! range/delta. Driven in-process.\n\nmod common;\nuse common::client::*;\nuse common::*;\nuse pebble_tools::lsp::fuzzy::{self, Score};\nuse pebble_tools::lsp::workspace::path_to_uri;\nuse pebble_tools::lsp::SyncKind;\nuse serde_json::{Value, json};\nuse std::path::PathBuf;\n\nconst URI: &str = \"file:///nav.peb\";\n\nconst NAV: &str = \"struct Point { x: int, y: int }\nenum Shape { Circle(int), Rect { w: int, h: int } }\nfn area(s: Shape) -> int {\n    match s {\n        Shape::Circle(r) => r * r * 3,\n        …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler-tools/tests/lsp_workspace.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler-tools && python3 - <<'EOF'\np='tests/lsp_workspace.rs'\ns=open(p).read()\ns=s.replace('''        let init = c.result(\"initialize_probe_unused\", json!({}));\n        let _ = init;\n''','')\nopen(p,'w').write(s)\nEOF\ncd ../.. && (CARGO_TARGET_DIR=/tmp/cb_target_shared timeout 600 cargo build -q --release -p cb-compiler-tools --all-targets 2>&1 | head -60)"}
--- result ---
zsh: command not found: timeout
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && (CARGO_TARGET_DIR=/tmp/cb_target_shared cargo build -q --release -p cb-compiler-tools --all-targets 2>&1 | head -60)"}
--- result ---
error[E0499]: cannot borrow `rng` as mutable more than once at a time
   --> crates/cb-compiler-tools/tests/lsp_workspace.rs:175:47
    |
175 |         let q = random_query(&mut rng, &names[rng.below(names.len())]);
    |                 ------------ --------         ^^^ second mutable borrow occurs here
    |                 |            |
    |                 |            first mutable borrow occurs here
    |                 first borrow later used by call

For more information about this error, try `rustc --explain E0499`.
error: could not compile `cb-compiler-tools` (test "lsp_workspace") due to 1 previous error
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && perl -pi -e 's/let q = random_query\\(&mut rng, &names\\[rng.below\\(names.len\\(\\)\\)\\]\\);/let pick = rng.below(names.len());\\n        let q = random_query(&mut rng, &names[pick]);/' crates/cb-compiler-tools/tests/lsp_workspace.rs && (CARGO_TARGET_DIR=/tmp/cb_target_shared cargo build -q --release -p cb-compiler-tools --all-targets 2>&1 | head -40) && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo test -q --release -p cb-compiler-tools 2>&1 | grep -v \"^\\.*$\" | head -120"}
--- result ---
Command did not complete within its 120s timeout and was moved to the background (ID: bncn202tt). Output is being written to: /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/bncn202tt.output. You will be notified when it completes. It is running now: do not start a second copy while it runs. If it is no longer needed, stop it with TaskStop. No output had been read from it when it was moved. A program that buffers its output, or a pipe into one such as tail, can keep the output file empty until the command finishes. To check interim output, use Read on that file path.
Session cwd remains /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad; directory changes made by the backgrounded command do not apply to subsequent commands.
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler-tools/tests/fmt_range.rs", "content": "//! Range formatting, format-on-type, best-effort formatting of files with syntax errors,\n//! and line endings (`\\n`, `\\r\\n`, lone `\\r`) including UTF-16 positions in LSP edits.\n\nmod common;\nuse common::client::*;\nuse common::*;\nuse pebble_tools::analysis::syntax::ast::ItemKind;\nuse pebble_tools::analysis::syntax::parse;\nuse pebble_tools::fmt::{self, Replacement};\nuse pebble_tools::lsp::SyncKind;\nuse serde_json::{Value, json};\n\nconst URI: &str = \"file:///f.peb\";\n\nfn item_spans(text: &str) -> Vec<(usize, usize)> {\n    parse(text).ast.items.iter().filter(|i| !matches!(i.kind, ItemKind::Error)).map(|i| (i.span.start as usize, i.span.end as usize)).collect()\n}\n\nfn error_spans(text: &str) -> Vec<(usize, usize)> {\n    parse(text).diagnostics.iter() …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler-tools/tests/fmt_range.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler-tools && python3 - <<'EOF'\np='tests/fmt_range.rs'\ns=open(p).read()\ns=s.replace('''        let init = c.request(\"initialize\", json!({}));\n        let _ = init;\n        let mut c2 = Client::started(SyncKind::Incremental);\n        let caps = c2.request(\"shutdown\", Value::Null);\n        let _ = caps;\n''','')\ns=s.replace('use serde_json::{Value, json};','use serde_json::json;')\nopen(p,'w').write(s)\np='src/main.rs'\ns=open(p).read()\ns=s.replace('''  fmt FILE [--check]                  format FILE in place (--check: only report; stdout with `-o -`)''','''  fmt FILE [--check] [--best-effort]  format FILE in place (--check: only report). Strict by default:\n                                      a file with syntax errors is refused (exit 1). --best-effort formats\n                                   …[clipped]
--- result ---
running 9 tests
test result: ok. 9 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
running 0 tests
test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
running 7 tests
test result: ok. 7 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 11.18s
running 8 tests
test result: ok. 8 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.03s
running 15 tests
. 1/15
handles_broken_documents --- FAILED
failures:
---- handles_broken_documents stdout ----
thread '<unnamed>' (73831823) panicked at crates/cb-compiler-tools/tests/lsp.rs:215:9:
assertion failed: c.request("textDocument/formatting",
                json!({"textDocument": {"uri": URI}, "options":
                        {}}))["error"]["code"] == -32803
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
thread …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler-tools && python3 - <<'EOF'\np='tests/lsp.rs'\ns=open(p).read()\ns=s.replace('''        assert!(c.request(\"textDocument/formatting\", json!({\"textDocument\": {\"uri\": URI}, \"options\": {}}))[\"error\"][\"code\"] == -32803);''','''        // Formatting a file that does not parse is best effort now (see tests/fmt_range.rs): an array, never an error.\n        assert!(c.result(\"textDocument/formatting\", json!({\"textDocument\": {\"uri\": URI}, \"options\": {}})).is_array());''')\nopen(p,'w').write(s)\nEOF\ncd ../.. && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo test -q --release -p cb-compiler-tools --no-fail-fast 2>&1 | grep -v \"^\\.*$\" | head -150"}
--- result ---
<persisted-output>
Output too large (103KB). Full output saved to: /Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tool-results/b785y39wq.txt

Preview (first 2KB):
running 9 tests
test result: ok. 9 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
running 0 tests
test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
running 7 tests
test result: ok. 7 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 7.27s
running 13 tests
... 3/13
formatter_preserves_the_dominant_line_ending --- FAILED
diagnostics_and_hover_use_the_clients_line_model_for_every_line_ending --- FAILED
... 8/13
best_effort_invariants_on_mutated_programs --- FAILED
range_formatting_changes_only_the_covered_items --- FAILED
.pebble-tools: /var/folders/w_/3v26sb_54bz5x_m_msjh …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler-tools && grep -n \"panicked at\\|assertion\\|^  left\\|^ right\\|--- \" /Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tool-results/b785y39wq.txt | cut -c1-400 | head -60"}
--- result ---
9:formatter_preserves_the_dominant_line_ending --- FAILED
10:diagnostics_and_hover_use_the_clients_line_model_for_every_line_ending --- FAILED
12:best_effort_invariants_on_mutated_programs --- FAILED
13:range_formatting_changes_only_the_covered_items --- FAILED
17:---- formatter_preserves_the_dominant_line_ending stdout ----
18:thread 'formatter_preserves_the_dominant_line_ending' (74243410) panicked at crates/cb-compiler-tools/tests/fmt_range.rs:290:9:
19:assertion `left == right` failed: "\r": same program
20:  left: "Module { items: [Item { id: _id, span: _span, kind: Fn(FnDecl { name: Ident { id: _id, span: _span, name: \"main\" }, generics: [], params: [], ret: None, body: Block { id: _id, span: _span, stmts: [Stmt { id: _id, span: _span, kind: Let { pat: Pattern { id: _id, span: _span, kind: Binding { mutable: false, name: Ident { id: _id, span: _span, name: \"s\" } } }, ty: None,  …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler-tools && python3 - <<'EOF'\np='src/lsp/nav.rs'\ns=open(p).read()\ns=s.replace('''                    ExprKind::Field(_, id) if std::ptr::eq(t, &**target) => {\n                        out.insert(id.span);\n                        break;\n                    }\n                    ExprKind::Field(b, _)''','''                    ExprKind::Field(b, id) => {\n                        if std::ptr::eq(t, &**target) {\n                            out.insert(id.span); // `p.x = ..` writes the field `x` (and the place `p`)\n                        }\n                        t = b;\n                    }\n                    ExprKind::Index(b, _)''')\ns=s.replace(' | ExprKind::Index(b, _) | ExprKind::TupleField(b, _, _)',' | ExprKind::TupleField(b, _, _)')\nopen(p,'w').write(s)\np='src/fmt/mod.rs'\ns=open(p).read() …[clipped]
--- result ---
31:                    ExprKind::Index(b, _) | ExprKind::TupleField(b, _, _) | ExprKind::Paren(b) => t = b,

running 1 test
struct S0 {}/* block */ 


const K1: int = xs[0].f0.1 - (if xs[0].f0.1	{if value2 { E0::A as int; if total2  {} /* block */  match "str \n \u{1F600} é"

 {(a, mut b) => -E0::A, // arm
0 =>  [-	(), xs[0].f0.1 && (1_000), E0::A.len()] ,}; let xs1: str = if 1_000  {/* block */ S0 { f0: xs[0].f0.1, f1: ()};

while "str \n \u{1F600} é" { } 

let b2 = "str \n \u{1F600} é" % (true/* multi
   line */
)
; while p1	{1_000;	total0 += "str \n \u{1F600} é"; idx2 += count0; let xs1 = true/// doc comment
; } } else 

{-"str \n \u{1F600} é"; E0::A; // trailing
 while () {b1 += 1_000;/* multi
   line */
 let mut a0 = 1_000; // trailing
	} idx1 += value1.len(); }; }
a1 += true ; // trailing
 let 	total0: ((str/* multi
   line */
,str),(bool
,Option<int>)) = // a line comment
true ;   …[clipped]
````

