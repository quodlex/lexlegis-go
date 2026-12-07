# Plan 07: Database reset adapter

**Status: Proposed.** Sequences the [database adapter PRD](../specs/spec-database-adapter.md) (DB-1 to DB-9) with [ADR 0001](../adr/0001-database-reset-in-layers.md) and [ADR 0006](../adr/0006-database-sql-adapter-api.md).

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Build order: see [plan 01](plan-01-foundation.md#build-order-of-the-set). **Unit 07.0 can run early, at any time after 01.1. Units 07.1 to 07.3 need 02.3, 03.2 and 04.2. They need unit 06.1 (records), but not plan 05 or the rest of plan 06. Unit 07.4 needs units 06.2 and 04.6.**

## Scope

**In scope:** package `sqlreset`, tests on PostgreSQL, MySQL and SQLite, and `doc/guide/database.md`.

**Out of scope:** `pgx` native or GORM adapters, database creation or migration, copy or truncate isolation, several connections per `Tx`, other databases and any option for `sqlreset`.

**Cut order:** DB-6 first, then one database. Never cut DB-5.

## Assumptions this plan makes (flagged, not decided)

1. `dbtest/compose.yaml` runs the database servers and a Go container on one network. No published port is needed.
2. Test targets of DB-8: PostgreSQL 18 with `pgx`, MySQL 8.4 with `go-sql-driver/mysql`, SQLite with `modernc.org/sqlite`. Pin exact versions in 07.1.
3. The test shim of the PRD is allowed. See open item 1.

## Unit 07.0: Trial (can change the design, can run early)

**Result (2026-12-05): done. Own adapter in the main module. See the [trial record](../trials/trial-sqlreset.md) and the [ADR 0006 amendment](../adr/0006-database-sql-adapter-api.md#amendment-2026-12-05). So `sqlreset` gets no `go.mod`, no tags and no `replace` of its own.**

**Why first:** it decides between a go-txdb wrapper and an own adapter. The module layout depends on it.

- First try `github.com/DATA-DOG/go-txdb` against DB-1 to DB-9 and ADR 0006. Confirm or reject each point of the PRD table.
- Then a throwaway trial of the chosen way on the three databases: guards for `Query` and prepared statements, interface forwarding, escape detection, real triggers and the shim, the `go1.27` build constraint, rollback with unread rows, whole transaction errors, and tool setup of the nested module.
- Record the time of 500 runs on each database.

**Tests:** throwaway code, run in Docker.

**Observability and rollback:** record result and choice in [`../trials/trial-sqlreset.md`](../trials/trial-sqlreset.md) and index it. If a database cannot meet DB-5, remove it from the list or ask for a specification change. If ADR 0006 cannot hold, stop and change the ADR first.

**Acceptance:** each point is shown or recorded as missing, and the choice is recorded.

## Unit 07.1: Connection and rollback

**Why first:** all later behavior sits on one connection.

- `Begin`, `DB`, `Rollback`, safe on nil and on a second call. One physical connection. Wrapper close keeps it. `SessionResetter`, `Validator`, `Pinger`, context interfaces.
- Create `dbtest/` with drivers, containers and its CI step. Plan 04 unit 5 uses it.

**Tests:** `rollback`, `lifecycle`, `context` and `install` integration tests. A server that cannot be reached fails the test. No skip.

**Observability and rollback:** errors start with `sqlreset:` and name the operation. The adapter is opt in by import. A user removes it by writing the two hooks.

**Acceptance:** DB-1, DB-2, DB-9 and the `go.mod`, import and unreachable server parts of DB-8 pass, except exit codes and assertions that need transactions or guards (listed below).

## Unit 07.2: Transactions and guards (high risk)

**Why second:** savepoints need the connection wrapper.

- Savepoint per application transaction with a new name. Error for isolation level and read only.
- Guard around `Exec`, `Query`, `QueryRow`, `Prepare` and prepared statements. Savepoint statements use `context.WithoutCancel` with 10 seconds.

**Tests:** `transaction_integration_test.go`, `guard_integration_test.go` on three databases, and the assertions that 07.1 sent here.

**Observability and rollback:** driver errors stay in the chain.

**Acceptance:** DB-3 and DB-4 pass on the three databases, and the assertions that 07.1 sent here pass.

## Unit 07.3: Escape and driver features (high risk)

**Why third:** detection uses the savepoints of 07.2.

- First savepoint after `Begin`. After an escape every call fails and reaches no database.
- DB-6 forwarding, with the `go1.27` file for the column scanner.

**Tests:** `escape_integration_test.go`, `driver_integration_test.go`.

**Observability and rollback:** the escape error says that rows can remain.

**Acceptance:** DB-5 and DB-6 pass, except exit codes.

### Result of units 07.1 to 07.3 (2026-12-05)

Built: package `sqlreset` in the main module and the nested module `dbtest/`. The tests pass on PostgreSQL 18.7, MySQL 8.4.13 and SQLite (`modernc.org/sqlite` v1.64.0) with `pgx` v5.13.0 and `go-sql-driver/mysql` v1.11.0, on Go 1.26 and 1.27, also with `-race`. `dbtest/compose.yaml` runs them. The CI step is written and has not run on a host. The exit code assertions and the DB-8 wallet law wait for 07.4. The DB-1 repeat, shrink and replay assertion was added after unit 05.3. A test on SQLite shows that a failed transaction start and a late `Open` leave no file open. No test shows these points:

- A failed `Begin` on PostgreSQL or MySQL, after the connection is ready, leaves no connection open.
- A driver with `ColumnConverter`.

Savepoint names are checked by a unit test in `sqlreset/`, because the databases cannot show them. The public API is the one of ADR 0006.

## Unit 07.4: Command, guide and full CI

**Why last:** needs the command of 06.2.

- `tool` line and `replace` in `dbtest/go.mod`. Exit code tests with `dbtest/testdata/<case>/` as working directory. Each code 2 test also checks the `sqlreset:` text or law name.
- `doc/guide/database.md` with every item of DB-7 and the tested versions. If DB-6 was cut, list the lost features. Index it.
- CI runs `dbtest/` on Go 1.26 and 1.27.

**Tests:** `limits_integration_test.go`, the exit code cases, the DB-8 wallet law on a table on all three databases (`install_integration_test.go`).

**Observability and rollback:** the guide.

**Acceptance:** all stories in scope pass on the three databases, with the wallet assertion above. The guide link to `reset.md` resolves, so 04.6 is done.

### Result of unit 07.4 (2026-12-05)

Built: the `tool` line, the exit code cases `exit_begin`, `exit_rollback` and `exit_escape`, the wallet law on a table, `doc/guide/database.md` and `dbtest/limits_integration_test.go`. They pass on the three databases on Go 1.26 and 1.27, also with `-race`. The CI step has not run on a host.

## Deferred assertions

| Assertion | Added in | Test file |
| --- | --- | --- |
| DB-1: repeat, shrink and replay runs see no earlier row | Added after 05.3 | `dbtest/rollback_integration_test.go` |
| DB-9: guard of a skipped direct call | 07.2 | `dbtest/context_integration_test.go` |
| DB-2: an application transaction is open at `Rollback` | 07.2 | `dbtest/lifecycle_integration_test.go` |
| DB-1, DB-2 and DB-9: any other assertion that needs a transaction or guard, such as the DB-9 isolation level error | 07.2 | The file of the story |
| DB-2 and DB-5: exit code 2 | 07.4 | `dbtest/lifecycle_integration_test.go`, `dbtest/escape_integration_test.go` |
| DB-8: full CI criterion | 07.4 | `dbtest/install_integration_test.go` and CI |

## Story and test file table

| Story | Integration test file | Built in | Complete after |
| --- | --- | --- | --- |
| DB-1 | `dbtest/rollback_integration_test.go` | 07.1, 07.4 | 07.4 |
| DB-2 | `dbtest/lifecycle_integration_test.go` | 07.1 | 07.4 |
| DB-3 | `dbtest/transaction_integration_test.go` | 07.2 | 07.2 |
| DB-4 | `dbtest/guard_integration_test.go` | 07.2 | 07.2 |
| DB-5 | `dbtest/escape_integration_test.go` | 07.3 | 07.4 |
| DB-6 | `dbtest/driver_integration_test.go` | 07.3 | 07.3 |
| DB-7 | `dbtest/limits_integration_test.go` | 07.4 | 07.4 |
| DB-8 | `dbtest/install_integration_test.go` | 07.1, 07.4 | 07.4 |
| DB-9 | `dbtest/context_integration_test.go` | 07.1, 07.2 | 07.2 |

## Conformance cases owned

None. DB-8 runs a wallet law on a table. It does not replace the Wallet case of plan 09.

## Security review

The adapter takes a driver name and a data source name from developer code. It adds no data source name to errors, and driver messages pass unchanged, so they can hold data. It does not check which database it connects to. The guide requires a disposable database, never production. A detected escape blocks later writes. Rows that an escape committed stay. Savepoint names come from a counter and never from input. CI database passwords are throwaway values on a private compose network. New dependencies live only in `dbtest/`.

## Compatibility and rollout

New and opt in. A change to the three signatures needs an ADR. Nested drivers never enter the main `go.mod`. Without a context deadline, a second use of the one connection hangs, and the guide says so.

## Open items for the owner

1. Confirm that the test shim over real drivers meets the testing rule ("not a fake driver"). If not, an ADR must come first. The shim tests of units 07.1 to 07.3 are built on the assumption that it does, because every statement reaches a real database. The owner has not confirmed this.
2. Isolation for applications with after commit work, other connections or native `pgx` stays open. Unit 07.0 gives evidence.
