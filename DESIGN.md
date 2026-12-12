---
name: Strata
description: A repository's git history read as a forecaster's synoptic chart.
colors:
  paper: "#f1f4f3"
  paper-raised: "#fafbfb"
  paper-sunk: "#e6ebea"
  rail: "#14243a"
  rail-raised: "#1d324e"
  rail-ink: "#e9eef4"
  rail-ink-2: "#a9b8c9"
  ink: "#18212b"
  ink-2: "#44515e"
  ink-3: "#5b6875"
  hairline: "rgb(24 33 43 / 0.12)"
  hairline-strong: "rgb(24 33 43 / 0.22)"
  isobar: "rgb(24 33 43 / 0.34)"
  heat-0: "#dce5e6"
  heat-1: "#a9cbd8"
  heat-2: "#f2d98b"
  heat-3: "#eda653"
  heat-4: "#d9622f"
  heat-5: "#a8291f"
  front-warm: "#c2362a"
  front-cold: "#2f62ae"
  tint-1: "#d9e1ea"
  tint-2: "#a7b8cc"
  tint-3: "#5d7693"
  own-gone: "#fbfcfc"
  focus: "#2f62ae"
  danger: "#a8291f"
typography:
  display:
    fontFamily: "'Public Sans Variable', 'Public Sans', system-ui, sans-serif"
    fontSize: "clamp(2rem, 1.2rem + 2.4vw, 3.25rem)"
    fontWeight: 600
    lineHeight: 1.06
    letterSpacing: "-0.025em"
  headline:
    fontFamily: "'Public Sans Variable', 'Public Sans', system-ui, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 500
    lineHeight: 1.15
    letterSpacing: "-0.01em"
  title:
    fontFamily: "'Public Sans Variable', 'Public Sans', system-ui, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 600
    letterSpacing: "-0.01em"
  body:
    fontFamily: "'Public Sans Variable', 'Public Sans', system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.45
    fontFeature: "tnum"
  label:
    fontFamily: "'Public Sans Variable', 'Public Sans', system-ui, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 400
  caption:
    fontFamily: "'Public Sans Variable', 'Public Sans', system-ui, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 400
  mono:
    fontFamily: "'JetBrains Mono', ui-monospace, 'SFMono-Regular', monospace"
    fontSize: "0.92em"
    fontWeight: 400
rounded:
  row: "6px"
  control: "8px"
  panel: "12px"
  full: "999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
  2xl: "32px"
  3xl: "48px"
components:
  button:
    backgroundColor: "{colors.paper-raised}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "0 14px"
    height: "34px"
  button-hover:
    backgroundColor: "{colors.paper-sunk}"
  button-primary:
    backgroundColor: "{colors.rail}"
    textColor: "{colors.rail-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "0 14px"
    height: "34px"
  button-primary-hover:
    backgroundColor: "{colors.rail-raised}"
  segment:
    backgroundColor: "{colors.rail-raised}"
    textColor: "{colors.rail-ink-2}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "4px 10px"
  segment-selected:
    backgroundColor: "{colors.rail-ink}"
    textColor: "{colors.rail}"
  list-row:
    textColor: "{colors.ink}"
    rounded: "{rounded.row}"
    padding: "6px 8px"
    height: "36px"
  list-row-hover:
    backgroundColor: "{colors.paper-sunk}"
  input:
    backgroundColor: "#ffffff"
    textColor: "{colors.ink}"
    typography: "{typography.mono}"
    rounded: "{rounded.control}"
    padding: "0 12px"
    height: "36px"
  tooltip:
    backgroundColor: "{colors.rail}"
    textColor: "{colors.rail-ink-2}"
    typography: "{typography.label}"
    rounded: "{rounded.control}"
    padding: "8px 12px"
---

# Design System: Strata

## Overview

**Creative North Star: "The Synoptic Chart"**

Strata draws a repository the way a forecaster draws weather. Change is the weather and hotspots are pressure systems. The ground is cool chart paper, the top rail is deep synoptic navy, text is ink-navy, and the structure of every surface is 1px hairlines rather than boxes. One family (Public Sans) carries all prose and figures; JetBrains Mono is kept for file paths, hashes and the API-key field.

