# Section plan: "Interview Quick Reference: Rust under time pressure"

Plan only, written 2026-11-26. No cookbook page was written or changed. Reference only: no exercises, no progress tracking. This section is separate from the one in `40tude.md`.

## Source, credit and reuse terms

- Inspiration: "Going In With Rust: The Interview Prep Guide for the Brave (or the Mad)", NexTechTide blog, dated March 30, 2025: <https://nextechtide.blogspot.com/2025/03/going-in-with-rust-interview-prep-guide.html>
- **Licence:** I saw no licence or reuse terms for the article in the page text or in a keyword search of its HTML. Treat it as all rights reserved. Use topics and order only; copy no text or code; link and credit it.
- **Read:** the whole article body, once, as text. Its sidebar posts and profile links were not opened. Comments were not read.

## What the guide is, and what that means for the section

It is a tour of std for puzzle-site questions: one opinion part on choosing Rust, 14 topic parts from primitives to trees, and a closing note. The cookbook appears to cover nearly all of those topics in more depth (`examples/std_tour/`, `examples/interview/`, `examples/algorithms/`).

So this section should be **short sheets for fast recall**: signature, cost, the usual trap, and a link to the deep recipe. It should not be a second std tour. The outline's module 14, "Worked questions", already holds questions with solutions and is still marked "include or leave out". This section can link to it, but must not copy it.

The guide has no part on dynamic programming, backtracking, tries, intervals, concurrency or Rust concept questions. The cookbook has recipes for each in `examples/interview/`, so link to them from the section's front page.

## Chapters and pages

**Coverage** is about the material: `covered` = existing recipes teach it, and the only new work is the condensed sheet; `partial` = some material is missing; `gap` = no suitable recipe found. Coverage comes from file names, headers, the outline and keyword searches; I did not read most recipes. Paths are under `cookbook/examples/`. All links in this file returned HTTP 200, and linked anchors existed, on 2026-11-26. The primary-reference column shows where to verify a sheet; those links were load-checked, and only the ones cited in the errata were searched for supporting text.

**Priority:** P1 = new knowledge; P2 = sheet likely to be opened often; P3 = convenience.

**Source:** "G:" names the guide's part (all at the one URL above). "added" means the page is this plan's proposal.

