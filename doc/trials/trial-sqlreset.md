# Trial: sqlreset (unit 07.0)

Date: 2026-12-05. Plan: [plan 07](../plans/plan-07-database-adapter.md#unit-070-trial-can-change-the-design-can-run-early). PRD: [database adapter](../specs/spec-database-adapter.md).

## Choice

**The project writes its own adapter. It does not wrap go-txdb.** The adapter stays in the main module with no dependency. `sqlreset` needs no `go.mod` of its own. [ADR 0006](../adr/0006-database-sql-adapter-api.md) holds, with the amendment of 2026-12-05. All three databases can meet DB-5 for the cases below, so no database leaves the list.

## Setup

- Go 1.26 and 1.27 in Docker.
- PostgreSQL 18.7 (`postgres:18`) with `github.com/jackc/pgx/v5` v5.13.0.
- MySQL 8.4.13 (`mysql:8.4`) with `github.com/go-sql-driver/mysql` v1.11.0.
- SQLite with `modernc.org/sqlite` v1.64.0.
- `github.com/DATA-DOG/go-txdb` v0.2.1, the newest version.

The code was a throwaway prototype outside the repository, about 660 lines. Its tests passed with `go test` on both versions, and three times in a row with `-race` on both versions. One test of the prototype skips SQLite, because it kills a server connection. These tests are not part of this repository, and CI does not run them.

## go-txdb

| Point of the PRD table | Result | How |
| --- | --- | --- |
| No savepoint around a direct statement | Confirmed. On PostgreSQL, the statement after a duplicate key failed with "current transaction is aborted" | Run |
| No check that the outer transaction exists | Confirmed. After a raw `COMMIT`, a later write gave no error and two rows stayed. `Close` gave no error on PostgreSQL and MySQL | Run |
| `BeginTx` ignores the options | Confirmed. A read-only serializable request gave no error on MySQL and SQLite | Run |
| A second real connection checks argument types | Confirmed. PostgreSQL showed two server connections for one handle | Run and source |
| Closing the last wrapper rolls back | Confirmed. With an idle limit of zero, the rows of the run were gone at the next statement | Run |
| The outer transaction starts at the first statement | Confirmed | Source only (`beginOnce`) |
| A query reads all rows into memory | Confirmed | Source only (`buildRows`) |

A wrapper cannot repair the second connection or the buffered rows. go-txdb owns its connection, so a wrapper also cannot control the close of open rows.

## Own adapter

| Point | Result |
| --- | --- |
| One physical connection, wrapper close keeps it, idle limit zero, passed lifetime | Shown on three databases |
| Raised open limit | The second use fails and does not wait. The check must not use the lock that a running statement holds |
| `Close` of the handle, then `Rollback` | Later statements fail. `Rollback` returns nil and the rows are restored |
| Application transactions as savepoints, canceled transaction context | Shown on three databases |
| PostgreSQL commit after a failed statement | Commit returns an error. The adapter then returns to the savepoint, and later statements work |
| Guard for `Exec`, `Query`, `QueryRow`, `Prepare` and a prepared statement | A duplicate key or a bad column, then continue: shown on three databases |
| A writing query with rows (`RETURNING`) | The write stays for the run (PostgreSQL, SQLite) |
| Error while rows are read | The next statement works on three databases |
| Raw `COMMIT` and `ROLLBACK` by `Exec`, `Query`, prepared statement and inside an application transaction | `Rollback` returns an error on three databases |
| Raw `COMMIT` then `BEGIN` | Detected on three databases |
| MySQL table change | Detected |
| SQLite `RAISE(ROLLBACK)` and `INSERT OR ROLLBACK` | Detected |
| MySQL deadlock, guarded and inside an application transaction | Detected |
| Killed server connection (PostgreSQL, MySQL) | Later statements fail and `Rollback` returns an error |
| Interface forwarding: column types, named argument, ping | Same result as without the adapter |
| `go1.27` build constraint and column scanner | The shim saw `NextRow` and `ScanColumn`. The build passes on 1.26 and 1.27 |
| `Rollback` with unread rows, direct and prepared | Returns nil and no row stays on three databases |
| `sql.Conn` with open rows, then a second statement | The prototype returns a `sqlreset:` error and no escape |

### Triggers of the testing table

| Trigger | Result |
| --- | --- |
| Shim on PostgreSQL, `Close` of rows fails and leaves them open | Works. The rollback fails because the connection is busy |
| Shim on SQLite with only the base interfaces, also no `Pinger` | Works |
| Shim on SQLite with a column scanner | Works on Go 1.27 |
| `pgx`, slice argument to a prepared statement | Works. The `pgx` statement has no `NamedValueChecker` and its connection has one |
| `go-sql-driver/mysql`, `multiStatements=true`, next result set | Works |
| `go-sql-driver/mysql`, `interpolateParams=false`, skipped direct call | Works. The statement ran once |

## Findings that change the design

1. **`pgx` keeps the context of `BeginTx` for the final rollback.** With the context of `Begin`, a later cancel made `Rollback` fail. The adapter passes a context of its own, and cancels it only if the context of `Begin` ends while the transaction starts.
2. **`modernc.org/sqlite` returns a typed nil statement with a `Prepare` error.** The adapter must test the error, not the statement.
3. **`database/sql` drops the error of `Close` when `Next` reaches the end.** A raw `COMMIT` through `Query` then gave no error to the application. The adapter ends the guard at the last row, and `Rows.Err` reports the escape.
4. **Driver rows need the lock in every method, also `Columns`.** Without it, the race detector reported a race between a reader and `Rollback`.
5. **A canceled statement is an escape on PostgreSQL and MySQL.** Both drivers close the connection, for a read and for a write. On SQLite a canceled read keeps the transaction. A canceled write ends the whole transaction.
6. **Inside an application transaction, detection is late.** On SQLite, after `INSERT OR ROLLBACK` failed, the next statement of the same application transaction committed one row. `Commit` and `Rollback` returned errors.
7. `Rollback` does not wait for open rows. It does wait for a driver call that is running.

## Not shown

- A failed release of a guard that is not caused by an escape.
- A driver without `driver.DriverContext` whose `Open` returns after the context ended.
- A driver with `ColumnConverter`.
- A lost connection at the moment of `Begin`.
- The test of the data source name covered only the failed `Begin` cases of an unknown host, a bad path and an unknown driver.

## Tool setup of the nested module

With a stand-in main module and a nested `dbtest/` module, offline, on both versions:

- `replace` to `../` and `go get -tool` add the `tool` line.
- `go tool lexlegis` runs from `dbtest/testdata/<case>/`, runs the tests under `./laws/` there and keeps exit code 2.
- `go test ./...` in `dbtest/` skips `testdata`. The main module does not list `dbtest/`.

## Time of 500 runs

One run is `Begin`, one insert, one count and `Rollback`. The baseline is a plain transaction on a new connection. One measurement on one machine, with the servers in containers on one network, capped at 2 CPUs (PostgreSQL) and 3 CPUs (MySQL). It is not a target.

| Database | Adapter | Baseline |
| --- | --- | --- |
| PostgreSQL | 2.3 s | 1.6 s |
| MySQL | 0.51 s | 0.41 s |
| SQLite (file) | 0.06 s | 0.05 s |