Colour is information. A meteorological temperature ramp runs from pale cool through amber to deep red and means exactly one thing: how often a file changed in the chosen window. Everything that is not change heat (ownership, coupling, meters, arcs, the selected state) is drawn in navy tints and ink. The chart's own symbols do the expressive work: concentric isobar rings inside hot circles, and warm-front and cold-front segments for trend.

The app is dense and calm: a summary strip of large tabular figures, a circle-pack map taking roughly 62% of the width, and a ranked list or inspector in the remaining 38%. It is a light-theme instrument built for daylight desks and screen-shares.

**Key Characteristics:**
- Cool chart-paper ground with a single deep navy rail.
- Temperature ramp reserved for change heat; navy tints for every other encoding.
- Isobar rings (heat level minus one) as the signature mark on hot files.
- Front-segment glyphs (two half-discs warm, two triangles cold) for trend.
- Hairline structure, almost no shadow, small radii.
- Tabular numerals throughout.

## Colors

A quiet paper-and-navy chrome with one data ramp that is allowed to be loud.

### Primary
- **Synoptic Navy** (rail): the top rail, primary buttons, tooltips, the terminal block on the landing page, coupling arcs, meter fills, the at-risk hatch and the selected-file ring (`--select` aliases it).
- **Raised Navy** (rail-raised): segmented-control track, rail icon hover, primary button hover.
- **Rail Ink / Rail Ink Muted** (rail-ink, rail-ink-2): selected and resting text on the rail.

### Secondary (data: change heat)
- **Temperature Ramp** (heat-0 to heat-5): heat-0 is "not changed in this window"; levels 1 to 5 follow a log scale of revisions so one very busy file does not flatten the rest. Used for map circle fills in the Hotspots lens, the list swatches, the legend key and the barograph's peak marker.

### Tertiary (data: trend and other encodings)
- **Warm Front Red** (front-warm) and **Cold Front Blue** (front-cold): trend glyphs only, in the list, the legend, the inspector and on the map.
- **Navy Tints** (tint-1, tint-2, tint-3): ownership and coupling. Owner active is tint-2, owner quiet is tint-1, owner gone is near-white (own-gone) with an ink-3 hairline on the map. Coupled files are tint-1; partners of the selected file are tint-3.

### Neutral
- **Chart Paper** (paper): page ground, source and prose blocks.
- **Raised Paper** (paper-raised): side panel, secondary buttons, map zoom-out control.
- **Sunk Paper** (paper-sunk): hover fill for rows and buttons, meter tracks, skeleton bars.
- **Ink, Ink 2, Ink 3** (ink, ink-2, ink-3): primary text, secondary text, labels and metadata.
- **Hairline, Strong Hairline, Isobar** (translucent ink at 12%, 22%, 34%): row dividers and panel edges, control borders and circle strokes, isobar rings and folder outlines.
- **Focus Blue** (focus): the 2px focus outline. **Danger** (danger): error text and invalid input borders.

### Named Rules
**The Heat Is Data Rule.** The temperature ramp encodes change frequency and nothing else. Ownership, coupling, strength meters and selection use navy tints and ink. A new encoding never borrows a heat step.

**The Navy Tint Rule.** Any categorical or strength encoding that is not change heat uses tint-1 to tint-3 (light to strong), with rail for the strongest mark (arcs, meters, the at-risk hatch).

**The Second Channel Rule.** Colour is never the only channel: heat also shows as isobar ring count, circle size, rank and number; ownership also shows as hatch and stroke; trend shows as glyph shape plus text label in the legend and inspector.

## Typography

**Display Font:** Public Sans Variable (with Public Sans, system-ui)
**Body Font:** Public Sans Variable
**Label/Mono Font:** JetBrains Mono 400 (with ui-monospace, SFMono-Regular)

**Character:** A plain, public-service grotesque that reads like chart annotation, paired with a mono that makes every path look like something you could paste into a terminal.

