# Progress: cb-compiler / cb-compiler-tools resume (2026-11-26)

## Done
1. fmt_range.rs failures (both, same root cause): formatter moves a `//` comment before a closing `)` to after
   the item; item-wise formatting verified only in isolation, so the spliced `//` swallowed the rest of the line.
   Fixed in src/fmt/mod.rs (terminate comment + whole-file safety net, never triggered in fuzz tests).
   Removed debug test zz_debug_seed, added regression test.
2. lsp_golden: diffs = new capabilities, keyword rename message, semantic-token resultId, workspace/symbol
   now implemented. Reviewed, re-blessed; added workspace/executeCommand to keep -32601 coverage.
3. LSP brief: added tests/rename_safety.rs, tests/editors.rs + tests/vscode/mock.js, configurationDefaults,
   tests/lsp/navigation.jsonl (reviewed), scripts/{lsp_smoke.py,nvim_smoke.lua,helix_smoke.py}.
   nvim 0.12 and hx 25.07.1 really run and passed. VS Code NOT installed.
4. Compiler items 2+3: added tests/ssa.rs (random CFG properties, parallel copies, lost copy, swap, verifier
   negatives, LICM counts), 6 MIR goldens, loop_invariant bench, generated default 1500. Mutation-checked.
   Found: compile_passes ending in SSA silently generated wrong bytecode (fixed in driver.rs);
   SSA round trip made O3 run MORE instructions than before on 4 benchmarks (fixed: copy coalescing).
   Soak 20000+20000 seeds passed (before coalescing; rerun in progress).

5. Docs updated (tools: LSP.md, FORMATTER.md, README; compiler: README, ARCHITECTURE, MIR, OPTIMISATIONS).
6. Compiler item 5: debug-profile tests pass (70 passed, 1 ignored); clippy clean (needless_range_loop allowed
   crate-wide); cargo fmt applied to cb-compiler only.
7. Final: release tests of both crates 3x: 153 passed, 0 failed, 1 ignored each; no build warnings.
   Soak 20000 generated + 20000 imperative passed after coalescing (with a temporary, reverted, harness change
   for the fuel-unit mismatch). 100000 random CFG seeds passed. nvim/helix/stdio smoke scripts passed.

## Remaining (NOT started)
- compiler brief item 4: modules/imports, cross-file SemanticIndex, analyze_project (so also no cross-file LSP)
- compiler brief item 6: unqualified enum variants
