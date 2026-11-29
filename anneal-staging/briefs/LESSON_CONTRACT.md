# Lesson format contract (shared by the component builder and the lesson writers)

A hand-written lesson is one file: content/cookbook/lessons/<subject>/<page-id>.toml. It REPLACES the generated page with
the same id (same address). The writer copies from the generated page: title, module, chapter, chapter_order, order, and
`code` (paths under cookbook/). Then:

    kind = "lesson"
    lede = "one plain sentence"
    summary = """In short: 50-100 words, Markdown. What it is, when to use it, the main trade-off."""
    [[sections]]            # heading answers a question; body is the existing page Markdown (see docs/COOKBOOK.md)
    heading = "..."
    body = """..."""
    [[connections]]         # kind: "before" | "practise" | "returns" | "project"
    kind = "before"
    title = "..."
    link = "/cookbook/p/<id>"   # or "/p/<problem-id>" or "/rust/series/<id>"; optional for kind "project"
    why = "..."
    level = "related"       # optional, practise links only: related | similar | exact (exact stays closed until asked)
    [[sources]]             # as today

Three new fenced blocks inside a section body. The text inside each fence is TOML. Use ~~~ inside TOML multi-line strings
only if needed; code goes in ''' literal strings.

```stepper
caption = "What happens when the queue fills"
[[frame]]
title = "The queue is empty"
text = "One or two sentences."
lanes = [ { name = "Sender", items = ["ready"] }, { name = "Queue", items = [], slots = 2 }, { name = "Receiver", items = ["busy"] } ]
```

```walkthrough
file = "examples/.../x.rs"      # one of the page's `code` paths, relative to cookbook/
[[step]]
title = "Create the channel"
lines = "10-18"                  # inclusive line numbers in that file
text = "Markdown, 1-3 sentences."
```

```compare
takeaway = "What changed and what it costs."
[wrong]
title = "No limit"
code = \'\'\'...rust...\'\'\'
result = "What goes wrong, or the exact compiler error."
[fixed]
title = "A limit"
code = \'\'\'...rust...\'\'\'
result = "What happens now."
```