| # | Page | Kind | Source | Already covered in | Coverage | Primary reference | Pri |
|---|---|---|---|---|---|---|---|
| **1** | **Choosing** | | | | | | |
| 1.1 | Should you interview in Rust: your fluency, the role, the format, what the judge or editor offers | concept | G: "Why Rust?", "Why would you..." | none found | **gap** | none; present as advice, not fact | P3 |
| **2** | **Values and text** | | | | | | |
| 2.1 | Numbers: `usize` against signed, `try_from` against `as`, overflow families, floats, min and max | api | G: primitives | `std_tour/std_integer_methods_overflow.rs`, `std_float_methods_total_order.rs` | covered | [operators](https://doc.rust-lang.org/reference/expressions/operator-expr.html), [profiles](https://doc.rust-lang.org/cargo/reference/profiles.html) | P2 |
| 2.2 | Strings: bytes, chars and byte offsets; split, find, build, parse | api | G: strings | `language/strings.rs`, `std_tour/std_str_search_split_parse.rs`, `std_char_ascii_unicode.rs`, `std_string_building_utf8.rs` | covered | [`str`](https://doc.rust-lang.org/std/primitive.str.html), [`String`](https://doc.rust-lang.org/std/string/struct.String.html) | P2 |
| 2.3 | Pattern matching: guards, `let else`, `while let`, slice patterns | api | G: pattern matching | `language/pattern_matching.rs` | covered | [patterns](https://doc.rust-lang.org/reference/patterns.html) | P3 |
| **3** | **Sequences** | | | | | | |
| 3.1 | Arrays and slices: access, split, `windows`, `chunks` | api | G: arrays and slices | `std_tour/std_slice_chunks_windows_split.rs`, `std_array_tuple_unit_never.rs` | covered | [slice](https://doc.rust-lang.org/std/primitive.slice.html) | P3 |
| 3.2 | `Vec`: cost of each edit, `swap_remove`, `retain`, `dedup`, grids | api | G: Vec | `std_tour/std_vec_vecdeque_methods.rs` | covered | [`Vec`](https://doc.rust-lang.org/std/vec/struct.Vec.html) | P2 |
| 3.3 | Iterators: item types, adapters, consumers, laziness | api | G: iterators | `language/iterator_adapters.rs`, `std_tour/std_iterator_adapters_lazy.rs`, `std_iterator_consumers.rs` | covered | [`std::iter`](https://doc.rust-lang.org/std/iter/index.html) | P2 |
| 3.4 | Sort and binary search: stable or unstable, keys, `partition_point`, duplicates | api | G: sorting and searching | `std_tour/std_slice_search_sort_binary.rs`, `algorithms/sorting_searching.rs` | covered | [slice](https://doc.rust-lang.org/std/primitive.slice.html) | P2 |
| **4** | **Lookup and ordering** | | | | | | |
| 4.1 | `HashMap` and `HashSet`: entry API, counting, set operations | api | G: HashMap and HashSet | `std_tour/std_hashmap_entry_api_patterns.rs` | covered | [`HashMap`](https://doc.rust-lang.org/std/collections/struct.HashMap.html), [`HashSet`](https://doc.rust-lang.org/std/collections/struct.HashSet.html) | P2 |
| 4.2 | `BinaryHeap`: max and min heap, custom order, lazy deletion | api | G: BinaryHeap | `std_tour/std_btree_binaryheap_ordered.rs`, `interview/stacks_queues_heaps_questions.rs` | covered | [`BinaryHeap`](https://doc.rust-lang.org/std/collections/struct.BinaryHeap.html) | P2 |
| 4.3 | `VecDeque`: queue, BFS levels, monotonic window | pattern | G: queues and deques | `std_tour/std_vecdeque_linkedlist_ring_buffers.rs`, `interview/stacks_queues_heaps_questions.rs` | covered | [`VecDeque`](https://doc.rust-lang.org/std/collections/struct.VecDeque.html) | P2 |
| 4.4 | Which collection, by the operation you need | comparison | added | `std_tour/std_collections_choice_guide.rs` | covered | [`std::collections`](https://doc.rust-lang.org/std/collections/index.html) | P2 |
| **5** | **Bits** | | | | | | |
| 5.1 | Masks, subsets, lowest set bit, shift limits | pattern | G: bit manipulation | `algorithms/bit_tricks.rs`, `bit_manipulation_real_world.rs`, `interview/intervals_greedy_bit_questions.rs` | covered | [`u32`](https://doc.rust-lang.org/std/primitive.u32.html) | P3 |
| **6** | **Linked structures and graphs** | | | | | | |
| 6.1 | Linked lists: `Option<Box<_>>`, `take`, and why cycle questions need another representation | pattern | G: linked lists | `interview/linked_lists_in_rust.rs` | covered | [`Option::take`](https://doc.rust-lang.org/std/option/enum.Option.html#method.take), [`Box`](https://doc.rust-lang.org/std/boxed/struct.Box.html) | P2 |
| 6.2 | Binary trees: representations, traversals, recursion depth, ancestors | pattern | G: trees | `interview/binary_trees_in_rust.rs` | covered | [`RefCell`](https://doc.rust-lang.org/std/cell/struct.RefCell.html) | P2 |
| 6.3 | Graphs: adjacency lists, BFS, DFS, Dijkstra, union-find | pattern | G: graphs | `interview/graphs_and_union_find_questions.rs`, `algorithms/union_find.rs`, `dijkstra.rs` | covered | [union-find analysis](https://cp-algorithms.com/data_structures/disjoint_set_union.html) | P2 |
| **7** | **Under pressure** (replaces the closing note) | | | | | | |
| 7.1 | Traps by outcome: will not compile, panics, silently wrong, slower than claimed | comparison | added, seeded by the errata below | pieces across `std_tour/` and `language/borrowck_patterns.rs`; no single page found | **gap** | per row, see errata | P1 |
| 7.2 | Checking an answer fast: edge-case list, small brute-force oracle, seeded random cases | testing | added | `dev_tools/testing_patterns.rs`, `shrinking.rs` | partial | [writing tests](https://doc.rust-lang.org/book/ch11-01-writing-tests.html) | P2 |
| 7.3 | A local harness for judge-style code: given structs, builders from lists, reading stdin | build | added | `std_tour/std_io_stdio_terminal_text_processing.rs`; builders may exist in the list and tree recipes (not checked) | partial | [`std::io`](https://doc.rust-lang.org/std/io/index.html) | P3 |

## Counts

19 pages in 7 chapters: **2 gap** (1.1, 7.1), **2 partial** (7.2, 7.3), **15 covered** (new work there is only the sheet).
Priority P1: 1 page (7.1). Build 7.1 first. If the owner does not want near-duplicate sheets, ship 7.1, 7.2 and an index page of links for chapters 2-6.

## Errata: do not carry these into a page

"Checked" means compared with the linked primary source, or tried with rustc 1.98.1 (edition 2024) on a small file outside the repo. The compile checks used reduced copies of the guide's snippets in a scratch directory. I did not compile the rest of the guide's code.

| Topic | Guide says or shows (paraphrased) | Correct | Evidence |
|---|---|---|---|
| Linked list | its `has_cycle` function is a working cycle check | It does not compile: `?` on an `Option` in a function returning `bool` (E0277). Also, a list made only of owned `Box` links cannot be built into a cycle in safe code, so the question needs indices or shared pointers | compiled; the cookbook's `linked_lists_in_rust.rs` makes the same ownership point. [`Box`](https://doc.rust-lang.org/std/boxed/struct.Box.html) |
| Arrays | a length check written as `&arr[..3].len() == 3` | Does not compile (`&usize` against an integer). Even repaired, slicing first panics on a shorter array, so it checks nothing | compiled |
| Sorting | `sort` is TimSort | `sort` is stable; the documented current implementation is based on driftsort, and may change. `cookbook/examples/language/implementing_std_traits.rs` line 81 has a comment saying "timsort" that is worth fixing too | [slice, current implementation](https://doc.rust-lang.org/std/primitive.slice.html) |
| Sorting | sorting an immutable vector panics | It is a compile error (E0596) | compiled |
| Binary search | `partition_point` returns the first index where the predicate becomes true | It returns the first index of the second partition: where the predicate first becomes **false**. The data must be partitioned by that predicate | [slice](https://doc.rust-lang.org/std/primitive.slice.html), run |
| Binary search | presented without the duplicate case | With several matches, any one may be returned | same page |
| Heap | `into_sorted_vec` gives descending order | Ascending (for a `Reverse` heap, ascending by the wrapper) | [`into_sorted_vec`](https://doc.rust-lang.org/std/collections/struct.BinaryHeap.html#method.into_sorted_vec), run. The `Reverse` remark follows from its `Ord` and was not run |
| Strings | slicing bytes off a UTF-8 boundary panics | Slicing a `&[u8]` ignores UTF-8 boundaries. Range-slicing a `str` off a boundary panics | [`str`](https://doc.rust-lang.org/std/primitive.str.html); byte case run |
| Strings | `s[3]` would panic or fail to compile | With an integer index it fails to compile (E0277) | compiled |
| Strings | invalid bytes cause runtime panics; the unchecked conversion is safe for ASCII | `from_utf8` returns an error; a panic comes from unwrapping it. `from_utf8_unchecked` is `unsafe`, and the caller must guarantee valid UTF-8 | [`String`](https://doc.rust-lang.org/std/string/struct.String.html) |
| Overflow | debug panics, release wraps | That is the default profile behaviour, set by `overflow-checks`; it can be changed | [profiles](https://doc.rust-lang.org/cargo/reference/profiles.html#overflow-checks) |
| Union-find | O(α(n)) with path compression | The guide's structure has no union by rank or size. The α(n) bound is for both together; compression alone has a logarithmic amortised bound | [cp-algorithms](https://cp-algorithms.com/data_structures/disjoint_set_union.html) (secondary source) |
| Bits | isolates the lowest bit with `x & (!x + 1)` | The guide's example value works. As a general formula the `+ 1` overflows for unsigned zero (and for a signed type's minimum), which panics with overflow checks. Use `x & x.wrapping_neg()` | unsigned-zero overflow run; the signed case is arithmetic reasoning. [`wrapping_neg`](https://doc.rust-lang.org/std/primitive.u32.html#method.wrapping_neg) |

Weaknesses by inspection (not run):

- Its lowest-common-ancestor function returns a found value even when the other target is absent. State the "both exist" precondition.
- Recursive traversals can overflow the stack on very deep inputs. The guide mentions this only briefly.
- Casting between `i32` and `usize` with `as` is offered as the quick fix. A sheet should show when a negative value makes that wrong and offer `try_from`.

Unverified, so do not state as fact: what interviewers expect; how well puzzle platforms support Rust; the exact `ListNode` or `TreeNode` definitions a given platform supplies (the guide shows a `Box` tree; check the platform's current template, and note that the cookbook's tree recipe also shows an `Rc<RefCell<_>>` shape); "asked: very common" style frequency labels, including those already in cookbook headers; relative speed of `chars()` and bytes.

## Rules for whoever writes the pages

- Write each sheet from the std documentation and the cookbook recipe, not from the guide. One credit line on the section's front page.
- Compile and run every snippet.
- Keep FlowForge stage topics out of graph sheets: the existing graph recipe omits topological sort, directed cycle detection and critical path on purpose. Keep that, although the guide mentions some of them.
- Check the anneal plan's spoiler rule (`learn-rust/docs/COOKBOOK.md` §5) before publishing sheets that overlap its DSA exercises.
