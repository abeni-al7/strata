# Architecture

Strata has one analysis engine and three ways to run it.

```
                         ┌──────────────── one Go module ────────────────┐
 git log --numstat ──►   │ gitlog   parse the stream, follow renames     │
 files at HEAD     ──►   │ source   measure size and indentation         │
                         │ analysis hotspots, coupling, ownership        │──► report.json
                         │ scan     glue: run the three in order         │
                         └───────────────────────────────────────────────┘
                                              │
           ┌──────────────────────────────────┼──────────────────────────────────┐
           ▼                                  ▼                                  ▼
  strata (CLI, local)              strata export                       strata-cloud (Render)
  server on 127.0.0.1              writes report.json + web app        clones public GitHub repos,
  + embedded web app               to a folder for static hosting      caches reports in Postgres (Neon)
  + source excerpts                                                    web app on Vercel calls it
```

## Packages

| Package | Job | Depends on |
|---|---|---|
| `internal/gitlog` | Runs git and parses `log --numstat` into commits | git binary |
| `internal/source` | Reads files through `os.Root`; counts lines and indentation | filesystem |
| `internal/analysis` | Pure functions from commits and file metrics to a `Report`. No I/O, no clock | nothing |
| `internal/scan` | Runs the three above for one repository; applies exclude patterns | the three above |
| `internal/server` | Local HTTP server: report, source excerpts, static files, request guards | analysis |
| `internal/cloud` | Hosted API: input validation, job queue, rate limit, Postgres store | scan |
| `web` | React app, built by Vite and embedded into the CLI with `go:embed` | |

`analysis` being pure is what makes it testable. Its tests build commits in memory and check exact numbers.

## Data flow in the browser

The web app loads one `report.json` and keeps everything else in the URL hash (`#lens=coupling&window=1y&file=lib/router.js`), so any view can be bookmarked or shared and the back button undoes a file selection. Changing the window or bot filter picks a different precomputed slice of the report. Nothing is fetched again.

Where the report comes from depends on the build:

- CLI and snapshots: `report.json` next to `index.html`.
- Hosted build (`VITE_STRATA_API` set): bundled snapshots for three featured repositories, otherwise the Render API.

## Deployments

| Piece | Where | Notes |
|---|---|---|
| Web app | Vercel, project `strata` | Static build of `web/` with `VITE_STRATA_API` set |
| API | Render, service `strata-api`, Docker, Frankfurt | `projects/strata/Dockerfile`, free plan, so the first request after idle waits for a cold start |
| Database | Neon, project `strata`, eu-central-1 | One table, see `schema.sql`; the service uses the `strata_app` role |

## Decisions

The reasoning behind the main choices is in [adr/](adr/):

1. [Read history with the git CLI](adr/0001-read-history-with-the-git-cli.md)
2. [Follow renames with an alias map](adr/0002-follow-renames-with-an-alias-map.md)
3. [Indentation complexity as the size measure](adr/0003-indentation-as-the-complexity-measure.md)
4. [One report file for every view](adr/0004-one-report-file-for-every-view.md)
5. [Lock down the local server](adr/0005-local-server-threat-model.md)
6. [Gemini from the browser with the user's key](adr/0006-gemini-from-the-browser-with-the-users-key.md)
7. [Hosted analyses are queued and cached by commit](adr/0007-hosted-analyses-are-asynchronous-and-cached-by-commit.md)
8. [Hosted input and git hardening](adr/0008-hosted-input-and-git-hardening.md)
9. [Least-privilege database role](adr/0009-least-privilege-database-role.md)

## Known limits

- File level only; no function-level hotspots yet.
- The circle map is SVG. It stays smooth up to a few thousand files; very large monorepos would need a canvas renderer.
- The hosted queue lives in one process, so the API runs as a single instance.
