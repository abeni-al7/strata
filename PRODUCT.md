# Product

<!-- impeccable:product-schema 1 -->

> Inferred from the owner's brief ("use the default choices"); no interview was run. Facts marked (inferred) are open to correction.

## Platform

web

## Stack

delegated: Go 1.26 single binary (analysis + local HTTP server, frontend embedded with `embed`), React + TypeScript + Vite frontend, d3-hierarchy for layout math only. Chosen so the tool installs as one file and runs offline.

## Users

Senior engineers, tech leads and engineering managers who inherit or steward a codebase. Situation: joining a team, planning a refactor, preparing a quarterly tech-debt case, or onboarding to an open-source repo. Job: find where the risk in a codebase actually lives, using evidence from version control rather than opinion. (inferred)

## Product Purpose

Strata reads a repository's git history locally and shows three things: hotspots (code that is both large and changed often), change coupling (files that keep changing together, even across module boundaries), and knowledge risk (files whose only real author has gone quiet). Success: within two minutes of running `strata ./repo`, a lead can name the three files they would refactor first and defend it with numbers.

## Positioning

Behavioral code analysis (Tornhill's "code as a crime scene" method) exists as CLIs that print CSV. Strata is the same method as a fast local instrument: one binary, no upload, bot commits filtered by default (automated accounts otherwise dominate hotspot edits), and a shareable static snapshot.

## Operating Context

Run from a terminal on a developer laptop, opened in a browser tab next to the editor. Often screen-shared in a planning meeting or pasted as a screenshot into a design doc or tech-debt proposal.

## Capabilities and Constraints

- Local only. Source never leaves the machine; the optional Gemini explanation is sent from the browser with the user's own key.
- Read-only on the repository.
- Time windows: 90 days, 1 year, all history. Bot filter on by default.
- Static export of a snapshot (no source code) for sharing.
- Undecided: function-level analysis (file-level only for v1).

## Evidence on Hand

No users, testimonials or benchmarks exist. Demo data must come from analysing real public repositories and be labelled with the repository and commit it came from.

## Product Principles

1. Every number traces back to commits the user can inspect.
2. Show the method, not a verdict: scores are explained, never a single magic grade.
3. Nothing leaves the machine unless the user sends it.
4. Fast on large repos: a 50k-commit history analyses in seconds.

## Accessibility & Inclusion

WCAG 2.2 AA. Color is never the only channel for hotspot intensity (size, rank lists and numbers carry it too). Full keyboard navigation of the map.
