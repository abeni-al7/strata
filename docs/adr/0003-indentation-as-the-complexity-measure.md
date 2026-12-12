# 3. Indentation complexity as the size measure

Status: accepted

## Context

A hotspot is a file that is both busy and complicated. "Complicated" needs a number that works for every language in a repository: Go, TypeScript, Python, YAML, shell. Real parsers for each would be a project of their own.

## Decision

Sum the logical indent levels of every non-blank line. A tab is one level. For spaces, the file's own unit is the greatest common divisor of its space indents, clamped to 2 to 8. Studies (Hindle, Godfrey and Holt, 2008) found indentation tracks cyclomatic complexity closely, and it costs one pass over the bytes.

The hotspot score is normalised revisions times normalised complexity, rescaled so the top file scores 1.

## Consequences

- The first version assumed four spaces per level, and two-space JavaScript scored half as complex as it is. Detecting the unit per file fixed that. A test covers it.
- Flat files (prose, JSON, lock files) score near zero, which is the intent. Changelogs and lock files are also excluded by default because they change on every release.
- Minified code would score as flat, but it is excluded by pattern anyway.
