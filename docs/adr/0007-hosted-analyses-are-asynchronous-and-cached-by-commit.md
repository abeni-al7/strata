# 7. Hosted analyses run as queued jobs, cached by commit

Status: accepted

## Context

The hosted version clones a repository on demand. A clone plus analysis takes from 3 seconds (gin) to over a minute (large repositories). That's too long for one HTTP request on a free Render instance, which also has little memory and disk.

## Decision

- `POST /api/analyses` resolves the repository's HEAD with `git ls-remote` and checks Postgres for a report at that commit. If one exists it answers `done` at once. Otherwise it queues a job and answers `202` with the queue position.
- One worker runs one clone at a time. The queue holds 10 jobs; beyond that the API answers 503 rather than piling up work.
- The browser polls `GET /api/analyses/{owner}/{name}` and then fetches `GET /api/reports/{owner}/{name}/{sha}`. That URL is content-addressed: a report for a commit never changes, so it is served with `Cache-Control: immutable`.
- Postgres stores gzipped report bytes, keyed by `(repo, head)`, and keeps the three newest commits per repository. Job status lives in memory, since a lost status after a restart only means the client asks again.

## Consequences

- A repeat visit to a popular repository is instant, and the cache survives Render's free-tier restarts.
- One instance only. The in-memory queue would need to move to Postgres (`SELECT ... FOR UPDATE SKIP LOCKED`) before running two instances.
