---
version: 1
slug: "web-src-app-tsx"
primary_target: "web/src/App.tsx"
related_targets: []
---

Scope: the Strata app shell (single page, three lenses over one map). Mode: Operate.
Audience: senior engineers and engineering managers reading their repo's history. Task: find and defend the top refactor targets; inspect one file's evidence.
Constraints: local only, light theme (daylight desk + screen-share), WCAG 2.2 AA, keyboard-navigable map, color never the only channel.
Decision: owner said "use the default choices"; the assigned roll was taken without a decision page. Challengers judged in-thread: gate board competitive (kept: row identity on rerank), design annual declined (kept: one family, hairline discipline), others declined.

## Direction contract

THESIS: The repo read as a forecaster's synoptic chart: change is weather, hotspots are pressure systems. Refuses the dark neon "observability dashboard" and the generic card-grid analytics page.

OWN-WORLD: Cool chart-paper ground, a deep synoptic-navy top rail, ink-navy text, isobar hairlines. Data colour is a meteorological temperature ramp (pale cool to amber to deep red) used only for change heat. Warm-front red half-discs and cold-front blue triangles are the trend glyphs. Public Sans for everything, JetBrains Mono for paths and hashes.

STORY: The visitor sees where change concentrates, reads the ranked list, opens one file, and leaves with the evidence (revisions, authors, coupled partners, commit messages) and optionally a Gemini explanation.

FIRST VIEWPORT: Navy rail (repo, HEAD, lens tabs Hotspots/Coupling/Knowledge, window segmented control, bot filter switch, export). Summary strip of 4 figures. Left ~62%: circle-pack map, circles ringed with isobar contours whose count encodes change frequency. Right ~38%: ranked list that reranks in place on window change; selecting a file swaps in the inspector.

FORM: assigned direction, position 5 of 7 on my grounded list (meteorological synoptic chart). seed:4b2c13564f22762b. Signature move: isobar rings on hotspot circles plus front glyphs for warming/cooling files. Raise from gate board: list rows keep identity and animate rank on window change. Raise from design annual: one family, everything else built of 1px hairlines.

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
