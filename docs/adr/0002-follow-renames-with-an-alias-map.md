# 2. Follow renames with an alias map built newest-first

Status: accepted

## Context

`git log` reports a moved file under its old path in older commits. Without handling that, a file that moved from `lib/` to `src/` a year ago looks a year old, and its hotspot score drops for no real reason.

## Decision

git prints history newest first. While reading, keep a map from old path to new path. When a commit renames `old -> new`, record `alias[old] = current(new)`. Every later (older) commit that mentions `old` resolves through the map to today's name. Resolution is a short walk with a hard cap of 64 steps, so a cycle in odd histories can't loop forever.

Files that don't exist at HEAD are dropped after resolution. Strata only reports on code you can still change.

## Consequences

- One pass, no second git call per file (unlike `git log --follow`, which works on one file at a time).
- Rename detection uses git's similarity threshold. A move combined with a large rewrite shows up as a delete and an add, just as it does in `git log`.
