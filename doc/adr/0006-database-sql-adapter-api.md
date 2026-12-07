# ADR: API of the database/sql adapter

## Status

ACCEPTED (2026-12-04)

## RACI

| Who | Role | RACI |
| --- | --- | --- |
| Project owner | Author and sole engineer | R, A |

## Context

[ADR 0001](0001-database-reset-in-layers.md) accepts an optional adapter for `database/sql`. Go has no global database handle, so the law must give the handle to the application. A trial on 2026-12-04 used SQLite and PostgreSQL. In PostgreSQL, one failed statement stopped every later statement in the transaction, until a savepoint around each statement fixed it. MySQL was not tried.

## Decision

The adapter is package `sqlreset`. It imports no driver and does not import the core.

```go
func Begin(ctx context.Context, driverName, dsn string) (*Tx, error)
func (t *Tx) DB() *sql.DB
func (t *Tx) Rollback() error // safe on a nil *Tx and safe to call twice
```

```go
func (l *StockLaw) BeforeRun() (err error) {
	l.tx, err = sqlreset.Begin(context.Background(), "pgx", testDSN)
	return err
}

func (l *StockLaw) AfterRun() error { return l.tx.Rollback() }

func (l *StockLaw) Given() error {
	l.shop = shop.New(l.tx.DB())
	return nil
}
```

- `Begin` opens one physical connection and starts a transaction on it. `DB` returns a `*sql.DB` that always uses that connection and allows at most one open connection.
- A transaction of the application becomes a savepoint. Commit releases it, and rollback returns to it.
- A statement outside an application transaction runs inside its own savepoint, also a query and a prepared statement. A query releases it when its rows close. `Prepare` is guarded too. Savepoint statements do not use the context of the application statement, so a canceled statement is not seen as an escape.
- The adapter never opens a second physical connection. Closing a wrapper connection keeps the physical one. The wrapper implements `driver.SessionResetter` and `driver.Validator`.
- The adapter sets one savepoint after `Begin` and returns to it before the final rollback. If it cannot return to one of its savepoints, or the connection is lost, the run escaped. Each later call then fails and reaches no database, and `Rollback` returns an error.
- A request for another isolation level or a read-only transaction returns an error.
- `Rollback` rolls back the outer transaction and closes the connection. Its error is a hook failure.
- Tests that need drivers, database servers or assertion libraries live in a separate Go module in this repository, so the main module keeps no dependency.

## Implementation

Unit 0 of the [adapter PRD](../specs/spec-database-adapter.md#go-txdb) first trials `github.com/DATA-DOG/go-txdb`.

- If it meets every database requirement (DB-1 to DB-9) and every rule of this ADR, `sqlreset` wraps it behind the API above.
- If not, the project writes its own adapter.

A wrapper adds a dependency. A separate package in the main module is not enough, because the requirement would be in the main `go.mod` and so in the module graph of every user. `sqlreset` then needs its own `go.mod`, as module `github.com/quodlex/lexlegis-go/sqlreset`. The import path and the API do not change. Users of the adapter add that module with its own `go get`. The project must give it its own version tags (`sqlreset/vX.Y.Z`). An own adapter needs none of this.

go-txdb was not run. A read of the source of v0.2.1 on 2026-12-04 suggests that it does not meet the rules. The PRD lists the points.

## Consequences

- A statement on `DB` while the application holds a transaction, or a second query while rows are open, waits for the connection. Without a context deadline it hangs.
- Nothing is committed. Faults that depend on isolation or after-commit work stay hidden.
- Each run opens a new connection. The cost is not measured.
- Native `pgx` is not covered.

## Amendment 2026-12-05

The [trial of unit 07.0](../trials/trial-sqlreset.md) decides the implementation and adds these rules. The three signatures do not change.

- The project writes its own adapter. It does not wrap go-txdb. `sqlreset` stays in the main module and needs no `go.mod` and no version tags of its own. This replaces the choice in "Implementation".
- The outer transaction starts with a context of the adapter. The context of `Begin` cancels it only while the transaction starts. `pgx` keeps that context for the final rollback.
- A query releases its guard when its rows close, or at the last row of the last result set. `database/sql` drops the error of the close at the last row, so only the second way lets `Rows.Err` report an escape.
- Each call into the driver connection, its statements and its rows holds one lock. `Rollback` does not wait for open rows, but it waits for a running call. The check for a second wrapper connection does not use this lock.
- A second statement or a new transaction on a `sql.Conn` with open rows returns an error. It is not an escape.
- If the release of an application savepoint fails, the adapter returns to it. The run escaped only if that fails too.
- `pgx` and `go-sql-driver/mysql` close the connection when a statement is canceled, so the run escapes. A canceled write on SQLite ends the whole transaction. This replaces "so a canceled statement is not seen as an escape" in "Decision".
