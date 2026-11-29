# Section plan: "Rust in Practice: from reading the docs to splitting a system"

Plan only, written 2026-11-26. No cookbook page was written or changed. Reference only: no exercises, no progress tracking.

## Source, credit and reuse terms

- Inspiration: the Rust pages by the author who publishes as **40tude**: <https://www.40tude.fr/rust>. Use them for topics and ordering only. Write all text and code fresh, and link and credit the article on each page that took its idea from one.
- **Articles:** I found no reuse licence on the hub or in a keyword search of the downloaded articles. The pages I read end with "Copyright © 1964-2026 - 40tude". Treat the prose as all rights reserved. `robots.txt` disallows nothing; that is not a licence.
- **Code repositories:** GitHub's API reported MIT for some companion repos (`coroutines_and_friends`, `hexagonal_architecture`, `hexagonal_lite`, `modular_monolith_tuto`, `mono_to_distributed`, `solid_test`, `coffee-shop-solid`, `dip_101`, `plugin_demo_2`, `bmi_api_2`, `bmi_sdd`, and the site repo `40tude.github.io`). It detected no licence for others, including `err_for_blog_post`, `rust_coding_interview`, `rust_game_of_life`, `rust_mandelbrot`, `traits_as_plugins` and `traits_for_plugins_01`. I did not open the licence files, and I do not know whether the site repo's MIT licence is meant to cover article text. The plan copies no code either way.
- **Coding Interview Patterns:** the index says these are the author's solutions to all problems in a book (ISBN-10 1736049135) and its bonus PDF, tells readers to read the book for the algorithms, and says a copy of the bonus PDF is in the repo's assets. I did not open that PDF or learn whether it may be redistributed. Do not link to or reuse it.

## What was read

The hub has 160 distinct links under `/docs/06_programmation/rust/`: 51 articles, the interview-patterns index and 108 problem pages.

| Depth | Count | Which |
|---|---|---|
| Read in full (article body, as text; images not viewed) | 6 articles | `coroutine`, `no_more_mod_rs`, `from_src_to_exe`, `errors_04`, `some_02`, `solid_02` |
| Skimmed (section headings; for a few, also the summary or searched excerpts) | 45 articles | all other non-problem links, French ones included |
| Introduction read | the interview-patterns index | |
| Not read | 108 problem pages | three were downloaded to see that they load |

The hub itself was read through its link list and a fetched summary. Sidebar links outside the Rust folder were not followed. Linked videos, books and companion repos were not read.

**For the 45 skimmed articles, topic descriptions below come from headings. Their claims are not checked.** Open an article in full before writing the page it inspires.

## Chapters and pages

**Coverage:** `covered` = a recipe already teaches it, so the page only links to it. `partial` = a recipe has pieces, but the page described is missing. `gap` = I found no recipe for it. Coverage comes from file names, headers, the outline and keyword searches under `cookbook/examples` and `cookbook/crates`; I did not read most recipes. All links in this file returned HTTP 200 on 2026-11-26. For links given only as support, that shows they load, not that every linked page was read. Paths below are under `cookbook/examples/` unless they start with `crates/` or name a file at the `cookbook/` root. In link labels, `B/` stands for the site's Rust articles folder.

**Priority:** P1 = a real hole with wide use; P2 = useful; P3 = a link-only or niche page.

### Chapter 1. Reading Rust

