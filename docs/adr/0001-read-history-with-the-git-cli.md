# 1. Read history with the git CLI, not a Go git library

Status: accepted

## Context

Strata needs every non-merge commit with the files it touched, line counts per file and rename information. There are two ways to get that from Go: a pure Go implementation such as go-git, or the `git` binary the user already has.

go-git would mean computing every diff ourselves. On a 5,000-commit repository that is slow, and its rename detection doesn't match what developers see in `git log`. The git binary already does all of this in C, and every machine that has a repository to analyse also has git.

## Decision

Run `git log HEAD --no-merges --numstat -M` with a custom `--format` that starts each commit with an ASCII record separator (0x1E) and splits fields with a unit separator (0x1F). Parse the stream line by line while git is still writing it.

The command is built as an argument list and run with `exec.CommandContext`, never through a shell, so repository paths and names can't inject anything.

## Consequences

- express (5,700 commits) parses in about one second. The bottleneck is git, not Strata.
- The separators can't appear in names or subjects people type, so the parser doesn't need to handle quoting.
- Strata depends on git being installed. That holds for both the CLI's users and the container, which installs it.
- Merge commits are skipped. They repeat changes already counted in their parents and would double every number.