### Hierarchy
- **Display** (600, clamp 2rem to 3.25rem, 1.06): landing hero headline only, balanced, max 14ch.
- **Headline** (500, 1.5rem, 1.15): summary figures and the bus-factor number; section titles on the landing page use the same size at 600.
- **Title** (600, 1.25rem): panel headings (Hotspots, Coupling, Knowledge) and the inspector file title (400 with the base name at 500).
- **Body** (400, 0.875rem, 1.45): default UI text; prose blocks use 0.8125rem at 1.6 with a 60 to 68ch measure.
- **Label** (400, 0.8125rem): legend, hints, rail controls, figure labels, row metadata.
- **Caption** (400, 0.75rem): table headers, fact labels, commit meta, barograph axis.
- **Mono** (400, 0.92em): file paths (directory in ink-3, base name in ink), commit hashes, the key and repo inputs.

### Named Rules
**The One Family Rule.** Public Sans for everything that is not a path, hash or typed key. No second display face.

**The Tabular Rule.** The body sets `font-variant-numeric: tabular-nums`, so ranks, scores and counts align in columns without extra work.

**The Sentence Case Rule.** Labels and headers are sentence case at normal tracking; nothing is uppercased or letter-spaced.

## Layout

The app shell is a two-row grid: a 56px navy rail, then the workspace. The workspace is two columns, `minmax(0, 1.65fr)` for the chart and `minmax(360px, 1fr)` for the side panel (about 62/38). The chart column stacks summary strip, map and legend with 12px gaps and 20px 24px 16px padding; the side panel scrolls on its own and is separated by a single left hairline. The rail is a three-column grid: brand and repo on the left, lens tabs centred, window control, bot switch and export on the right.

Spacing steps are 4, 8, 12, 16, 24, 32 and 48px; panels pad 20px 24px 32px, list rows 6px 8px with a 36px minimum height, and the landing page uses 40px side gutters and 64px section padding inside a 1440px maximum width.

Responsive behaviour:
- **Below 1100px**: the rail becomes two rows; lens tabs move to a 44px second row.
- **Below 900px**: one column in reading order: summary (figures in a 2-column grid, barograph full width), then the ranked list showing 5 rows with a "Show all" link, then the map (square, at most 560px), then the legend. Selecting a file scrolls the inspector into view (instant under reduced motion).
- **Below 560px**: the rail becomes three rows (brand, controls, tabs that share the width equally) and inspector facts drop to two columns.
- **Landing below 960px**: hero and local sections become one column, the method grid stacks, and the repo form stacks input over button.

## Elevation & Depth

Strata is flat. Depth comes from tonal layers of paper (sunk, base, raised) and the navy rail, separated by hairlines. There is one shadow in the system, on the floating map tooltip, and one inset hairline used as a stroke on swatches and the switch track.

### Shadow Vocabulary
- **Tooltip lift** (`box-shadow: 0 6px 18px rgb(20 36 58 / 0.18)`): the map hover tooltip only, because it floats over data.
- **Inset hairline** (`box-shadow: inset 0 0 0 1px var(--hairline-strong)`): edges of colour swatches and dots so pale heat and tint steps stay visible on paper.

### Named Rules
**The Hairline Rule.** Structure is drawn with 1px lines (12% ink for dividers, 22% for control borders), not with cards or shadows. If a new region needs separation, give it a hairline or a paper tone.

## Shapes

Small, consistent radii: 6px for list rows, segments and the back link; 8px for controls, inputs, tooltips and bordered blocks; 12px for the one large dark block (the landing terminal); fully round for the snapshot badge, swatches and switch. The map itself is circles all the way down: folders are hairline-outlined circles, files are filled circles, isobars are concentric circles at 19% radius steps, and the selected file gets an outer ring 4px outside its edge. The brand mark is three concentric isobars around a warm centre.

## Components

### Buttons
- **Shape:** gently rounded (8px), 34px tall, 14px horizontal padding; the large variant is 44px tall with 18px padding.
- **Secondary (default):** raised paper with a strong hairline border, ink text at 500.
- **Primary:** navy fill and border with rail-ink text; hover goes to raised navy.
- **Hover / Active:** background shifts to sunk paper (or raised navy); press scales to 0.98 over 140ms.
- **Link:** an underlined ink-2 text button (3px underline offset) for "Show all" and similar secondary actions.

### Segmented control and switch (rail)
- **Segmented:** raised-navy track with 3px padding; segments are 6px-rounded text; the checked segment fills with rail-ink and its text turns navy.
- **Switch:** 28 by 16px track with a 12px thumb that slides 12px over 140ms.

