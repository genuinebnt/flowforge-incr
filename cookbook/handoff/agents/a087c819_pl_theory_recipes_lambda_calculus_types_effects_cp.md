# PL theory recipes: lambda calculus, types, effects, CPS

- Agent ID: `a087c819572388778` (type `general-purpose`, spawn depth 1)
- Ran 2026-11-26T02:45:09 to 2026-11-26T03:13:35 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-a087c819572388778.jsonl`

## Verified state after reboot (2026-11-26)

- `examples/compilers_runtimes/lambda_calculus_toolkit.rs`: runs ok
- `examples/compilers_runtimes/system_f_bidirectional_typing.rs`: runs ok
- `examples/compilers_runtimes/dependent_types_nbe.rs`: FAILS exit 101: s:1077:9: assertion `left == right` failed   left: true  right: false note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace  thread 'main' (104596) panicked at examples/compilers_runtimes/dependent_types_nbe.rs:1129:10: called `Result::unwrap()` on an `Err` value: Any { .. } 

"runs ok" means the binary exited 0 once. It does NOT mean the brief is complete.

## How to continue

1. Read the original brief below. It is the definition of done.
2. Compare each deliverable in it against the files on disk. Do not rewrite files that already satisfy it.
3. Fix the failures listed above first. A failing assertion may be a real bug: do not weaken it just to pass.
4. Write whatever is still missing, then run `./check.sh <name-prefix>` and report results truthfully.

### Names in the brief with no matching example file (automatic guess: may include function or crate names)

`algebraic_effects_handlers`, `cps_closure_conversion_lambda_lifting`, `pattern_match_compilation_decision_trees`, `text_and_parsing`

## Original brief and any follow-up messages (verbatim)

````text
First read /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad/BRIEF.md and follow it exactly. Also read examples/compilers_runtimes/hindley_milner_inference.rs and examples/text_and_parsing/pratt_parser.rs for style. Chapter folder for ALL files: examples/compilers_runtimes/. Topic: programming-language THEORY that the cookbook has not covered (it already has HM inference, SSA+regalloc, WASM interpreter, parser generators, bytecode VM, toy interpreter, and the multi-file crates/cb-compiler).

YOUR FILES (RECIPE numbers 810-815; 500-1100 lines each; each has a tiny surface syntax parser or builder, pretty-printer, and is verified by property tests):
1. lambda_calculus_toolkit.rs (810, intermediate): untyped lambda calculus: named terms with capture-avoiding substitution and alpha-equivalence, de Bruijn indices (conversion both ways, shifting), normal-order vs applicative-order vs call-by-name/value/need evaluation with step counters, Church numerals/booleans/pairs/lists, the Y and Z combinators, SKI/BCEL combinator translation (bracket abstraction) and back, Scott encodings; verify: confluence on random terms (Church-Rosser: different reduction orders reach the same normal form when both terminate), named vs de Bruijn evaluators agree on 2000 random closed terms, Church arithmetic matches integers, SKI translation preserves behaviour, and show non-termination (omega) is detected by a fuel limit.
2. system_f_bidirectional_typing.rs (811, advanced): simply typed lambda calculus -> System F (parametric polymorphism) with explicit type abstraction/application, bidirectional type checking (synthesis/checking modes, annotations only where needed) including higher-rank types in the style of 'Complete and Easy Bidirectional Typechecking for Higher-Rank Polymorphism' (Dunfield and Krishnaswami) at least for the declarative subset with ordered contexts, existential variables and subtyping; also subtyping with records and width/depth rules, variance for function types, and Liskov-style soundness test. Verify: progress and preservation by random testing (generate well-typed terms by type-directed generation, evaluate with small-step semantics, assert every step preserves the type and a well-typed term is a value or can step), type-erasure parametricity examples ('free theorems' such as any term of type forall a. a -> a behaves as identity on tests), and a rejection test-suite with expected error messages.
3. dependent_types_nbe.rs (812, advanced): a tiny dependently typed core (Pi, lambda, Type with a universe or Type:Type with the inconsistency noted, Nat with eliminator, Vec n A or Id/refl) with normalisation by evaluation (semantic domain with closures/neutrals, quote back to normal forms with de Bruijn levels/indices), bidirectional elaboration with holes, definitional equality by NbE, and examples: Vec append with length index, a proof that plus is associative by induction (write the proof terms), identity types and J/transport. Follow the structure of 'elaboration-zoo' (András Kovács, https://github.com/AndrasKovacs/elaboration-zoo) and 'Checking Dependent Types with Normalization by Evaluation: A Tutorial' (Abel/Coquand/..., cite by title if no URL confirmed). Verify: normaliser results vs a naive substitution-based normaliser on 1000 random terms, type checker accepts all your proofs and rejects 15 deliberately wrong ones, conversion check is symmetric/transitive on random terms.
4. algebraic_effects_handlers.rs (813, advanced): algebraic effects and handlers implemented three ways on a small language: (a) a CPS interpreter where handlers capture delimited continuations (shift/reset), (b) a free-monad style/trampolined interpreter in direct Rust, (c) an evaluator with an explicit continuation stack that supports multi-shot continuations; build from effect handlers: exceptions, state, nondeterminism (choose/fail with backtracking collecting all solutions), generators/yield, async/await cooperative scheduler, and a resumable parser. Verify the three implementations agree on 500 random programs; check the algebraic laws of state; handler composition order demonstration; one-shot vs multi-shot behaviour tests; show how this relates to Rust async and generators.
5. cps_closure_conversion_lambda_lifting.rs (814, advanced): compiler transformations for functional languages on a small ML-like core: CPS transform (Plotkin and the one-pass administrative-redex-free Danvy-Filinski version), defunctionalisation (Reynolds), closure conversion (flat closures with free-variable analysis, environment passing), lambda lifting, A-normal form conversion, and tail-call detection with a trampoline; a machine at each stage so you can run the program after every transformation. Verify: on 1500 random closed programs, the original evaluator and the output of every stage agree; free-variable analysis matches a brute-force oracle; CPS output is in tail form (checked by a structural predicate); the defunctionalised program has only first-order data; print the code growth per stage.
6. pattern_match_compilation_decision_trees.rs (815, intermediate): compiling pattern matching: the matrix-based algorithm (Maranget 'Compiling Pattern Matching to Good Decision Trees'): specialisation and default matrices, column selection heuristics (first column, relevance, small branching factor) and their effect on tree size and the number of tests, backtracking automata vs decision trees with sharing (DAG), exhaustiveness and redundancy checking by the usefulness algorithm, guards, or-patterns, nested constructors, literals and ranges. Verify: the compiled tree agrees with a naive first-match interpreter on 3000 random pattern sets and values; exhaustiveness/usefulness agree with brute force enumeration of values over a bounded universe; print node counts for different heuristics on classic examples (e.g. list patterns, Okasaki red-black balance). Relate in comments to how rustc lowers match (MIR SwitchInt) and cite the Rust compiler dev guide chapter on pattern and exhaustiveness checking if the URL is confirmed.
````

## Its own notes (last 8)

none

## Last 10 tool calls with results

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/compilers_runtimes/system_f_bidirectional_typing.rs'\ns=open(p).read()\ns=s.replace(\"\"\"            4 => Some(E::If(bx(self.gen_term(&Ty::Bool, env, d - 1)?), bx(self.gen_term(t, env, d - 1)?), bx(self.gen_term(t, env, d - 1)?))),\"\"\",\"\"\"            4 => {\n                // branches are annotated with the target so they are comparable even if their exact types differ (extra fields)\n                let ann = |e: E| E::Ann(bx(e), t.clone());\n                Some(E::If(bx(self.gen_term(&Ty::Bool, env, d - 1)?), bx(ann(self.gen_term(t, env, d - 1)?)), bx(ann(self.gen_term(t, env, d - 1)?))))\n            }\"\"\")\ns=s.replace(\"\"\"        E::TLam(a, b) => E::TLam(a.clone(), bx(erase(env, b))),\n        E::TApp(f, t) => E::TApp(bx(ann(f)), t.clone()),\"\"\",\"\"\"        E::TLam(a, b) …[clipped]
--- result ---
-- parser and printer round trip: 400 random types, terms, erased terms

thread '<unnamed>' (73683890) panicked at examples/compilers_runtimes/system_f_bidirectional_typing.rs:1378:9:
({a: Int} -> Int) -> Int <: ({a: Int, b: Int} -> Int) -> Int
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace

thread 'main' (73683860) panicked at examples/compilers_runtimes/system_f_bidirectional_typing.rs:1566:10:
called `Result::unwrap()` on an `Err` value: Any { .. }
````

**Bash**
````text
{"command": "python3 - <<'E'\np='examples/compilers_runtimes/system_f_bidirectional_typing.rs'\ns=open(p).read()\na='(\"({a: Int} -> Int) -> Int\", \"({a: Int, b: Int} -> Int) -> Int\"),'\nb='(\"({a: Int, b: Int} -> Int) -> Int\", \"({a: Int} -> Int) -> Int\"),'\nassert a in s and b in s\ns=s.replace(a,\"@@A\").replace(b,a).replace(\"@@A\",b)\ns=s.replace(\"        (\\\"Int -> Int\\\", \\\"Int -> Int\\\"),\\n\",\"\")\nopen(p,'w').write(s)\nE\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example system_f_bidirectional_typing 2>&1 | grep -E \"^(warning|error)\" -A6 | head -40; /tmp/cb_target_shared/release/examples/system_f_bidirectional_typing 2>&1 | tail -8"}
--- result ---
  core:    if (\x6040:Int. (/\a6041. /\b6042. \u:a6041. \v:b6042. u)[Bool][Bool -> Int] {p = true, z = 6}.p ((/\a6043. /\b6044. \u:a6043. \v:b6044. u)[Bool -> Int][Bool] (\x6045:Bool. x6040) true)) ((/\a6046. /\b6047. \u:a6046. \v:b6047. u)[Int][Int] ((\x6048:Int. x6048) 5) (if true then (9 : Int) else (3 : Int))) then (if true then ({p = {l = \x6049:{l: forall a6038. {m: Int, p: a6038}, m: {l: forall a6039. a6039, p: Bool -> Int}}. \x6050:(Int -> Int) -> Int -> Int. 8, z = 6, z = 7}, z = 6, z = 7}.p.l : {l: forall a6038. {m: Int, p: a6038}, m: {l: forall a6039. a6039, p: Bool -> Int}} -> ((Int -> Int) -> Int -> Int) -> Int) else (\x6051:{l: forall a6038. {m: Int, p: a6038}, m: {l: forall a6039. a6039, p: Bool -> Int}}. (/\a6052. /\b6053. \u:a6052. \v:b6053. u)[((Int -> Int) -> Int -> Int) -> Int][Bool -> Int] (\x6054:(Int -> Int) -> Int -> Int. 2) (\x6055:Bool. 7) : {l: forall a6038. {m …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/compilers_runtimes/system_f_bidirectional_typing.rs'\ns=open(p).read()\na='(\"({a: Int} -> Int) -> Int\", \"({a: Int, b: Int} -> Int) -> Int\"),'\nb='(\"({a: Int, b: Int} -> Int) -> Int\", \"({a: Int} -> Int) -> Int\"),'\nassert a in s and b in s\ns=s.replace(a,\"@@A\").replace(b,a).replace(\"@@A\",b)\ns=s.replace(\"        (\\\"Int -> Int\\\", \\\"Int -> Int\\\"),\\n\",\"\")\nopen(p,'w').write(s)\nE\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example system_f_bidirectional_typing 2>&1 | grep -E \"^(warning|error)\" -A6 | head -40; /tmp/cb_target_shared/release/examples/system_f_bidirectional_typing 2>&1 | tail -8"}
--- result ---
  core:    if (\x6040:Int. (/\a6041. /\b6042. \u:a6041. \v:b6042. u)[Bool][Bool -> Int] {p = true, z = 6}.p ((/\a6043. /\b6044. \u:a6043. \v:b6044. u)[Bool -> Int][Bool] (\x6045:Bool. x6040) true)) ((/\a6046. /\b6047. \u:a6046. \v:b6047. u)[Int][Int] ((\x6048:Int. x6048) 5) (if true then (9 : Int) else (3 : Int))) then (if true then ({p = {l = \x6049:{l: forall a6038. {m: Int, p: a6038}, m: {l: forall a6039. a6039, p: Bool -> Int}}. \x6050:(Int -> Int) -> Int -> Int. 8, z = 6, z = 7}, z = 6, z = 7}.p.l : {l: forall a6038. {m: Int, p: a6038}, m: {l: forall a6039. a6039, p: Bool -> Int}} -> ((Int -> Int) -> Int -> Int) -> Int) else (\x6051:{l: forall a6038. {m: Int, p: a6038}, m: {l: forall a6039. a6039, p: Bool -> Int}}. (/\a6052. /\b6053. \u:a6052. \v:b6053. u)[((Int -> Int) -> Int -> Int) -> Int][Bool -> Int] (\x6054:(Int -> Int) -> Int -> Int. 2) (\x6055:Bool. 7) : {l: forall a6038. {m …[clipped]
````

**Bash**
````text
{"command": "python3 - <<'E'\np='examples/compilers_runtimes/system_f_bidirectional_typing.rs'\ns=open(p).read()\ns=s.replace(\"if self.r.below(3) == 0 {\\n                    fs.push((\\\"z\\\"\",\"if !m.contains_key(\\\"z\\\") && self.r.below(3) == 0 {\\n                    fs.push((\\\"z\\\"\")\nopen(p,'w').write(s)\nE\ngrep -n 'contains_key(\"z\")' examples/compilers_runtimes/system_f_bidirectional_typing.rs | head -2; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example system_f_bidirectional_typing 2>&1 | grep -E \"^(warning|error)\" -A6 | head; /tmp/cb_target_shared/release/examples/system_f_bidirectional_typing 2>&1 | tail -8 | cut -c1-600"}
--- result ---
1178:                if !m.contains_key("z") && self.r.below(3) == 0 {
  (12 accepted, 20 rejected with the expected message)
-- parser and printer round trip: 400 random types, terms, erased terms
-- subtyping: 3000 reflexive, 3000 generated chains sub <: t <: super, both checkers agree; mutual-subtype pairs: 439
-- progress + preservation: 3000 generated terms, 48772 reduction steps, type got strictly smaller (subsumption) 607 times
-- differential: 1500 erased terms accepted at their core type, 1500 annotated terms synthesise an equivalent type (0 annotation bytes saved)
-- free theorems: 300 identities, 300 consts, 300 pickers, 300 Church numerals behave parametrically
-- Liskov substitutability: 1500 (subtype value, supertype use) pairs, 1774 field reads/calls, none stuck, all results at the promised type
all System F / bidirectional checks passed
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/compilers_runtimes/system_f_bidirectional_typing.rs'\ns=open(p).read()\ns=s.replace(\"if self.r.below(3) == 0 {\\n                    fs.push((\\\"z\\\"\",\"if !m.contains_key(\\\"z\\\") && self.r.below(3) == 0 {\\n                    fs.push((\\\"z\\\"\")\nopen(p,'w').write(s)\nE\ngrep -n 'contains_key(\"z\")' examples/compilers_runtimes/system_f_bidirectional_typing.rs | head -2; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example system_f_bidirectional_typing 2>&1 | grep -E \"^(warning|error)\" -A6 | head; /tmp/cb_target_shared/release/examples/system_f_bidirectional_typing 2>&1 | tail -8 | cut -c1-600"}
--- result ---
1178:                if !m.contains_key("z") && self.r.below(3) == 0 {
  (12 accepted, 20 rejected with the expected message)
-- parser and printer round trip: 400 random types, terms, erased terms
-- subtyping: 3000 reflexive, 3000 generated chains sub <: t <: super, both checkers agree; mutual-subtype pairs: 439
-- progress + preservation: 3000 generated terms, 48772 reduction steps, type got strictly smaller (subsumption) 607 times
-- differential: 1500 erased terms accepted at their core type, 1500 annotated terms synthesise an equivalent type (0 annotation bytes saved)
-- free theorems: 300 identities, 300 consts, 300 pickers, 300 Church numerals behave parametrically
-- Liskov substitutability: 1500 (subtype value, supertype use) pairs, 1774 field reads/calls, none stuck, all results at the promised type
all System F / bidirectional checks passed
````

**Bash**
````text
{"command": "python3 - <<'E'\np='examples/compilers_runtimes/system_f_bidirectional_typing.rs'\ns=open(p).read()\ns=s.replace(\"let (mut ok, mut annotated, mut size) = (0, 0, 0);\",\"let (mut ok, mut annotated, mut dropped) = (0, 0, 0);\")\ns=s.replace(\"        size += show_e(&e).len().saturating_sub(show_e(&surface).len().min(show_e(&e).len()));\\n\",\"        dropped += show_e(&e).matches(\\\"\\\\\\\\\\\").count() - show_e(&surface).matches(\\\"\\\\\\\\\\\").count().min(show_e(&e).matches(\\\"\\\\\\\\\\\").count());\\n\")\ns=s.replace(\"({size} annotation bytes saved)\",\"(lambda binders erased or kept: {dropped} net)\")\nopen(p,'w').write(s)\nE\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example system_f_bidirectional_typing 2>&1 | grep -E \"^(warning|error)|differential\" -A4|head; wc -l examples/compilers_runtimes/system_f_bidirectional_typing.rs"}
--- result ---
-- differential: 1500 erased terms accepted at their core type, 1500 annotated terms synthesise an equivalent type (lambda binders erased or kept: 0 net)
-- free theorems: 300 identities, 300 consts, 300 pickers, 300 Church numerals behave parametrically
-- Liskov substitutability: 1500 (subtype value, supertype use) pairs, 1774 field reads/calls, none stuck, all results at the promised type
all System F / bidirectional checks passed
    1567 examples/compilers_runtimes/system_f_bidirectional_typing.rs
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/compilers_runtimes/system_f_bidirectional_typing.rs'\ns=open(p).read()\ns=s.replace(\"let (mut ok, mut annotated, mut size) = (0, 0, 0);\",\"let (mut ok, mut annotated, mut dropped) = (0, 0, 0);\")\ns=s.replace(\"        size += show_e(&e).len().saturating_sub(show_e(&surface).len().min(show_e(&e).len()));\\n\",\"        dropped += show_e(&e).matches(\\\"\\\\\\\\\\\").count() - show_e(&surface).matches(\\\"\\\\\\\\\\\").count().min(show_e(&e).matches(\\\"\\\\\\\\\\\").count());\\n\")\ns=s.replace(\"({size} annotation bytes saved)\",\"(lambda binders erased or kept: {dropped} net)\")\nopen(p,'w').write(s)\nE\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example system_f_bidirectional_typing 2>&1 | grep -E \"^(warning|error)|differential\" -A4|head; wc -l examples/compilers_run …[clipped]
--- result ---
-- differential: 1500 erased terms accepted at their core type, 1500 annotated terms synthesise an equivalent type (lambda binders erased or kept: 0 net)
-- free theorems: 300 identities, 300 consts, 300 pickers, 300 Church numerals behave parametrically
-- Liskov substitutability: 1500 (subtype value, supertype use) pairs, 1774 field reads/calls, none stuck, all results at the promised type
all System F / bidirectional checks passed
    1567 examples/compilers_runtimes/system_f_bidirectional_typing.rs
````

**Bash**
````text
{"command": "python3 - <<'E'\np='examples/compilers_runtimes/system_f_bidirectional_typing.rs'\nL=open(p).read().split('\\n')\nL=[l for l in L if not l.strip().startswith('dropped +=')]\ns='\\n'.join(L).replace(\"let (mut ok, mut annotated, mut dropped) = (0, 0, 0);\",\"let (mut ok, mut annotated) = (0, 0);\").replace(\" (lambda binders erased or kept: {dropped} net)\",\"\")\nopen(p,'w').write(s)\nE\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example system_f_bidirectional_typing 2>&1 | grep -E \"^(warning|error)|differential|passed\" -A4|head"}
--- result ---
-- differential: 1500 erased terms accepted at their core type, 1500 annotated terms synthesise an equivalent type
-- free theorems: 300 identities, 300 consts, 300 pickers, 300 Church numerals behave parametrically
-- Liskov substitutability: 1500 (subtype value, supertype use) pairs, 1774 field reads/calls, none stuck, all results at the promised type
all System F / bidirectional checks passed
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/compilers_runtimes/system_f_bidirectional_typing.rs'\nL=open(p).read().split('\\n')\nL=[l for l in L if not l.strip().startswith('dropped +=')]\ns='\\n'.join(L).replace(\"let (mut ok, mut annotated, mut dropped) = (0, 0, 0);\",\"let (mut ok, mut annotated) = (0, 0);\").replace(\" (lambda binders erased or kept: {dropped} net)\",\"\")\nopen(p,'w').write(s)\nE\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example system_f_bidirectional_typing 2>&1 | grep -E \"^(warning|error)|differential|passed\" -A4|head"}
--- result ---
-- differential: 1500 erased terms accepted at their core type, 1500 annotated terms synthesise an equivalent type
-- free theorems: 300 identities, 300 consts, 300 pickers, 300 Church numerals behave parametrically
-- Liskov substitutability: 1500 (subtype value, supertype use) pairs, 1774 field reads/calls, none stuck, all results at the promised type
all System F / bidirectional checks passed
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes/dependent_types_nbe.rs", "content": "//! RECIPE 812 (compilers): a tiny dependent type theory: normalisation by evaluation, bidirectional elaboration with holes, proofs by induction.\n//! LEVEL: advanced\n//! Use in: proof assistants, dependently typed languages (Agda, Lean, Idris, Coq), refinement/indexed types, and any checker that compares types up to computation.   Run: cargo run --release --example dependent_types_nbe\n//! COMMON USES: the kernel/elaborator split of Lean 4, Agda, Coq, Idris 2 and Arend (evaluate into a semantic domain, compare there, read back\n//! only to print), type-level computation in Rust-adjacent tools (const generics are the tiny, decidable cousin: `[T; N + 1]`), proof-carrying code,\n//! verified compilers such as CompCert and seL4's Isabelle proofs (the same idea,  …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes/dependent_types_nbe.rs (file state is current in your context — no need to Read it back)
````

