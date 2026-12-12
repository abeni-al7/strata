# 9. The service connects with a role that can only read and write rows

Status: accepted

## Context

If the API process were compromised, its database credentials shouldn't be able to drop tables or read other databases.

## Decision

The `reports` table is created once by the Neon project owner (see `docs/schema.sql`). The service connects as `strata_app`, a role with SELECT, INSERT, UPDATE and DELETE on that schema and nothing else. At startup the service checks whether the table exists, and only tries to create it when it's missing, which only works against a fresh local database where the role owns the schema.

## Consequences

- A schema change is a manual, reviewed step run as the owner. For one table that is the right amount of process.
- The connection string lives only in Render's environment and in a gitignored local `.env`.