| # | Page | Kind | Coverage | Source | Pri |
|---|---|---|---|---|---|
| 1.1 | How to read a std documentation page: receiver, `where` clauses, associated items, "Methods from Deref", auto and blanket impls | concept | **gap** (no rustdoc-reading recipe found). `examples/std_tour/*` teach APIs; `TOOLING.md` §9 covers writing docs | [B/021_doc](https://www.40tude.fr/docs/06_programmation/rust/021_doc/doc_00.html) | P1 |
| 1.2 | What a `for` loop borrows, copies or moves: `v`, `&v`, `&mut v`, `iter`, `iter_mut`, `into_iter`, and the pattern on the left | comparison | partial: `examples/language/ref_patterns.rs`, `iterators.rs`, `std_tour/std_iterator_sources_custom.rs` | [B/008_for_loops](https://www.40tude.fr/docs/06_programmation/rust/008_for_loops/for_loops.html) | P2 |
| 1.3 | Dereference or destructure: `*x` against `&x` in a pattern, with match ergonomics | comparison | partial: `language/ref_patterns.rs`, `pattern_matching.rs` | [part 1](https://www.40tude.fr/docs/06_programmation/rust/009_dereferencing_destructuring/dereferencing_destructuring_01.html), [part 2](https://www.40tude.fr/docs/06_programmation/rust/009_dereferencing_destructuring/dereferencing_destructuring_02.html) | P2 |
| 1.4 | Callables and producers: fn item, fn pointer, method, closure, iterator, future | comparison | partial: `language/closures_hof.rs`, `async/futures_by_hand.rs`; I found no side-by-side page | [B/023_coroutine](https://www.40tude.fr/docs/06_programmation/rust/023_coroutine/coroutine.html) (see errata) | P2 |
| 1.5 | Binding mutability against reference mutability | concept | partial: `language/lifetimes.rs`, `borrowck_patterns.rs` | [B/004_mutability](https://www.40tude.fr/docs/06_programmation/rust/004_mutability/mutability_us.html) | P3 |
| 1.6 | `Option` by scenario (links only) | api | covered: `std_tour/std_option_methods.rs`, `errors/option_result_toolbox.rs` | [B/020_some, part 3](https://www.40tude.fr/docs/06_programmation/rust/020_some/some_02.html) (see errata) | P3 |

Primary sources: [closure types](https://doc.rust-lang.org/reference/types/closure.html), [`Future`](https://doc.rust-lang.org/std/future/trait.Future.html), [`std::iter`](https://doc.rust-lang.org/std/iter/index.html).

### Chapter 2. Crates, files and builds

| # | Page | Kind | Coverage | Source | Pri |
|---|---|---|---|---|---|
| 2.1 | Files to module tree: `foo.rs` with `foo/`, the `mod.rs` alternative, and why `main.rs` names the library by crate name | concept | partial: `language/modules_visibility.rs` is one file with a short layout comment | [B/013_no_more_mod_rs](https://www.40tude.fr/docs/06_programmation/rust/013_no_more_mod_rs/no_more_mod_rs.html); [Reference: modules](https://doc.rust-lang.org/reference/items/modules.html) | P1 |
| 2.2 | From `cargo build` to a binary: packages and targets, compiler stages, codegen units, linking, build order | build | partial: `perf/inlining_codegen.rs`, `TOOLING.md` §3-4; no pipeline page found | [B/014_build_system](https://www.40tude.fr/docs/06_programmation/rust/014_build_system/from_src_to_exe.html) (see errata); [profiles](https://doc.rust-lang.org/cargo/reference/profiles.html), [MIR borrow check](https://rustc-dev-guide.rust-lang.org/borrow-check.html) | P1 |
| 2.3 | `rlib`, `dylib`, `cdylib`, `staticlib`: who can consume each | comparison | partial: `crates/cb-cdylib-c-abi` shows the C ABI case | same article; [Reference: linkage](https://doc.rust-lang.org/reference/linkage.html) | P2 |
| 2.4 | Features and unification across targets (links only) | build | covered: `crates/cb-features-workspace` | [Cargo: features](https://doc.rust-lang.org/cargo/reference/features.html) | P3 |

### Chapter 3. Traits and errors as design tools

| # | Page | Kind | Coverage | Source | Pri |
|---|---|---|---|---|---|
| 3.1 | One error type grows up: `Box<dyn Error>`, a hand-written enum, a library/binary split, then `thiserror` and `anyhow`, with the reason for each move | pattern | partial: `errors/*`, `crates/cb-crate-tour/examples/anyhow_thiserror_eyre_error_design.rs`; the staged walk-through is missing | [part 5](https://www.40tude.fr/docs/06_programmation/rust/016_errors/errors_04.html), [part 7](https://www.40tude.fr/docs/06_programmation/rust/016_errors/errors_06.html) (part 7 skimmed) | P2 |
| 3.2 | Dispatch, default methods, blanket impls, supertraits, extension traits, associated types (links only) | comparison | covered: `language/dyn_vs_generic.rs`, `generics_bounds.rs`, `extension_traits_ops.rs` | [B/015_traits](https://www.40tude.fr/docs/06_programmation/rust/015_traits/traits_00.html) | P3 |
| 3.3 | A registry of implementations built on first use, with `LazyLock` | pattern | partial: `language/static_const_lazy.rs`; no registry page found | [traits part 5](https://www.40tude.fr/docs/06_programmation/rust/015_traits/traits_04.html) (uses `once_cell`); [`LazyLock`](https://doc.rust-lang.org/std/sync/struct.LazyLock.html) | P3 |

### Chapter 4. Design boundaries

| # | Page | Kind | Coverage | Source | Pri |
|---|---|---|---|---|---|
| 4.1 | SOLID read in Rust terms: which ideas modules, traits and enums already give, and where a principle misleads | concept | partial: `patterns/design_patterns_high.rs` has dependency injection; no SOLID page found | [part 1](https://www.40tude.fr/docs/06_programmation/rust/022_solid/solid_00.html) to [part 5](https://www.40tude.fr/docs/06_programmation/rust/022_solid/solid_04.html) | P2 |
| 4.2 | A trait's behaviour contract, checked by one test suite that every implementation runs (fake, memory, file) | testing | partial: `dev_tools/testing_patterns.rs` has fakes, `dev_tools/shrinking.rs` property tests; no shared suite page found | [SOLID part 3](https://www.40tude.fr/docs/06_programmation/rust/022_solid/solid_02.html). The shared-suite form is this plan's proposal; the article suggests substitutability and property tests | P1 |
| 4.3 | Ports and adapters in one small program: domain, port, two adapters, wiring, tests | pattern | **gap** | [B/024_hexagonal](https://www.40tude.fr/docs/06_programmation/rust/024_hexagonal/hexagonal_lite.html) | P1 |
| 4.4 | Modular monolith: crate boundaries, private internals, a public facade per module, in-process events | build | **gap**. Related: `patterns/any_event_bus.rs`, `microservices/transactional_outbox_inbox_sqlite.rs` | [first page](https://www.40tude.fr/docs/06_programmation/rust/025_modular_monolith/modular_monolith_00.html) of 8 | P2 |
| 4.5 | The boundary ladder: module, crate, trait object, `cdylib`, loaded library, child process, HTTP, broker. For each: what is checked at compile time, how it fails, what it costs | comparison | **gap** as one page. Pieces: `web/jsonrpc_graphql_dataloader.rs`, `os_and_storage/process_pipes_signals.rs`, `web/http_client_resilience.rs`, `distributed/kafka_log_model.rs` | [B/026_monolith_to_distributed](https://www.40tude.fr/docs/06_programmation/rust/026_monolith_to_distributed/monolith_to_distributed.html) (see errata) | P1 |
| 4.6 | Loading a plugin at run time: ABI, ownership across the boundary, unload hazards | pattern | partial: `crates/cb-cdylib-c-abi`, `unsafe_ffi/ffi_c_interop.rs`; no `libloading` use found | same article, steps 04-05 | P3 |

### Chapter 5. Shipping and joining a project

| # | Page | Kind | Coverage | Source | Pri |
|---|---|---|---|---|---|
| 5.1 | From a service in `main.rs` to a testable library with API tests and a CI workflow | testing | partial: `web/axum_router_state.rs` tests without a socket; `TOOLING.md` §8 outlines CI. The outline's "API testing" chapter lists no source | [CI/CD article](https://www.40tude.fr/docs/06_programmation/rust/012_api_heroku_2/api_heroku_2.html) (platform part is dated, see errata) | P2 |
| 5.2 | Finding your way in an unfamiliar Rust repository before a first change | concept | **gap** | [Microsoft Edit walk-through](https://www.40tude.fr/docs/06_programmation/rust/018_msedit/ms_edit.html) (skimmed; check its steps against the project's current contributing guide) | P3 |

## Counts

21 pages in 5 chapters: **5 gap** (1.1, 4.3, 4.4, 4.5, 5.2), **13 partial**, **3 covered** (1.6, 2.4, 3.2).
Priority P1: 6 pages (1.1, 2.1, 2.2, 4.2, 4.3, 4.5).

## Left out on purpose

| Articles | Why |
|---|---|
| Windows setup, Jupyter, CodinGame setup (French) | personal tool setup that goes stale |
| Heroku deployment as a topic | platform-specific; see errata |
| Mandelbrot (French), Game of Life, GPU selection | related ground in `graphics/` and `concurrency/rayon_data_parallelism.rs`; windowing and GPU setup is outside this section |
| Functional top 10; error parts 1-4 and 6 | basics that `std_tour`, `language/iterators.rs` and `errors/` already cover, by name and header |
| Pragmatic Rust Guidelines with an AI assistant, Spec Kit | AI tooling workflows. If wanted, link Microsoft's guidelines directly from the API design page |
| 108 interview problem pages | tied to a book; the cookbook has `examples/interview/`. See `interview-guide.md` |
| French mutability article | translation of 1.5 |

## Errata and doubts: do not carry these into a page

Checked against the linked primary source.

| Article | Claim (paraphrased) | Correction |
|---|---|---|
| `coroutine` | `async` coroutines are push-based | Futures are poll-based: they are inert until polled, and a waker only asks for another poll. [`Future`](https://doc.rust-lang.org/std/future/trait.Future.html) |
| `coroutine` | Rust picks the most restrictive of `Fn`, `FnMut`, `FnOnce` for a closure | A closure implements every call trait its body allows: all implement `FnOnce`, some also `FnMut` and `Fn`. [Reference](https://doc.rust-lang.org/reference/types/closure.html). The cookbook's `language/closures_hof.rs` header ("picks the weakest trait that fits") has similar loose wording and is worth rewording |
| `some_02` | `filter_map` beats `map().flatten()` by avoiding an intermediate allocation | Adapters are lazy; neither builds an intermediate collection. [`std::iter`, Laziness](https://doc.rust-lang.org/std/iter/index.html). I did not compare their speed |
| `from_src_to_exe` | the compiler makes a single object file for a whole crate | A crate is split into codegen units; the default is above one (256 incremental, 16 otherwise). [Profiles](https://doc.rust-lang.org/cargo/reference/profiles.html) |
| `from_src_to_exe` | its stage table puts borrow checking before MIR construction | The borrow checker works on MIR. [rustc dev guide](https://rustc-dev-guide.rust-lang.org/borrow-check.html) |
| `no_more_mod_rs` | wording suggests `foo.rs` is looked for first | Having both `foo.rs` and `foo/mod.rs` is not allowed. [Reference](https://doc.rust-lang.org/reference/items/modules.html) |
| `monolith_to_distributed` (excerpt) | return-position `impl Trait` in traits was stabilised in the 2024 edition | It arrived in Rust 1.75. [Rust blog](https://blog.rust-lang.org/2023/12/21/async-fn-rpit-in-traits/) |
| Heroku articles (skimmed) | Heroku as the easy deployment path | Not shown wrong, but Heroku announced a "sustaining engineering" model on 2026-02-06 and stopped offering Enterprise contracts to new customers. [Heroku](https://www.heroku.com/blog/an-update-on-heroku/) |

Judgement calls, not proven errors:

- `solid_02`: the corrected file store still only prints a failed write, so a caller cannot detect it. The article itself calls the abstraction weak. A new page should return `Result`.
- `monolith_to_distributed` (excerpt): it passes trait-object pointers through `extern "C"` and suppresses the lint. The article says this is not standard FFI. Page 4.6 should lead with the C ABI in `crates/cb-cdylib-c-abi`.
- `traits_04` uses `once_cell`; this is dated rather than wrong, since `LazyLock` is in std from 1.80.
- Code in the articles was not compiled.

## Rules for whoever writes the pages

- The cookbook keeps domains different from the FlowForge stage tasks. Do not use a task-graph or workflow-engine example, even where an article's layout would suggest one.
- Fresh domain and fresh code on every page. One "Inspired by" line with the article link.
- Verify each technical claim against std, the Reference, Cargo docs or a crate's own docs.
