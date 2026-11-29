# Brief for building one practice series (shared by all series builders)

App: anneal. LOCAL ONLY: no commit, push or deploy (the mentor releases). Work only in your own git worktree; never
other worktrees or /Users/genuinebasilnt/projects/learn-rust; never git stash. Read CLAUDE.md (never lose owner data:
additive only, problem ids never renamed or removed), docs/authoring/, docs/SERIES.md, the shipped series
content/series/web-server.toml (the model, including quality), and for your capstone its section in
docs/rust-practice/BUILD_YOUR_OWN.md (a draft: verify it by reading the WHOLE capstone file yourself).
Owner's goal: "progressively learn concepts in small chunks and know how they link together ... how to use it in
another projects with repeated practice ... some progression instead of randomly doing things"; "the series should give
me everything to fully finish capstone projects"; parts of 45 min to 2 hr; overlapping concepts are welcome; Cookbook
code may be reused or copied for solutions (verify it: it has had bugs; report any).

Deliver:
1. Readiness: every concept and std API the core capstone needs -> the earlier part that teaches it. No gaps.
   Existing problems are referenced, never copied; read their statements and tests before relying on them.
2. All missing preparation parts and the capstone steps as problems in your assigned new track directories: each adds
   one main new idea; self-contained statement that does not name the technique; starter with only the signatures an
   interviewer would give, compiling and failing; reference solution; all tests shown to the learner (visible.rs and
   hidden.rs both appear in the app); seeded random checks against oracles where useful; deterministic; no sleeps or
   timing asserts for correctness; no machine-dependent speed thresholds (production and your Docker may differ in CPU);
   hints; at least three plausible wrong solutions that fail. Starters and solutions rustfmt --edition 2021
   (crates/rules/tests/content.rs enforces it). Capstone steps are gradable alone (starter holds earlier reference code,
   said plainly in the statement).
3. content/series/<id>.toml in the existing format with a spoiler-free `blurb` on every part and step, required-first
   links (ideally two at most), helpful links hidden when they give away the method, honest cookbook labels (exact only
   if the page solves it, after reading), revisits, connections, readiness table, side paths. All parts written.
4. Wiring for new tracks (web/src/curriculum.ts name, blurb, planned count; any section lists). Keep shared edits tiny
   and list them.
Writing: like a good engineering article; short paragraphs (<=4 sentences, ~70 words), sentences mostly under 20 words,
none over 30; no jumbled note-style text.
Verify: `anneal-cli verify` on your tracks twice (references pass, starters fail, wrong solutions rejected); EVERY
reference with `run <id> --solution --submit --docker` (existing image anneal-runner:1.98; say if a crate is missing);
validate; progress safety against origin/master; cargo test -p anneal-content -p anneal-rules; tsc; web build; node
tests. Do not run full browser tests (the mentor does); if you start a server use only your assigned database and port.
Resources: your own CARGO_TARGET_DIR under the scratchpad, at most 2 cargo jobs (other agents are working). zsh
noclobber (>|), /bin/ls, no timeout command. Do not touch containers or servers you did not start. No personal details
in files or web requests.
Report under 250 words: parts and steps (existing/new), gaps found in the draft, exact verification results, cookbook
bugs, shared files edited, what you did not verify.

## Added after earlier reviews (these override anything above)
- NEVER change any file of an existing problem (statement, tests, starter, solution): learners may have solved it. Reuse
  it as it is, even if shorter than 45 min (give its real minutes). Check: git diff --name-status origin/master HEAD --
  content/tracks shows only additions.
- Overlap is fine; two exercises must never be the same assessment.
- Give your series `rank` = one more than the highest rank in content/series (parallel builders: use the rank given in
  your task), so exercises already live keep their default series. crates/api/tests/series.rs lists every shared
  exercise: add yours and run `cargo test -p anneal-api --test series`.
- Review the WHOLE capstone Cookbook code for real bugs and fix them yourself (earlier capstones all had several:
  panics on hostile input, shutdown and concurrency races, lost data, unbounded input, false claims on the page). Each
  fix gets a deterministic check that fails when reverted. State limits honestly.
- Every demand of a hidden test is in the statement. Race tests must force the race (a stated hook or controlled
  schedule), run 20 times against reference (all pass) and wrong solution (all fail); slowness may never fail a
  correct solution. Huge counts and hostile input get tests.
- Titles, slugs and series text name the problem, never the method.
- Never write to fixed paths in /tmp. If a safety check refuses a command, do not achieve the refused action another
  way: report it. Check free disk first (/bin/df -h /private/tmp); stop below 20 GB.
- NEVER decide correctness by wall-clock time. A review found correct solutions within 3x of the 15 s grader limit under
  load (grader: 2 CPUs, debug build). Design deterministic work counting into the contract where speed matters (input
  reached through a trait the tests supply that counts reads or comparisons, or allocation counting), state it in the
  statement, and check several correct designs pass. If a property cannot be tested that way, do not grade it and say
  so. Every test suite finishes in under 3 s in Docker for the reference and for other correct designs.
- A problem may be in three series: crates/api/tests/series.rs takes a slice of series per shared problem, and a phone
  test in web/e2e/series.spec.ts counts the switch links of y5-catch-the-broken-queue: if you add a series to that
  problem, update the count. If you use a problem that web/e2e/series.spec.ts expects to be in one series only
  (b7-route-table), update that test.
- Compare your parts with the unreleased search engine series too (tracks y51/y52 in <scratchpad>/s4-search).
- DATABASES: .cargo/config.toml forces DATABASE_URL to localhost:5435, the owner's local database, which nothing may
  touch. Every cargo test or run that can use a database MUST pass
  cargo --config 'env.DATABASE_URL.value="<your url>"' --config 'env.ANNEAL_DATABASE_URL.value="<your url>"',
  with your assigned database on 127.0.0.1:55439. Never write to any path directly in /tmp.