### Lens tabs (navigation)
Rail text tabs in rail-ink-2; the selected tab turns rail-ink at 500 with a 3px bar on the rail's bottom edge, rounded on top. On narrow screens the tabs share the row equally.

### List rows
- **Style:** full-width buttons separated by hairlines, 36px minimum, 6px radius, sunk-paper hover.
- **Hotspot row:** rank (ink-3, right-aligned), heat swatch, path, trend glyph column (44px), normalised score (top file is 1.00, the sort key, weight 500) and changes as a secondary ink-3 column. Header cells share the row cells' widths so numbers sit under their labels.
- **Rank animation:** rows keep identity when the window changes and slide to their new rank (FLIP, 360ms, ease-out-quint); no animation under reduced motion.
- **Pair and risk rows:** two-line rows, with paths above and a navy strength meter (72 by 4px) or an ink-3 metadata line below.

### Inputs / Fields
- **Style:** white fill, strong hairline border, 8px radius, 36px tall (44px on the landing repo form), mono text.
- **Focus:** the global 2px focus-blue outline, offset 0 on inputs.
- **Error:** border turns danger red; error text in danger at 0.8125rem.

### Tooltip
Navy, 8px radius, 8px 12px padding, rail-ink-2 text with the file name in rail-ink at 500; it follows the pointer 14px down and right and carries the system's only shadow.

### Map (signature)
A circle-pack of the repository. Folder circles are hairline-outlined at 55% isobar opacity; file circles are filled by lens: heat ramp (Hotspots), navy tints (Coupling), ownership tints (Knowledge). In Hotspots, a file at heat level n draws n minus 1 isobar rings inside itself, each 19% of the radius smaller, skipped once a ring would be under 2.5px on screen. Warm-front glyphs sit above the five highest-ranked warming files. In Knowledge, at-risk files carry a 45-degree navy hatch (rail at 70%) and gone owners get an ink-3 outline. Coupling draws navy arcs whose width and opacity scale with coupling degree. Labels are paper-haloed ink, white on heat 4 and above. Zoom tweens the viewBox over 420ms with an ease-out curve; instant under reduced motion.

### Trend glyph
A 22 by 10 front segment: a 1.5px line with two half-discs on it (warming, front-warm) or two triangles (cooling, front-cold). Steady files show no glyph in the list and the word "Steady" where labelled. Two symbols on a line read as a front rather than an up arrow.

### Legend
A wrapping row of 0.8125rem labels: five heat-key circles at 22px, each drawn with its own isobar rings and labelled with the minimum revision count for that level, then the two labelled front glyphs, then a note on what size and rings mean. Coupling and Knowledge swap in tint swatches, an arc sample and the hatch swatch.

### Summary strip and barograph
Four figures: an 0.8125rem ink-3 label above a 1.5rem number at 500, with "of N" in ink-3 at body size. Beside them, a 44px barograph: navy 1.5px trace over a 7% navy fill, dashed hairline grid, the peak marked with a heat-4 dot.

## Do's and Don'ts

### Do:
- **Do** keep the temperature ramp (heat-0 to heat-5) for change frequency only, and draw ownership, coupling and strength in tint-1 to tint-3 and rail.
- **Do** pair every colour encoding with a second channel: isobar rings, size, rank, number, hatch, glyph shape or a text label.
- **Do** draw trend with the front-segment glyph (half-discs warm, triangles cold), never with arrows.
- **Do** set paths in JetBrains Mono with the directory in ink-3 and the base name in ink.
- **Do** separate regions with 1px hairlines and paper tones; keep radii at 6, 8 or 12px.
- **Do** let ranked rows keep their identity and move to their new rank, and honour reduced motion everywhere (FLIP, zoom, scroll).
- **Do** rank hotspots by normalised score with the top file at 1.00, and leave docs, config and manifests on the map but out of the ranking.

### Don't:
- **Don't** use a heat step to colour ownership, coupling, a meter or a categorical state.
- **Don't** introduce a second sans or a display face; Public Sans carries all non-code text.
- **Don't** add drop shadows; the tooltip is the only shadowed element. Group content with hairlines and paper tones, not shadowed cards.
- **Don't** use a dark theme or neon accents; the chart is a light, paper instrument.
- **Don't** uppercase or letter-space labels.
