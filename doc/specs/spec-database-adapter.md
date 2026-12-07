# Database adapter PRD

Status: Draft · Owner: project owner · Last updated: 2026-12-05

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

All units of the phase table are built ([plan 07](../plans/plan-07-database-adapter.md#result-of-unit-074-2026-12-05)). The CI step has not run on a host. "APV" means "assumption pending validation". Behavior of Go drivers and database servers is APV unless this document says that a trial showed it. The [trial of unit 0](../trials/trial-sqlreset.md) of 2026-12-05 showed many items that still carry the mark APV. Its record says which. A trial is not a test of this document.

## Problem and goal

A Go developer writes a law for an application that stores rows in a SQL database. Each run must start from the same rows. Otherwise a law can pass or fail for the wrong reason, and a seed stops repeating a failure. The reset hooks of `spec-reset.md` allow this, but the developer must write the reset. Go has no global database handle, an application can commit its own transactions, and on PostgreSQL one failed statement stops a whole transaction.

Goal: the developer calls `sqlreset.Begin` and `Rollback` in the two hooks, gives the `*sql.DB` to the application, and every run leaves the rows of transactional tables as they were. If the adapter detects that it cannot undo a run, the developer is told and no pass is reported. Automated coding agents are secondary users. They need errors that say what to fix.

Success criteria:

- A law whose application writes and commits through the given handle leaves no changed row in a transactional table, on PostgreSQL, MySQL and SQLite. MySQL tables without transactions, such as MyISAM or MEMORY, are not covered (DB-7).
- A run that ends the outer transaction never gives a passed law.
- One documentation page tells the developer what the adapter does not undo.

## Scope

### In scope

| Topic | Priority |
|---|---|
| Package `sqlreset`: begin, handle, rollback (DB-1, DB-2) | Must |
| Application transactions as savepoints (DB-3) | Must |
| Guarded statements outside application transactions (DB-4) | Must |
| Detection of a lost or ended outer transaction (DB-5) | Must |
| Context, transaction option, connection reuse and ping interfaces (DB-9) | Must |
| Forwarding of the other optional driver features: argument checks, column types, next result set, the Go 1.27 column scanner (DB-6) | Next. First to cut. If cut, the guide lists the features that are lost |
| The limits page and the tested databases (DB-7, DB-8) | Must |

If time is short, cut DB-6 first. No other story depends on DB-6. Then cut one database from the supported list and say so in the guide. Do not cut DB-5.

### Out of scope

| Topic | Document or reason |
|---|---|
| `Law`, actions, checks, rejections, discovery | `spec-law-authoring.md` |
| Run loop and limits | `spec-execution.md` |
| `BeforeRun`, `AfterRun`, hook failures, reset limits of the core | `spec-reset.md` |
| Seeds, repeat, shrinking, replay | `spec-replay-shrinking.md` |
| Report, command, JSON, exit codes | `spec-reporting.md` |
| Approval of changes to `laws/` | `spec-law-protection.md` |
| Native `pgx`, GORM-specific or other adapters | [ADR 0001](../adr/0001-database-reset-in-layers.md): only when a real user needs one. A tool that accepts a `*sql.DB` is not tested |
| Creating, migrating, seeding or wiping a database | The developer prepares a disposable database |
| Isolation by database copy or truncation, real commits | Not in 0.1. See the open questions |
| More than one connection for one `Tx`, concurrent statements | The specification leaves concurrent actions out of 0.1 |
| Other databases, such as MariaDB or SQL Server | Not tested, so not supported |
| Settings or options for `sqlreset` | No real need yet |
| Rollback of MySQL tables without transactions, such as MyISAM or MEMORY | The database cannot do it. DB-7 lists it |

## Terms and public API

The [specification terms](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#terms) apply. This document adds:

| Term | Meaning |
|---|---|
| Outer transaction | The transaction that `Begin` starts and `Rollback` ends |
| Application transaction | A transaction that the application starts on the handle |
| Savepoint | A marker inside a transaction. The database can return to it |
| Guard | A savepoint that the adapter puts around one statement |
| Escape | The outer transaction ended, or its connection was lost, before `Rollback` |

[ADR 0006](../adr/0006-database-sql-adapter-api.md) holds the signatures. It is accepted.

```go
func Begin(ctx context.Context, driverName, dsn string) (*Tx, error)
func (t *Tx) DB() *sql.DB
func (t *Tx) Rollback() error // safe on a nil *Tx and safe to call twice
```

The developer registers the driver with an import, as for `sql.Open`. `shop` and `testDSN` belong to the application.

```go
type StockLaw struct {
	tx   *sqlreset.Tx
	shop *shop.Shop
}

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

## Requirements

The specification section on [reset](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#reset) defines the rules. `spec-reset.md` defines when the hooks run and what a hook failure does. The adapter reports a problem only through the errors of `Begin`, `Rollback` and the statements. It does not import the core.

### DB-1 Roll back the rows of each run

As a developer, I want the rows restored after each run, so that all runs start from the same data.

- Given a law that uses the adapter, when `Given` or an action inserts, updates or deletes rows through `DB`, then later steps see the change.
- Given that run ends, when another handle reads the database, then the rows of transactional tables are as before the run.
- Given a run ends with a failed check, an error, a rejection or a panic that the library recovers, when `AfterRun` calls `Rollback`, then the rows are restored.
- Given several search, repeat, shrink or replay runs, when each run starts, then it sees no row from an earlier run.
- Given any run, when the application calls `DB` several times, then it gets the same handle, and all statements use one physical connection.
- Given the application changes the pool settings of the handle, such as the open or idle limits, when it runs a statement, then it never runs on a second physical connection. The next three criteria give the result for each setting.
- Given the idle limit is zero, or a connection lifetime or idle time has passed, when the pool closes the driver connection of the adapter and the application runs the next statement, then the statement works in the same outer transaction. Earlier writes of the run are visible. Closing that driver connection does not close the physical connection. The pool then gets a new wrapper around the same physical connection.
- Given the application raised the open limit and one wrapper is in use, when the pool asks for another one, then that statement fails with an error that starts with `sqlreset:`. It does not wait. After the first use ends, statements work again.
- Given the physical connection is lost, when the pool asks for a new wrapper, then it gets an error.
- Given the application calls `Close` on the handle from `DB`, such as in the `Close` method of a repository, when it runs a later statement, then the statement fails with the `database/sql` closed error. `DB` still returns that closed handle. `Rollback` still restores the rows and returns nil. This is not an escape.
- Given a law uses two `Tx` values for two databases and calls `Rollback` on both, when one rollback fails, then the other still happens. The guide shows `errors.Join` for this.

### DB-2 Begin and end safely

As a developer, I want setup and cleanup that are safe in hooks, so that a broken database gives one clear error.

- Given an unknown driver name, a server that cannot be reached, or a transaction that cannot start, when `Begin` is called, then it returns a nil `*Tx` and an error. The error starts with `sqlreset:`. No connection stays open.
- Given a context that ends before the connection is ready, when `Begin` is called, then it returns an error that matches the context error with `errors.Is`. `Begin` uses `driver.DriverContext` when the driver has it. Else it calls `driver.Open`, which takes no context. It then checks the context before and after that call and closes a late connection, so the error comes only when `Open` returns (APV).
- Given `Begin` succeeded, when its context is canceled later, then the outer transaction stays open until `Rollback`.
- Given a nil `*Tx`, when `Rollback` is called, then it returns nil. This covers `AfterRun` after a failed `BeforeRun`.
- Given `Rollback` was called, when it is called again, then it returns nil.
- Given `Rollback` was called, when the application uses the handle again, then the statement returns an error.
- Given the application left rows or an application transaction open, when `Rollback` is called, then it does not wait for them. It first closes the open driver rows, then rolls back, and returns nil. The rows of the run do not remain. A later use of those rows or of that transaction returns an error or does nothing, and never reaches the database (APV, Unit 0).
- Given the driver returns an error when the adapter closes open rows, and the rollback then fails on the same connection, when `Rollback` returns, then it has closed the connection and returns an error. The error says `sqlreset: rollback: connection still busy`. It is not the message of DB-5, because no escape is known.
- Given the rollback fails, when `Rollback` returns, then it returns an error and closes the connection.
- Given a law whose `Begin` or `Rollback` returns an error, when the developer runs `go tool lexlegis`, then the exit code is 2.
- Given any error that the adapter writes, when it is shown, then the adapter has not added the data source name to it. A driver message is passed on unchanged.

### DB-3 Run application transactions

As a developer, I want my application to begin, commit and roll back as usual, so that I do not change its code for a law.

- Given the application begins a transaction and commits it, when the next step reads, then it sees the writes.
- Given that commit, when the run ends, then the writes are gone. The commit released a savepoint and committed nothing.
- Given the application begins a transaction and rolls it back, when the next step reads, then its writes are gone and earlier writes of the run remain.
- Given the application context of a transaction is canceled, when `database/sql` rolls it back on a live connection, then only the writes of that transaction are gone. The connection stays in use and later statements work.
- Given that cancel, when `database/sql` decides whether to keep the driver connection, then it keeps it. For this the wrapper connection must implement `driver.SessionResetter` and `driver.Validator`, also if the driver does not. `ResetSession` must not end or change the outer transaction. `IsValid` returns false only for a lost connection. Without both interfaces `database/sql` closes the connection after the cancel (shown with a fake driver in `golang:1.26` on 2026-12-04).
- Given a statement fails inside an application transaction, when the application rolls back, then later statements work. The adapter does not guard statements inside an application transaction, so the database behaves as it does without the adapter.
- Given a PostgreSQL application transaction with a failed statement, when the application calls commit, then commit returns an error. The writes of that transaction are gone. Later statements work.
- Given the application asks for a non-default isolation level or a read-only transaction, when it begins, then it gets an error. The error starts with `sqlreset:` and says that this is not supported.
- Given several transactions in sequence, when each begins, then each uses a new savepoint name.

### DB-4 Keep working after a failed statement

As a developer, I want a failed statement to behave as it does outside a transaction, so that a law can test a rejected write and then continue.

A trial on 2026-12-04 showed this with SQLite and PostgreSQL for `Exec` only. The [trial of unit 0](../trials/trial-sqlreset.md#own-adapter) showed more. What neither shows is APV.

- Given a statement outside an application transaction fails, such as a duplicate key, and the database undoes only that statement or marks the transaction as failed until a return to a savepoint, when the next statement runs, then it works. Earlier writes of the run remain. An error that ends the whole transaction is an escape (DB-5).
- Given the failed statement used `Exec`, `Query`, `QueryRow`, `Prepare` or a prepared statement, when the next statement runs, then the same result holds for each form.
- Given a statement fails with a driver error, when the application returns it from an action, then `errors.Is` and `errors.As` match it as they do without the adapter. A rejection entry works unchanged.
- Given a query that writes and returns rows, when the rows are closed without error, then the write remains for the run.
- Given reading the rows returns an error, when the rows are closed, then the adapter returns to the guard and later statements work.
- Given a query is open, when the application finishes it with `Rows.Close`, then the next statement runs.
- Given an `Exec` or a `Query` is canceled or times out and the connection stays usable, when the next statement runs, then it works, and `Rollback` returns nil. The adapter does not run its savepoint statements with the context of the application statement. It uses `context.WithoutCancel` with a fixed limit of 10 seconds (APV, a design choice that no measurement supports).
- A canceled statement keeps the connection usable only on some drivers. In the [trial](../trials/trial-sqlreset.md), a canceled SQLite read did. A canceled statement with `pgx` or `go-sql-driver/mysql`, and a canceled SQLite write, were escapes (DB-5).
- Given rows or an application transaction are open, and the open limit is unchanged, when the application uses the handle for another statement with a context deadline, then that statement returns the context error. Without a deadline it waits, as the guide says.
- Given rows are open on a `sql.Conn`, when the application runs a second statement or begins a transaction on that `sql.Conn`, then it gets a `sqlreset:` error. This is not an escape, and `Rollback` returns nil.

### DB-5 Stop when the rollback cannot be trusted

As a developer, I want to know when a run escaped the transaction, so that I do not trust results from dirty data.

The adapter sets one savepoint just after `Begin` and returns to it before the final rollback. If that savepoint is gone, the outer transaction ended (APV on all three databases).

- Given the application runs a raw `COMMIT` or `ROLLBACK` statement, when `Rollback` is called, then it returns an error.
- Given the application runs a raw `COMMIT` and then a raw `BEGIN`, when `Rollback` is called, then it returns an error.
- Given a MySQL statement that commits implicitly, such as a table change, when `Rollback` is called, then it returns an error.
- Given the connection is lost during a run, when later statements run, then they fail and no new connection is opened. `Rollback` returns an error.
- Given a guard cannot be released or returned to, when the statement returns, then it returns an error, and `Rollback` returns an error later.
- Given a server error ends the whole transaction, such as `RAISE(ROLLBACK)` or `ON CONFLICT ROLLBACK` on SQLite or a deadlock on MySQL (APV), when `Rollback` is called, then it returns an error. This also holds when the statement ran inside an application transaction.
- Given any of these cases, when the error of `Rollback` is read, then it says that the outer transaction ended or was lost. It says that rows can remain.
- Given a law with one of these cases, when the developer runs `go tool lexlegis`, then the exit code is 2. That law is not shown as passed.

- Given the adapter saw an escape (a guard that it cannot release or return to, an application savepoint that is gone, or a lost connection), when the application then runs, prepares or begins anything on the handle, then the call fails with a `sqlreset:` error and nothing reaches the database. Without this rule, a database in autocommit mode would commit each later write.
- Given a statement fails and the return to its guard also fails, when the application reads the error, then `errors.Is` and `errors.As` still match the driver error. The adapter joins both errors with `errors.Join`. If a rejection entry matches it, the run continues, each later statement fails, and `Rollback` returns the escape error.

- Given a query whose escape shows only when its guard ends, when the application reads the rows to the end, then `Rows.Err` returns the `sqlreset:` error.

Detection can come as late as the end of the run. Rows that an escape committed stay in the database. So can writes that ran before the detection. In the trial, after SQLite ended the transaction inside an application transaction, the next statement of that application transaction committed its row. The adapter cannot undo them.

### DB-6 Keep driver features

As a developer, I want the handle to behave like my usual driver, so that a law does not fail where the application works.

- Given a driver with its own argument types, such as an array type, when the application passes one through `DB`, then it works as without the adapter.
- Given a query, when the application reads column types, then it gets the values that the driver gives without the adapter.
- Given a query with several result sets on a driver that supports them, when the application reads the next result set, then it gets it.
- Given a driver lacks one of these optional features, when the application runs statements, then they work through the plain driver interface.
- Given a driver that checks argument types on the connection only, when the application passes such an argument to a prepared statement, then it works as without the adapter.
- Given Go 1.27 or later and driver rows that implement `driver.RowsColumnScanner`, when the application reads and scans rows, then the adapter calls `NextRow` and `ScanColumn` of the driver and the values are the same as without the adapter.
- Given Go 1.27 or later and driver rows without that interface, when the application reads rows, then `database/sql` uses `Next` as before.

The interfaces of this story are `NamedValueChecker` on connections and statements, `ColumnConverter` on statements, and the column type and next result set interfaces of rows (see `database/sql/driver`). Go 1.27 adds `driver.RowsColumnScanner`, which `database/sql` then uses in place of `Next` (read in the source of `golang:1.27`, 2026-12-04). The adapter forwards it in a file with the build constraint `go1.27`. The wrapper rows implement it only when the driver rows do, because its presence changes how `database/sql` reads rows. It passes the `ScanContext` on unchanged. If DB-6 is cut, the guide lists this interface as lost, and a `Scan` on such a driver can differ from the same driver without the adapter.

`database/sql` asks the `NamedValueChecker` of a statement, and looks at the connection only when the statement has none (read in `convert.go`, `driverArgsConnLocked`). The wrapper statement always has one, so it must do this choice itself:

1. The wrapper statement calls the checker of the driver statement.
2. Else it calls the checker of the driver connection.
3. Else it returns `driver.ErrSkip`.

The wrapper connection calls the checker of the driver connection, else returns `driver.ErrSkip`. The `ColumnConverter` of a wrapper statement calls the converter of the driver statement, else returns `driver.DefaultParameterConverter`. The interfaces that other stories need are in DB-9 and are not cut.

### DB-7 Know what the adapter does not undo

As a developer or a coding agent, I want a list of the limits, so that I can handle them.

The page is `doc/guide/database.md`. It links to `doc/guide/reset.md` for effects outside the database. It must state at least:

- Nothing is committed. Faults of isolation, of deferred checks at commit and of after-commit work stay hidden.
- Application transactions are savepoints. Isolation levels and read-only transactions return an error.
- With the default open limit of one, a statement while an application transaction or rows are open waits for the connection. Without a context deadline it hangs.
- On MySQL, table changes and similar statements commit implicitly (APV). Keep them out of laws.
- PostgreSQL sequences and MySQL `AUTO_INCREMENT` values are not reset (APV for MySQL). Do not depend on ID values there. SQLite counters roll back, also with `AUTOINCREMENT` (trial on 2026-12-04).
- On PostgreSQL, `now()` and `CURRENT_TIMESTAMP` return the start time of the transaction. Each run is one outer transaction, so every step of a run sees the same time, also after an application commit. A law about expiry or about order by a column such as `created_at` can pass or fail only because of the adapter.
- On MySQL, tables without transactions, such as MyISAM or MEMORY, are not rolled back. The adapter does not detect this, so a run can leave rows and still pass. Use transactional tables only.
- Raw transaction and savepoint statements are not supported.
- Some server errors end the whole transaction, not only the statement, such as a MySQL deadlock (APV) or SQLite `ON CONFLICT ROLLBACK` and `RAISE(ROLLBACK)`. The law then stops as an escape. Inside an application transaction, later statements can commit before the adapter sees the escape.
- Code that reaches the native driver connection through `sql.Conn.Raw`, or that asserts the type of `DB.Driver()`, does not work. It gets the types of the adapter.
- With a raised open limit, a second use of the connection returns a `sqlreset:` error instead of waiting.
- Do not close the handle from `DB` before the run ends. Later statements of the run fail.
- Writes through any other handle or connection stay. Another connection can also block on locks of the outer transaction, which on SQLite can give a busy error.
- A canceled or timed out statement closes the connection with `pgx` and `go-sql-driver/mysql`. A canceled write on SQLite ends the whole transaction. The law then stops as an escape.
- Each run opens a new connection. The cost is not measured.
- A SQLite in-memory database is empty in each run, so `Given` must create its tables.
- Native `pgx` is not covered. Only the tested drivers and databases of DB-8 are supported.
- After a process crash, the adapter does not run `Rollback`. The server ends the transaction when the connection closes (APV).
- A statement that the database refuses inside a transaction fails, such as `CREATE INDEX CONCURRENTLY` and `VACUUM` on PostgreSQL, or `VACUUM` on SQLite (APV).
- Some SQLite pragmas, such as `PRAGMA foreign_keys`, do nothing inside a transaction and give no error (APV). A law can pass or fail only because of this. Set them in the data source name.
- Use a disposable database, never a production one.

Acceptance:

- Given the guide, when a test reads it, then each item above is present with the exact API names.
- Given a law that takes a sequence value and writes through a second handle, when the run ends, then both effects remain, as the page says (PostgreSQL).
- Given a law that reads `now()`, commits an application transaction and reads `now()` in a later step, when both values are compared, then they are equal (PostgreSQL).
- Given a law that writes to a MyISAM table, when the run ends, then the row remains and `Rollback` returns nil (MySQL).

### DB-8 Add only what I use

As a developer, I want the adapter to be optional and tested on named databases, so that I know it fits my project.

- Given the main module, when a test reads its `go.mod`, then it requires no module.
- Given the source of `sqlreset`, when a test reads its imports, then it imports only the standard library. It does not import the root package.
- Given the stories DB-1 to DB-6 and DB-9 that are in the final scope, when CI runs the `dbtest/` module, then they pass on PostgreSQL, MySQL and SQLite with real servers or engines, on Go 1.26 and on Go 1.27. A story that names one database runs on that database. A criterion that names Go 1.27 runs on Go 1.27.
- Given a database server that the tests cannot reach, when the tests run, then they fail. They do not skip.

Proposed test targets, all APV: PostgreSQL 18 with the `pgx` `database/sql` driver, MySQL 8.4 with `go-sql-driver/mysql`, and SQLite with `modernc.org/sqlite`. The plan pins exact versions, and the guide lists them.

### DB-9 Keep context, transaction options and prepared statements

As a developer, I want contexts, transaction options, prepared statements and pings to work through the handle, so that my application behaves as with its driver.

- Given a prepared statement and a canceled context, when the application runs `ExecContext` or `QueryContext` on it, then the driver receives that context and the result is the same as without the adapter.
- Given a SQLite prepared statement or direct statement with a `sql.Named` argument, when it runs, then it works as without the adapter.
- Given a non-default isolation level or a read-only request, when the application calls `BeginTx`, then the wrapper receives it and returns the `sqlreset:` error of DB-3, not the generic `database/sql` driver error.
- Given a lost connection, when the application calls `PingContext`, then it returns an error. Given a live connection and a driver without `Pinger`, then it returns nil.
- Given a driver answers that it skips a direct `Exec` or `Query`, when `database/sql` prepares the statement instead, then the statement runs once and is guarded.
- Given a driver lacks one of these optional interfaces, when the application runs statements, then they work through the plain driver interface.

The wrapper connection implements `ConnPrepareContext`, `ConnBeginTx`, `QueryerContext`, `ExecerContext`, `SessionResetter`, `Validator` and `Pinger`. The wrapper statement implements `StmtExecContext` and `StmtQueryContext`. The adapter makes application transactions with its own savepoints, so it does not call the `BeginTx` of the driver for them.

## go-txdb

**Unit 0 rejected `github.com/DATA-DOG/go-txdb` on 2026-12-05. The project writes its own adapter** ([trial record](../trials/trial-sqlreset.md), [ADR 0006 amendment](../adr/0006-database-sql-adapter-api.md#amendment-2026-12-05)). These points came from a read of the source of v0.2.1 on 2026-12-04. The trial confirmed each point. It confirmed five by running them and the last two by a read of the source.

| Point in the source | Rule at risk |
|---|---|
| A direct statement runs on the transaction with no savepoint around it | DB-4 |
| No first savepoint and no check that the outer transaction still exists | DB-5 |
| `BeginTx` ignores the transaction options | DB-3, DB-9 |
| It opens a second real connection to check argument types | ADR 0006, never a second physical connection |
| Closing the last wrapper connection rolls back the transaction | DB-1, idle limit zero and passed lifetime |
| The outer transaction starts at the first statement, not at open | DB-2 |
| A query reads all rows into memory | DB-4, open rows |

## Non-functional requirements

- Performance: no target, because nothing is measured. Each run opens a connection, and each guarded statement sends extra savepoint statements. Unit 0 records the time of 500 runs on each database. Whether this is fast enough stays an [open question](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#open-questions) that `spec-execution.md` owns.
- Security: the adapter adds no credential to a message (DB-2). It does not check which database it connects to. The guide requires a disposable database.
- Reliability: DB-5 prevents a pass after a detected escape.
- Scale: one connection for each `Tx`. Laws that run in parallel on one database are the risk of the developer.
- Privacy: the adapter stores and sends no data of its own.
- Observability: error texts that start with `sqlreset:` and name the failed operation. A development tool has no production telemetry.
- Rollout: new and opt-in by import. There is nothing to migrate. To stop using it, write the two hooks by hand.
- Compatibility: Go 1.26 or later ([ADR 0002](../adr/0002-public-api.md)). CI runs `dbtest/` on Go 1.26 and 1.27. The column scanner of DB-6 exists only from Go 1.27. A change to the three signatures needs an ADR.

## UX and design

The interface is three Go declarations, error texts and one guide page. There is no graphical interface and no design system, so responsive layout and visual accessibility do not apply. Messages are plain text and do not depend on color.

- First use: prepare a migrated test database, import the driver, add the two hooks, pass `DB` to the application.
- Empty state: a law without the adapter is unchanged.
- Errors: DB-2, DB-3 and DB-5. A missing table fails the law as any other error does.
- Slow or offline database: the context of `Begin` limits the wait to connect, for a driver with `driver.DriverContext` (DB-2).
- Loading and success states: not applicable. The test runner shows progress and results.
- Reuse: `database/sql`, `context`, the reset hooks and the report of the command.

## Stakeholders and acceptance

The project owner is author, engineer and the only sign-off. Acceptance: every story in the final scope has passing integration tests, and the guide page exists.

## Phases

| Unit | Stories | Depends on | Risk | Done when |
|---|---|---|---|---|
| 0. Trial | DB-3 to DB-6, DB-9 | none | High. Done on 2026-12-05 ([trial record](../trials/trial-sqlreset.md)). Before it, MySQL, guarded `Query` and prepared statements, interface forwarding and escape detection were untried | First it trials go-txdb against DB-1 to DB-9 and ADR 0006 ([go-txdb](#go-txdb)). Then a throwaway trial on the three databases, of go-txdb or else of an own adapter, shows each, or records what is missing. It also tries the real driver triggers and the test shim of the testing section, the `go1.27` build constraint, `Rollback` with unread rows on each driver, errors that end the whole transaction, and the tool setup of the nested module. It records run times. The result of the go-txdb trial and the choice are recorded |
| 1. Connection and rollback | DB-1, DB-2, DB-9, DB-8 (`go.mod`, imports and unreachable server) | Unit 0, `spec-law-authoring.md`, run loop of `spec-execution.md`, hooks of `spec-reset.md` | Medium. The pool must never get a second physical connection | Tests pass, except exit code assertions. Assertions that need application transactions or guards, such as the guard of a skipped direct call (DB-9), follow in Unit 2 |
| 2. Transactions and guards | DB-3, DB-4 | Unit 1 | High. Savepoint behavior differs by database | Tests pass on the three databases |
| 3. Escape and drivers | DB-5, DB-6 | Unit 2 | High. Detection and optional interfaces differ by driver | Tests pass, except exit code assertions |
| 4. Command, guide and full CI | DB-7, exit codes of DB-2 and DB-5, the full CI criterion of DB-8 | Units 1 to 3, command of `spec-reporting.md` | Medium. The command from the nested module was tried only with a stand-in | Exit code tests and guide tests pass. All stories in the final scope pass on the three databases. `dbtest/go.mod` has a `tool` directive for the command and a `replace` to the main module (APV) |

Runs of shrinking and replay (DB-1) also need `spec-replay-shrinking.md`. That assertion is added to the same test after that work.

## Testing and traceability

All stories are tested at the integration level with real laws through `go test` or the command, as the [testing rules](../rules/testing.md) require. No test uses a fake driver.

Some criteria need a driver behavior that the three real drivers may not have. For these, `dbtest/` has a small test shim: it wraps a real driver, and every statement still reaches a real database. It does only what the table names: it hides optional interfaces, adds the column scanner, makes the close of rows fail, or ends a context during `Open`. This holds the testing rule, because the shim is not a driver of its own and replaces no database (APV: the owner agrees. If not, an ADR must come first). The shim is not used where a real driver shows the behavior.

| Criterion | Trigger |
|---|---|
| DB-2, `Open` returns after the context ended | Shim on SQLite without `driver.DriverContext` that cancels the context in `Open` |
| DB-2, close of open rows fails | Shim on PostgreSQL: `Close` of the rows returns an error and leaves the real rows open (APV: the driver then rejects the rollback) |
| DB-6, no optional feature. DB-9, no optional interface | Shim on SQLite that exposes only `driver.Driver`, `driver.Conn`, `driver.Stmt`, `driver.Tx` and `driver.Rows` |
| DB-9, no `Pinger` | Shim on SQLite that hides `Pinger` |
| DB-6, column scanner | Shim on SQLite whose rows add `NextRow` and `ScanColumn` and count the calls (APV: no tested driver has them) |
| DB-6, argument type checked on the connection only | Real `pgx`, a slice argument to a prepared statement (APV) |
| DB-6, next result set | Real `go-sql-driver/mysql` with `multiStatements=true` (APV) |
| DB-9, skipped direct call | Real `go-sql-driver/mysql` with arguments and `interpolateParams=false` (APV) |

Unit 0 showed that each trigger of the table works, except the late `Open`, which a test of unit 1 shows ([trial record](../trials/trial-sqlreset.md#triggers-of-the-testing-table)). The end-to-end cases are the exit code cases, which run the command.

The tests live in the nested module `dbtest/`, so the main module keeps no dependency. A law that must fail or stop is a fixture under `dbtest/testdata/<case>/laws/` and runs in a child process (`go test` and the command worked from a path inside `testdata` with a stand-in module, [trial record](../trials/trial-sqlreset.md#tool-setup-of-the-nested-module)). The exit code assertions run `go tool lexlegis` with `dbtest/testdata/<case>/` as the working directory, because the command reads `./laws/...` from there. An assertion of exit code 2 also checks that standard error holds the `sqlreset:` message or the law name, so that a fixture that was not found cannot pass the test. For this `dbtest/go.mod` needs a `tool` directive for the command and a `replace` that points to the main module (tried with the stand-in). Go runs only in Docker. Database servers run in containers. Tests that depend on chance set `LEXLEGIS_SEED`, or the law has one possible choice.

| Story | Integration test file (proposed) | Key scenarios (details in the story) |
|---|---|---|
| DB-1 | `dbtest/rollback_integration_test.go` | Stock law leaves no row, after failure and panic, idle limit zero, lifetime passed, raised open limit, closed handle then rollback, two databases |
| DB-2 | `dbtest/lifecycle_integration_test.go` | Bad driver and server, nil and double rollback, unread rows give nil, failed close of open rows (shim), exit 2, no data source name |
| DB-3 | `dbtest/transaction_integration_test.go` | Commit then rollback of the run, application rollback, canceled transaction context then continue, aborted PostgreSQL commit, isolation error |
| DB-4 | `dbtest/guard_integration_test.go` | Duplicate key in each statement form then continue, rejection match, open rows with deadline, second statement on a `sql.Conn` with open rows, canceled statement then continue (SQLite read) |
| DB-5 | `dbtest/escape_integration_test.go` | Raw commit, commit and begin, no write after a detected escape, driver error kept in the chain, SQLite `RAISE(ROLLBACK)`, MySQL table change, killed connection, canceled statement on PostgreSQL and MySQL, canceled SQLite write, escape seen through `Rows.Err`, exit 2 |
| DB-6 | `dbtest/driver_integration_test.go` | Driver argument types, also on a prepared statement, column types, result sets, driver without optional features (shim), column scanner on Go 1.27 (shim) |
| DB-7 | `dbtest/limits_integration_test.go` | Guide holds each item, sequence and second handle remain, same `now()` after commit (PostgreSQL), MyISAM row remains (MySQL) |
| DB-8 | `dbtest/install_integration_test.go` | Empty requirements, imports, wallet on a table, unreachable server fails |
| DB-9 | `dbtest/context_integration_test.go` | Prepared statement with canceled context, named argument, isolation error source, ping, driver without `Pinger` (shim), driver without optional interfaces (shim), skipped direct call |

The `go.mod` and import checks of DB-8 read files and run no law. The same test file also runs the wallet law with its balance in a table on each database, with the seed set. With the bug it fails, without the bug it passes.

## Assumptions and open questions

Decided by existing documents:

- The adapter is optional, uses `database/sql`, and is tested on PostgreSQL, MySQL and SQLite ([ADR 0001](../adr/0001-database-reset-in-layers.md), accepted).

Settled here by good practice, in [ADR 0006](../adr/0006-database-sql-adapter-api.md), which is accepted. Behavior that no trial or test showed stays APV:

1. Signatures, savepoint mapping and guards as ADR 0006 states.
2. ADR 0006 also holds escape detection with a first savepoint and the stop after it (DB-5), a guard around `Prepare`, no second physical connection, a wrapper `Close` that keeps the physical connection (DB-1), `driver.SessionResetter` and `driver.Validator` (DB-3), and the context of savepoint statements (DB-4). DB-9 lists the other interfaces.
3. A lost connection counts as an escape, although the server rolls back, because the results of the run are not reliable.
4. A second call of `Rollback` returns nil, also if the first returned an error. A law must return the first error from `AfterRun`.
5. The test targets of DB-8.
6. Pool behavior was tried with a fake driver in `golang:1.26` on 2026-12-04: the pool closes and reconnects with an idle limit of zero or a passed lifetime, keeps the connection after a canceled transaction when both interfaces exist, passes on a connect error with a raised open limit, and refuses statements after `Close` of the handle. Real drivers are APV.

Open:

- The specification asks which isolation method works when the application commits its own transactions. Proposed answer: savepoints, for an application that uses the given `database/sql` handle, with the limits of DB-7. It stays open for after-commit work, other connections and native `pgx`. Unit 0 supplies the evidence.
- The connect cost was measured once in the [trial](../trials/trial-sqlreset.md#time-of-500-runs). Whether it is fast enough stays open.
- This document needs no change to the specification. If Unit 0 shows that a database cannot meet DB-5, remove that database from the supported list or record a required specification change.
