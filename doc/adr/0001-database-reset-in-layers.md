# ADR: Database reset in layers

## Status

ACCEPTED (2026-12-04)

## RACI

| Who | Role | RACI |
| --- | --- | --- |
| Project owner | Author and sole engineer | R, A |

## Context

lexlegis-go must support databases in general, and its first user is a service with a real database. The [specification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#reset) requires two reset hooks and a core that works without a framework. Go has no global default database connection.

## Decision

Build the reset in this order, with the first two layers before the first release.

1. The core has the `beforeRun` and `afterRun` hooks only, and imports no database code.
2. An optional adapter for `database/sql` gives the application a connection inside a transaction, and rolls it back after each run. A commit by the application becomes a savepoint (a marker inside a transaction). Tests cover PostgreSQL, MySQL and SQLite against real database servers or engines.
3. Add another adapter, for example for native `pgx` or GORM, only when a real user needs it.

## Consequences

- The hooks work with every database, but the developer writes the reset.
- The application must accept the database handle that the law gives it.
- The adapter supports only the databases that its tests cover.
- A savepoint is not a real commit. Faults that depend on isolation or on after-commit work can stay hidden. A schema change can end the transaction. The adapter must document these limits.
- Native `pgx` does not use `database/sql`, so the adapter does not cover it.
