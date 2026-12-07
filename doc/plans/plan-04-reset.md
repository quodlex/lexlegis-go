# Plan 04: Reset state between runs

**Status: Proposed.** Sequences the [reset PRD](../specs/spec-reset.md) (HK-1 to HK-8) with [ADR 0001](../adr/0001-database-reset-in-layers.md), [ADR 0002](../adr/0002-public-api.md), [ADR 0004](../adr/0004-verification.md) and [ADR 0005](../adr/0005-command-and-discovery.md).

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Build order: see [plan 01](plan-01-foundation.md#build-order-of-the-set). **Needs 06.1 first. Finishes only after plans 05, 06 and 07 unit 1.**

## Scope

**In scope:** `BeforeRun` and `AfterRun`, hook failures, the stop after them, the core without database or framework, and `doc/guide/reset.md`.

**Out of scope:** the `sqlreset` adapter (plan 07). No hook registration, per action or per law hooks, `context.Context`, retry, time limit or concurrent reset.

## Assumptions this plan makes (flagged, not decided)

1. Root file `hooks.go`. Hooks are found with unexported interfaces and are called only by the one run function of plan 03.
2. Stop file code is in the root package. The check exists from 06.1.
3. If time is short, cut HK-4 first. Go embedding does the work.

## Unit 04.1: Hooks in the search (PRD unit 1)

**Why first:** every other unit builds on the call order.

- Order: factory, `BeforeRun`, `Given`, run body, `AfterRun`. `AfterRun` runs after any failed run, skip or failed `BeforeRun`. No hook for the extra factory call, a rejected factory value or an error before the first run.
- HK-1 (without `--law`, exit code and database criteria), HK-2, HK-4, HK-8.
- The deferred hook assertions of plans 02 and 03.

**Tests:** `reset_hooks`, `reset_cleanup`, `reset_shared` and `reset_core` integration tests. Fixtures keep state in files and hand written fakes.

**Observability and rollback:** a kept run failure when `AfterRun` succeeds. Revert.

**Acceptance:** those tests pass.

## Unit 04.2: Hook failures in the search (PRD unit 2)

**Why second:** needs the call sites of 04.1.

- Failure on error, panic, `Goexit`, or a new outer test mark around each hook. Rejection entries never accept a hook error.
- Stop the law, record "did not run", keep the run failure, print the hook failure first. Messages of HK-6, with recovery of a panicking `Error`.

**Tests:** HK-5 and HK-6 without the repeat, shrinking and command criteria. Unit tests for message building.

**Observability and rollback:** the HK-6 message names law, hook, run number and cause.

**Acceptance:** tests of status, record, `AfterRun`, kept failure and messages pass.

### Result of units 04.1 and 04.2 (2026-12-05)

Built. The tests of HK-1, HK-2, HK-4, HK-5, HK-6 and HK-8 pass on Go 1.26 and 1.27, also with `-race`, except for the criteria of units 04.3 to 04.5. The deferred hook assertions of plans 02 and 03 are added. The `t.Failed()` reads around hooks work, so open item 1 is answered for them. The stop file is not written yet (unit 04.4). The fixtures of the cleanup and hook order tests print or write their calls, and the outer test reads them. The public API did not change.

## Unit 04.3: Repeat, shrinking and replay (PRD unit 3)

**Why here:** needs 05.1 to 05.3. Plan 05 builds "no further candidate after a hook failure". This unit checks the hook side.

- HK-3. The best sequence so far survives a hook failure. A run with a hook failure is never accepted.
- The HK-6 run number counts repeat and shrinking runs. Assert it in `reset_message_integration_test.go`.

**Tests:** `reset_shrink_integration_test.go` and the added rows in `reset_failure_integration_test.go`.

**Observability and rollback:** the output shows the hook failure, then the best sequence.

**Acceptance:** tests pass.

### Result of unit 04.3 (2026-12-05)

Built. `reset_shrink_integration_test.go` and the added rows in `reset_failure_integration_test.go` and `reset_message_integration_test.go` pass on Go 1.26 and 1.27, also with `-race`. No code was needed beyond plan 05. The public API did not change.

## Unit 04.4: Command (PRD unit 4)

**Why here:** needs 06.2, 06.3 and 06.4.

- Write the stop file: temporary file then `os.Link`. `fs.ErrExist` means another law won. A write error is a record error.
- The `--law` and exit code criteria of HK-1. The stop file, exit code and JSON criteria of HK-5.

**Tests:** `reset_failure_integration_test.go`: the stop file cannot be written, and two parallel hook failures leave one complete name. `cmd/lexlegis/reset_test.go`: a later law in a second package, an earlier failed law, and an unselected law that stays `filtered`.

**Observability and rollback:** a stopped law names the first law with a hook failure.

**Acceptance:** the Hooks and Failed hook cases pass in full.

### Result of unit 04.4 (2026-12-05)

Built: `Run` writes the stop file after a hook failure, and `cmd/lexlegis/reset_test.go` shows the Hooks and Failed hook cases. A stop file stops each later law of the same report directory. So fixtures that need several hook failures in one `go test` execution remove the file before each law. The fixture of the command text test now runs the process that ends before the law with the hook failure. The stop file works across packages, which answers open item 1. The public API did not change.

## Unit 04.5: Database form (PRD unit 5)

**Why here:** needs the `dbtest/` module, drivers and containers of 07.1.

- A hand written `database/sql` reset on PostgreSQL. Not `sqlreset`.

**Tests:** `dbtest/reset_hooks_test.go`, `dbtest/reset_limits_test.go`.

**Observability and rollback:** test output. Revert.

**Acceptance:** the `dbtest/` tests pass.

### Result of unit 04.5 (2026-12-05)

Built: `dbtest/reset_hooks_test.go` and `dbtest/reset_limits_test.go` with a hand-written reset on PostgreSQL 18.7. They pass on Go 1.26 and 1.27, also with `-race`. The page criterion of HK-7 waits for unit 04.6.

## Unit 04.6: Limits page (PRD unit 6)

**Why last:** the page states the behavior of all earlier units, including 04.4 and 04.5.

- `doc/guide/reset.md` with every fact and table row of HK-7, and documented limits 1 to 3 with their exit codes. Link the specification. Add it to the documentation index.

**Tests:** `reset_limits_integration_test.go` reads the page and shows that a variable and a file remain.

**Observability and rollback:** the page is the user view of the limits.

**Acceptance:** HK-7 tests pass.

### Result of unit 04.6 (2026-12-05)

Built: `doc/guide/reset.md` and `reset_limits_integration_test.go`.

## Story and test file table

| Story | Integration test file | Built in | Complete after |
| --- | --- | --- | --- |
| HK-1 | `reset_hooks_integration_test.go`, `dbtest/reset_hooks_test.go`, `cmd/lexlegis/reset_test.go` | 04.1, 04.4, 04.5 | 04.5 and 04.4 |
| HK-2 | `reset_cleanup_integration_test.go` | 04.1 | 04.1 |
| HK-3 | `reset_shrink_integration_test.go` | 04.3 | 04.3 |
| HK-4 | `reset_shared_integration_test.go` | 04.1 | 04.1 |
| HK-5 | `reset_failure_integration_test.go`, `cmd/lexlegis/reset_test.go` | 04.2, 04.3, 04.4 | 04.4 |
| HK-6 | `reset_message_integration_test.go` | 04.2, 04.3 | 04.3 |
| HK-7 | `reset_limits_integration_test.go`, `dbtest/reset_limits_test.go` | 04.5, 04.6 | 04.6 |
| HK-8 | `reset_core_integration_test.go` | 04.1 | 04.1 |

## Conformance cases owned

| Case | Story | Test file |
| --- | --- | --- |
| Hooks | HK-1 | `reset_hooks_integration_test.go`, exit code in `cmd/lexlegis/reset_test.go` |
| Failed hook | HK-5 | `reset_failure_integration_test.go`, exit code and JSON in `cmd/lexlegis/reset_test.go` |

## Security review

Hooks are developer code that can destroy data. The library does not check which database a hook uses, so the page says to use a disposable one. A hook error can hold credentials and the library shows it unchanged. The page says so. The stop file lives in the temporary report directory of the command. Its content is a law name, and the output escapes it (RP-6). A blocking hook ends only at the test timeout.

## Compatibility and rollout

Laws without hooks keep working. Under plain `go test` other laws continue after a hook failure, which is a documented limit. If the stop file cannot be written, the command exits with 2.

## Open items for the owner

1. The stop file across packages and the `t.Failed()` reads are not tried. Units 04.2 and 04.4 show whether they hold. A failure there needs an ADR change.
