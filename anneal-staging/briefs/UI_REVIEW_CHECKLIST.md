# UI review checklist (the owner's words: "misalignment, padding issues, inconsistencies in design, reusable components,
# things looking off or not matching new designs, spacing and grouping issues etc")

1. Alignment: left/right edges, baselines, columns and icons that should line up and don't; uneven card heights in a row.
2. Padding and spacing: unequal inner padding, cramped or loose areas, uneven gaps between like items, spacing off the 4/8px rhythm, content touching borders.
3. Grouping: related things far apart or unrelated things crowded; headings nearer the previous block than their own; orphaned controls; unexplained empty space; unbalanced columns.
4. Consistency: the same element looking different across pages (page title, breadcrumb, hero, card, pill/chip, button, tab, filter, table, progress bar, empty/loading/error state, panel header), differing radii, borders, font sizes, weights, colours, casing, wording.
5. Reuse: the same component built more than once (list the files and classes) and what the one shared component should be.
6. Mismatch with the new design: compare with docs/mockups/*.html and with the newest redesigned pages; pages or states still in the old style.
7. Looks off: clipping, overlap, truncation, awkward wrapping, very long lines, text walls, tiny targets, weak contrast, sideways scroll, visible scrollbars, sticky bars covering content, layout jumps.
8. Widths 1500, 1100, 390; dark and light; ultra-wide 2200 for full-width pages; real states (empty, solved, error, long titles).
Respect the owner's earlier decisions: full-width pages, icon-only top navigation, no card top colour strips, no extra side panes, no scrollbars, nothing dropped.
