# Rust practice, batch one (staged, not integrated)

20 problems in the `content/tracks` layout, waiting for the owner's review. Nothing here is in the anneal repository.
The full gap list is in anneal's `docs/rust-practice/GAPS.md`. Cookbook references are in `cookbook-refs.toml`.

## What is here

| Folder | Kind | Problems |
|---|---|---|
| `l8-error-design` | new track | import-errors, fix-lost-context |
| `l10-macros` | new track | fix-macro-hygiene |
| `s6-iterators` | new track | merge-sorted-streams |
| `s7-smart-pointers` | new track | fix-observer-leak |
| `s9-io-filesystem` | new track | bounded-line-reader |
| `c4-async-tokio` | new track | fix-cancel-safe-reader, bounded-fan-out, drain-with-deadline |
| `y5-testing-verification` | new track | catch-the-broken-queue, shrink-failing-input |
| `y12-database-internals` | new track | mvcc-snapshot-isolation |
| `y13-distributed-systems` | new track | or-set-crdt |
| `y14-parsers-languages` | new track | pratt-parser |
| `b1-http-axum` | new track (see "Section B") | api-error-response |
| `b2-tower-middleware` | new track | fix-poll-ready |
| `b5-resilience` | new track | fix-webhook-verify |
| `c1-threads-shared-state` | **addition** | fix-transfer-deadlock |
| `f4-hashing-structures` | **addition** | lru-cache-arena |
| `f7-io-serialization` | **addition** | wire-format-json |

L8, L10, S6, S7, S9, C4, Y5, B1, B2 and B5 use the codes and names planned in `docs/CURRICULUM.md`. Y12, Y13 and Y14 are
new codes (Y11 is left for the build-a-project path in `docs/RUST_PRACTICE.md`). Each new track has only the stages that
have a problem; the later stages in CURRICULUM can be added to `track.toml` when written.

## Integration

### 1. Content

Copy each new track folder to `content/tracks/`. For the three additions copy only the problem folder:

```sh
cp -R c1-threads-shared-state/problems/fix-transfer-deadlock <anneal>/content/tracks/c1-threads-shared-state/problems/
cp -R f4-hashing-structures/problems/lru-cache-arena       <anneal>/content/tracks/f4-hashing-structures/problems/
cp -R f7-io-serialization/problems/wire-format-json        <anneal>/content/tracks/f7-io-serialization/problems/
```

Do not copy `README.md` or `cookbook-refs.toml` into `content/`.

**Existing content lines that must change: none.** The new `order` values fit the loader's rules as they are:

| Addition | `stage` | `order` | Why no renumbering |
|---|---|---|---|
| `c1-fix-transfer-deadlock` | `understand-it` | 0 | it sits with `blocking-queue`, before the `build-it` stage |
| `f4-lru-cache-arena` | `tables` | 5 | after `open-addressing-map` (4), same stage and level |
| `f7-wire-format-json` | `encodings` | 3 | after `posting-list-codec` (2), same stage and level |

The track pages print `order`, so C1 will show a problem numbered `00`. If that is unwanted, change `order` in the four C1
files instead (new one 1, `blocking-queue` 2, `fair-semaphore` 3, `rwlock-writer-preferring` 4). `order` is not part of
any id.

**Optional** `summary` edits in `track.toml`, because the current ones list the track's problems:

- `c1-threads-shared-state`: append "Then fix a bank that deadlocks."
- `f4-hashing-structures`: append "and an O(1) LRU cache."
- `f7-io-serialization`: append "plus a serde mapping for a wire format you do not control."

Adding problems to C1, F4 and F7 lowers those tracks' readiness percentage (readiness divides by all problems). No
stored data changes. No id is renamed, removed or renumbered, and nothing goes in `retired.txt`.

### 2. The new tracks will not appear on the Rust tab by themselves

`/rust` builds its cards from the hand-kept list `PLANNED` in `web/src/curriculum.ts`. As read on 2026-11-26 (another
session was editing the web app, so check again):

- Add `PLANNED` entries for L8, L10, S6, S7, S9, C4, Y5, Y12, Y13, Y14, B1, B2 and B5. The array order is the display
  order. `planned` is the planned size: use CURRICULUM's (L8 16, L10 12, S6 22, S7 20, S9 14, C4 26, Y5 14, B1 16, B2 12,
  B5 12) or, to match the written tracks listed today, the written count.
- Raise `planned` for C1 (3 to 4), F4 (4 to 5) and F7 (2 to 3).
- Add `BLURB` lines for Y12, Y13, Y14, B1, B2 and B5 (L8, L10, S6, S7, S9, C4 and Y5 should already have one).

### 3. Section B is not wired into the web app

B4 has the same problem today.

- `web/src/api.ts`: `Section` has no `"B"`.
- `web/src/curriculum.ts`: `SECTION_NAMES` needs `B: "Backend Rust"`, and `NAV_SECTIONS.rust` needs `"B"`. Check the
  section colour map that goes with them.
- `crates/api/src/progress.rs`: the `rust` area in `AREAS` lacks `Section::Backend`.

### 4. Cookbook references need a field

`ProblemFile` denies unknown fields and has nothing that can hold a page link (`related` holds track codes), so the
references are in `cookbook-refs.toml`. To use them:

1. `crates/content/src/model.rs`: add `#[serde(default)] pub cookbook: Vec<CookbookRef>` to `ProblemFile`, with
   `level` (`related`, `similar` or `exact`), `page`, `section: Option<String>` and `note`.
2. `crates/content/src/catalog.rs`: after the cookbook is loaded, report a `page` that is not in `catalog.cookbook.pages`,
   and a `section` that is not `cb-<slug of one of its headings>` (the rule is `anchorOf` in
   `web/src/pages/cookbook/shared.tsx`).
3. Move each entry into its `problem.toml` as `[[cookbook]]` tables.
4. API: send the list with the problem. Web: three **closed** disclosures in the Hints tab, in the order related,
   similar, exact, each linking to `/cookbook/p/<page>#<section>`. This is a UI change, so it needs a mockup first.

### 5. After copying

```sh
cargo run -q -p anneal-cli -- validate
cargo run -q -p anneal-cli -- verify <each track code>
```

- 9 problems use vendored crates (tokio, tokio-util, serde, serde_json, anyhow, thiserror, axum, tower, sha2, hex are
  the set). They were verified with the **host**
  runner only. Run at least one per crate in the Docker sandbox, and check that the editor's rust-analyzer resolves
  them.
- `s9-bounded-line-reader` uses `[perf] count_allocs = true`.
- `docs/CURRICULUM.md` and `docs/HANDOFF.md` counts need updating.
