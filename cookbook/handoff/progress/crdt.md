# CRDT group progress (resumed agent)

Brief: handoff/agents/a9a7b76a_*.md

## Done
- crdt_block_editor_notion_like.rs: fixed line-941 test bug (mark never synced); fixed REAL hang (equal fractional keys -> between() loops);
  fixed Backspace hiding nested children; undo barrier for split/merge; paragraph-start bold; Peritext essay examples 1,2,3,4,6,8,9;
  stronger convergence oracle. Builds, exit 0 x3. Mutation-checked with rustc copies (scratchpad).

- crdt_todo_app_no_db.rs: audited vs brief; added full-state equality after barrier GC, tombstones in merge-law trials, GC-vs-in-flight-insert
  scenario; header now says basic Fugue (not FugueMax); fixed one mislabelled citation. Exit 0; 9/9 mutants fail.

- crdt_fugue_text_editor.rs: fixed O(n) walks in local edits (new full-scan counter check), real 2-4 author seeded interleave trials,
  treap-vs-Fugue-traversal oracle, selection test, corrected FugueMax note. Exit 0; mutants + negative control fail as expected.
  Extra stress (scratchpad): 150k YATA + 100k Fugue schedules converged.

- markdown_block_parser.rs (803): written; 614/652 spec 0.31.2 (rest raw HTML), 220 embedded; round trip 2000 seeds (32/100000 unseen fail,
  documented), fuzz 20k, 14 pathological families; gen_manifest.py run. Mutation-checked.

## Final verification: DONE
- all 4 examples: 0 warnings, exit 0 three times each, each run under 4s.

## Not done / limits
- INDEX.md not regenerated (not allowed for this task). check.sh not run over the whole crate.
- markdown_block_parser.rs is ~2200 lines (brief said 600-1400).
