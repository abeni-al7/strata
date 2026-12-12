# Strata: spec

## Problem

Every team has a few files that eat most of its time. They are big, they change all the time, and often only one person really understands them. Static analysis tools can't find these, because size alone isn't the problem. The evidence is in version control: which files keep changing, which files change together, and who wrote them.

Adam Tornhill's "Your Code as a Crime Scene" describes the method. The open-source tools that implement it (Code Maat, git-xray and similar) print CSV or text tables. You still have to build the picture yourself before you can show it to anyone.

## What Strata does

`strata ./repo` reads the repository's history locally, analyses it in a few seconds, and opens a page in the browser with three lenses over one map of the codebase:

1. **Hotspots.** Each file is a circle sized by its code size. Its colour and its ring count show how often it changed in the chosen window. A ranked list beside the map gives the same order as numbers.
2. **Change coupling.** Pairs of files that keep changing in the same commits, drawn as lines across the map. Coupling across folders usually means a missing abstraction or a hidden dependency.
3. **Knowledge.** Who wrote each file, and whether that person is still around. Files written mostly by someone who has been quiet for months are flagged. The bus factor is the smallest number of people whose departure would leave more than half the files with nobody who knows them.

Selecting a file opens an inspector: its numbers, its recent commits, its coupled partners and its owners. You can optionally ask Gemini, with your own API key, to explain why the file might be a hotspot.

## Requirements

- Time windows: last 90 days, last year, all history.
- Bot commits (dependabot, renovate, CI accounts) are excluded by default and can be included with a toggle. Recent research found automated accounts make most hotspot edits in many repos, so leaving them in hides the human signal.
- Renames are followed, so a file keeps its history after a move.
- Vendored, generated, lock and changelog files are skipped by default; `--exclude` adds more.
- `strata export` writes a static snapshot (report plus frontend, no source code) that can be hosted anywhere.
- Hosted mode (`strata-cloud`): paste a public GitHub URL and get the same report. Reports are cached in Postgres by repository and commit.

## Non-goals (v1)

- Function-level analysis. File level only.
- Private repositories in hosted mode.
- Editing anything. Strata is strictly read-only.

## Definitions

| Term | Meaning |
|---|---|
| Revisions | Non-merge commits that touched the file in the window |
| Complexity | Indentation complexity: the sum of logical indent levels over non-blank lines |
| Hotspot score | normalised revisions × normalised complexity, rescaled so the top file is 1 |
| Trend | Warming if the second half of the window has at least 3 changes and twice the first half; cooling for the reverse |
| Coupling degree | shared commits ÷ the average revisions of the two files. Pairs need 3+ shared commits and a degree of 0.3 or more. Commits touching more than 30 files are ignored. |
| Owner | The author who added the most lines to the file over all history |
| Knower | The owner, or anyone who added at least 25% of the file's lines |
| At risk | The owner wrote 75%+ of the file and hasn't committed in 90+ days |

## Success

Within two minutes of running Strata on a repository they know, a tech lead can name the three files they'd refactor first and back that up with numbers on screen.
