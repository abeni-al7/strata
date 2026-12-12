# Strata

Strata reads a repository's git history and shows where the risk in a codebase actually lives:

- **Hotspots**: files that are both complex and changed all the time.
- **Change coupling**: files that keep changing in the same commits, often across folders.
- **Knowledge risk**: files written almost entirely by someone who has stopped committing, plus the repository's bus factor.

It's the method from Adam Tornhill's *Your Code as a Crime Scene*. Strata packages it as one Go binary with a map you can click through, instead of a CLI that prints CSV.

**Try it:** [strata-forensics.vercel.app](https://strata-forensics.vercel.app). Pick a featured repository or paste any public GitHub one.

![Strata showing the hotspot map of expressjs/express](docs/media/strata-demo.gif)

Full walkthrough, including a Gemini explanation of the top hotspot: [docs/media/strata-demo.mp4](docs/media/strata-demo.mp4)

## Run it on your own code

You need Go 1.26+, Node 22+ and git.

```sh
make build                     # builds the web app, then bin/strata and bin/strata-cloud
./bin/strata ~/code/your-repo  # analyses and opens http://127.0.0.1:7317
```

Useful flags:

| Flag | Default | Meaning |
|---|---|---|
| `--max-commits` | 100000 | Analyse only the newest N commits |
| `--exclude` | | Extra glob to skip, repeatable (vendored, lock and changelog files are skipped already) |
| `--port` | 7317 | Falls back to a free port if taken |
| `--no-open` | false | Don't open the browser |

`./bin/strata export --out snapshot/ ~/code/your-repo` writes a static copy (report plus web app, no source code) that any static host can serve.

## What you see

The map is a circle packing of the repository: folders hold files, and circle area is lines of code. On the hotspots lens, colour follows a temperature ramp and each heat step adds an isobar ring. Intensity is readable without relying on colour, and the ranked list beside the map gives the same order as numbers.

Switch the window between 90 days, a year and all history. Rows keep their identity and slide to their new rank, so you can see what heated up. Bot accounts (dependabot, renovate, CI users) are hidden by default; in many repositories they make most of the commits.

Select a file to see its figures, the files it changes with, who owns it and its recent commits. In the local CLI you can also read the first 300 lines, and ask Gemini to explain whether it's worth refactoring. Gemini uses your own API key, sent from your browser straight to Google.

## How it's built

```
cmd/strata          CLI: analyse a local repository and serve it on 127.0.0.1
cmd/strata-cloud    hosted API on Render: analyse public GitHub repositories
internal/gitlog     run git log --numstat, parse it, follow renames
internal/source     measure files through os.Root (no path escapes)
internal/analysis   pure functions: hotspots, coupling, ownership, bus factor
internal/scan       the pipeline for one repository
internal/server     local server with DNS-rebinding and traversal guards
internal/cloud      job queue, rate limit, Postgres cache, git hardening
web/                React + TypeScript + Vite, embedded into the CLI
```

- [docs/SPEC.md](docs/SPEC.md): the problem, the requirements and the exact definitions of every number.
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md): packages, data flow and deployments.
- [docs/adr/](docs/adr/): nine short decision records, from "why shell out to git" to "why the database role can't create tables".

## Security notes

- The local server binds to loopback, accepts only GET, checks the `Host` header against DNS rebinding, refuses cross-site fetches and serves source only for files in the report, read through `os.Root`.
- The hosted API accepts only a GitHub `owner/name`. It builds the clone URL itself, runs git with HTTPS as the only transport and with hooks and credentials disabled, checks repository size first, rate-limits new analyses per client and never returns git's error output.
- The database role used by the service can read and write rows, nothing more.
- No API keys are stored anywhere. Gemini calls go from the browser to Google with the user's key.

## Tests

```sh
make test    # Go tests (parser, analysis numbers, guards, hosted flow) and web unit tests
make lint    # go vet, gofmt, TypeScript
```

The scan test builds a real repository with git, moves a file, and checks that its history follows the move.

## Deployment

| Piece | Where |
|---|---|
| Web app | Vercel project `strata`, built from `web/` with `VITE_STRATA_API` set |
| API | Render web service `strata-api`, Docker, from this folder's `Dockerfile` |
| Database | Neon project `strata`; schema in [docs/schema.sql](docs/schema.sql) |

The API runs on Render's free plan, so the first analysis after a quiet period waits about a minute for the service to wake. Featured repositories load from bundled snapshots and don't wait.
