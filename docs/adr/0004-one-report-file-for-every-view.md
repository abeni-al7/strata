# 4. Precompute every view into one report file

Status: accepted

## Context

The UI lets you switch between three time windows and toggle bot commits. These could be computed on request, or computed up front.

## Decision

The Go side computes all six combinations (3 windows × bots on/off) once and writes a single `report.json`. The frontend never computes analytics. It only filters and draws what the report contains.

The report holds no source code and no email addresses.

## Consequences

- The same file feeds three deployments: the local server, a static snapshot (`strata export`) and the hosted service, which stores it in Postgres. Only one data contract exists, mirrored in `web/src/types.ts`.
- Switching windows is instant, with no loading states.
- The report grows with repository size: about 200 KB for express, 3 MB for fastapi's 2,900 files. Gzip cuts that by roughly 8x, and the server gzips it once at startup.
