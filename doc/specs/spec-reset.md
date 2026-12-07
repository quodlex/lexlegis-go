# Reset PRD

Status: Draft · Owner: project owner · Last updated: 2026-12-05

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

All six phases are built. "APV" means "assumption pending validation".

## Problem and goal

A law runs many times. An application often keeps state outside the law, for example rows in a database. If one run leaves state behind, a later run can fail or pass for the wrong reason. A seed can also stop reproducing the failure.

Goal: a Go developer returns stored state to its start for every run. The developer sees when that reset breaks and knows what it does not undo. Automated coding agents are secondary users. They need fixed hook names and messages that name the failed hook.

Success criteria:

- A law that writes to a database can start every run from the same stored state with only the two hooks.
- A broken hook never gives a passed law. The one limit is a mark on a test that was already failed (HK-5).
- A developer can read one page and see which effects remain after a run.

## Scope

| Topic | In or out | Document | Priority |
| --- | --- | --- | --- |
| `BeforeRun` and `AfterRun`, their order and pairing | In | This file | Must |
| Hooks in shrinking, repeat and replay runs | In | This file | Must |
| Hook failures, the stop after them, and the failure that the output keeps (HK-5) | In | This file | Must |
| Core that needs no framework and no database (HK-8) | In | This file | Must |
| The page of reset limits | In | This file | Must |
| Shared hooks through embedding | In | This file | Next |
| Content of the hook failure message (HK-6) | In | This file | Must |
| Law type, name, factory, declarations, wrong method signatures | Out | `spec-law-authoring.md` | |
| Run loop, limits, rejections, verification | Out | `spec-execution.md` | |
| Seeds, repeat, shrinking | Out | `spec-replay-shrinking.md` | |
| Report, JSON, exit codes, the command | Out | `spec-reporting.md` | |
| The `database/sql` adapter and its limits | Out | `spec-database-adapter.md` | |
| Approval of changes to `laws/` | Out | `spec-law-protection.md` | |

Also out of scope:

- A built-in reset or database code in the core ([ADR 0001](../adr/0001-database-reset-in-layers.md)).
- Hook registration, and hooks around one action or around a whole law.
- A `context.Context` argument, a retry or a time limit for a hook.
- Reset for concurrent runs or processes that share one database.

If time is short, cut HK-4 first. The library needs no code for it, because Go embedding does the work.

## Terms and public API

The [specification terms](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#terms) apply. This document adds:

| Term | Meaning |
| --- | --- |
| Hook | The `BeforeRun` or `AfterRun` method of a law |
| Hook failure | A hook returns a non-nil error, panics or calls `runtime.Goexit`, or the outer `*testing.T` changes to failed while the hook runs. A skip or `FailNow` of the outer test in a hook also counts, as best-effort handling of unsupported use (APV) |
| Run failure | The reason, message and steps with which a run failed, together with the seed of the law. A configuration error found during a run counts, with its message |

A law can have these methods ([ADR 0002](../adr/0002-public-api.md)). The library finds them with unexported interfaces.

| Method | Purpose | Without it |
| --- | --- | --- |
| `BeforeRun() error` | Runs before each run | Nothing happens |
| `AfterRun() error` | Runs after each run | Nothing happens |

One run has this order:

1. The factory gives a new law value.
2. `BeforeRun`.
3. `Given`.
4. `Actions`, checks and steps.
5. `AfterRun`.

```go
// connect and shop belong to the application.
type StockNeverNegativeLaw struct {
	db   *sql.DB
	tx   *sql.Tx
	shop *shop.Shop
}

func (l *StockNeverNegativeLaw) BeforeRun() (err error) {
	l.db, err = connect()
	if err != nil {
		return err
	}
	l.tx, err = l.db.Begin()
	return err
}

func (l *StockNeverNegativeLaw) AfterRun() error {
	var err error
	if l.tx != nil {
		err = l.tx.Rollback()
	}
	if l.db != nil {
		err = errors.Join(err, l.db.Close())
	}
	return err
}

func (l *StockNeverNegativeLaw) Given() error {
	l.shop = shop.New(l.tx)
	return nil
}
```

This reset is wrong if the application commits or uses another connection.

## Requirements

The [Reset](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#reset) section of the specification defines the rules. The stories below add Go behavior. All added behavior is APV until the build tests it.

This PRD owns these specification requirements: `beforeRun` and `afterRun` in the shape, Reset 1 to 5, the paragraph on HTTP and queue effects, and Reset 6 for the core. `spec-database-adapter.md` owns Reset 6 for the adapter. This PRD also owns the behavior cases "Hooks" and "Failed hook".

### HK-1 Reset stored state around every search run

As a developer, I want code that runs before and after each run, so that every run starts from the same stored state.

- Given a law with both hooks. When it does several runs. Then each run calls each hook once.
- Given one run. When the law runs. Then `BeforeRun` comes before `Given`, and `AfterRun` comes after the last check.
- Given `BeforeRun` sets a field. When `Given`, an action, a check and `AfterRun` of the same run read it. Then they get that value.
- Given a law with neither hook, or with only one. When it runs. Then the run works.
- Given the extra factory call that only reads the declarations. When the law runs. Then the library calls no hook for that value.
- Given a configuration error that the library finds before the first run. When the law runs. Then the library calls no hook.
- Given a law that `--law` does not select. When the command runs. Then the library calls none of its hooks.
- Given hooks that roll back a transaction, and a law that writes a row. When all runs end. Then no run saw an earlier row and the database holds no row from the law.
- Given a law that passes and counts its hook calls (the "Hooks" [behavior case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md)). When it runs. Then the two counts are equal and are not less than `runs` in its report record.
- Given the same law. When the command runs it. Then it exits with code 0.

A hook with an optional name and another signature is a configuration error. [`spec-law-authoring.md`](spec-law-authoring.md#la-9-reject-a-wrong-optional-method) (LA-9) owns that check. A hook can have a value receiver or a pointer receiver.

### HK-2 Clean up after a run that does not pass

As a developer, I want `AfterRun` to run when a run does not pass, so that a failure does not leave state for the next run.

- Given a check fails. When the run ends. Then the library calls `AfterRun` before it starts another run or reports the result.
- Given `Given`, `Actions`, a condition, a choice function, an action or a check returns an error, panics or calls `runtime.Goexit`, or skips the test. When the run ends. Then the library calls `AfterRun`.
- Given a configuration error that the library finds during a run, after it called `BeforeRun`. When the run ends. Then the library calls `AfterRun`.
- Given `Rejections` panics, calls `runtime.Goexit` or skips the outer test in a run. When the run ends. Then the library calls `AfterRun`.
- Given an `Is`, `As` or `Unwrap` method of the application panics while the library matches an action error (EX-6). When the run ends. Then the library calls `AfterRun`.
- Given the run body (not a hook) marks the outer test as failed and the run has no other failure (EX-8). When the run ends. Then the library calls `AfterRun`.
- Given the factory gives a value that the library rejects in a later run (for example nil or the previous pointer). When the library stops. Then it calls no hook for that value.
- Given the factory panics, calls `runtime.Goexit` or skips the outer test in the call for a run. When the library stops. Then it calls no hook for that run ([EX-5](spec-execution.md#ex-5-change-the-limits)).
- Given a run failed and `AfterRun` succeeds. When the law reports. Then it gives the reason, message and steps of the run.

[`spec-execution.md`](spec-execution.md) owns the result of each of these failing parts. A skip or `Fatal` of the outer test from a run is best-effort handling of unsupported use (EX-8). A process that ends can prevent `AfterRun`. HK-7 documents this limit.

### HK-3 Reset the runs of shrinking and replay

As a developer, I want the same reset in shrinking and replay, so that a shortened or repeated failure comes from the same starting state.

- Given a failing law. When the library repeats and shrinks the sequence. Then every run that it starts calls both hooks.
- Given a reported seed. When the developer replays it with `LEXLEGIS_SEED`. Then every run of that execution calls both hooks.
- Given stored state that both hooks reset. When the developer replays a failure. Then the same failure occurs again.

Search, repeat, shrinking and replay use one run function, so no path can skip a hook.

### HK-4 Share one reset between laws

As a developer, I want to write a reset once and use it in many laws, so that no law has a different or missing reset by mistake.

- Given a struct that implements the hooks with pointer receivers. When a law embeds it by value. Then the runs of the law call those hooks.
- Given a law that declares its own hook and calls the embedded hook. When the law runs. Then both parts run in the order of the code.

Two embedded types with the same hook name at the same depth are not a silent case. Go promotes neither method. [LA-9](spec-law-authoring.md#la-9-reject-a-wrong-optional-method) makes this a configuration error, so no run starts. The same applies to a field that hides the hook of an embedded type. LA-9 owns these criteria and their tests.

The library does not detect these cases, and no error appears (HK-7 documents them):

- A law, or a type between the law and the embedded type, declares a hook and does not call the embedded one. The embedded reset does not run.
- Two embedded types have the same hook name at different depths. Go promotes the shallower one with no warning. The deeper reset does not run.
- A hook name is misspelled. The method never runs.
- A field of a function type has a hook name and no method of that name exists at any depth. The library never calls the field.

### HK-5 Stop when a hook fails

As a developer, I want a hook failure to stop the law, so that I never trust a result from state that was not reset.

- Given `BeforeRun` fails. When the law runs. Then the library does not call `Given`, calls `AfterRun` once and starts no other run.
- Given `AfterRun` fails. When the law runs. Then the library starts no other run, also for repeat and shrinking.
- Given a hook returns an error that `Rejections` accepts, or `RejectAs` matches. When the law runs. Then it is still a hook failure.
- Given a hook panics or calls `runtime.Goexit`. When the law runs. Then it is a hook failure, the test fails and the process continues.
- Given the outer test is not failed before a hook, and the hook calls `t.Error`, `t.Errorf` or `t.Fail` on it (for example `assert.NoError(t, err)` in `AfterRun`) and returns nil. When the hook ends. Then it is a hook failure, also in a repeat or a candidate. It is not a law failure with reason `error` by EX-8.
- Given such a mark in `BeforeRun`. When the law runs. Then the library does not call `Given`, calls `AfterRun` once and starts no other run.
- Given a hook calls `FailNow`, `Fatal` or `SkipNow` on the outer test (unsupported use, best effort, APV). When the law runs. Then it is a hook failure, the test does not pass and the process continues.
- Given a hook failure. When the law ends. Then the library fails the test with `t.Error`. The message names the law and the failed hook. The record says "did not run". The library does not judge the law as passed or vacuous.
- Given a search run failed and then its `AfterRun` fails. When the law reports. Then the output shows the hook failure first, then the reason, message, steps and seed of that run.
- Given a hook fails during the repeat. When the law reports. Then the output shows the hook failure first, then the reason, message, steps and seed of the search run.
- Given a hook fails during shrinking. When the law reports. Then the output shows the hook failure first, then the reason, message, steps and seed of the best sequence so far. That is the last accepted candidate, or the repeat run if no candidate was accepted. A run with a hook failure is never accepted.
- Given the "Failed hook" [behavior case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md). When the law runs. Then `AfterRun` ran.
- Given a hook failure under the command. When a later selected law of the same or another package reaches `Run`. Then it calls no factory and no hook, records "did not run" and fails with a message that names the first law with a hook failure.
- Given `--law` selects a law that has a hook failure. When a law that is not selected reaches `Run` later. Then it records "filtered" and returns as [`spec-reporting.md`](spec-reporting.md) says. It calls no factory and no hook, and its test does not fail.
- Given `Run` cannot create or write the stop file after a hook failure, when the law ends, then this is a record error as [`spec-reporting.md`](spec-reporting.md#records) says: `t.Error` with the cause, and the `lexlegis-error` attribute.
- Given two laws of one package run in parallel and both have a hook failure, when a later law reads the stop file, then the file holds one complete law name.
- Given the "Failed hook" case, or a hook failure after an earlier law failed. When the command runs. Then it exits with code 2 and writes no JSON file.

`go doc testing.T` says that `FailNow`, `Fatal` and `SkipNow` must be called only from the test goroutine. A hook runs in its own goroutine, so these calls from a hook are documented misuse. The behavior is observed and not a guarantee, as in EX-8 of [`spec-execution.md`](spec-execution.md#ex-8-survive-panics-and-exits).

The library finds a mark when it reads `t.Failed()` just before and just after each hook call, in search, repeat and shrinking runs (APV). This read comes before the EX-8 rule for the whole search run: a change during a hook is a hook failure. A mark is the safer case to stop on, because `assert.NoError` in a hook usually means that the reset broke. `t.Failed()` stays true once set. So the library cannot detect a mark in a hook if the test was already failed before that hook, for example before `Run`, or by the run body of the same or an earlier run. A mark from another goroutine during a hook also counts as a hook failure.

The record keeps the run failure, and the text output shows it with its steps. This is also true under plain `go test`.

The command shares the stop through a file named `stop` in its report directory ([ADR 0005](../adr/0005-command-and-discovery.md)). The file holds the name of the law. `Run` writes a temporary file and makes `stop` with `os.Link`, so the first writer wins and no reader sees a part of the file (APV). An error that matches `fs.ErrExist` means that another law won, and is not a record error. `Run` checks the `--law` filter first and the stop file second (APV). A law that is not selected never runs, so it has nothing to stop. Results of laws that ended before the failure stay as they were. Laws that already run in parallel continue. Under plain `go test` there is no report directory, so other laws continue and the exit code is 1. See open item 1.

### HK-6 Understand a hook failure

As a developer or a coding agent, I want the message to say how a hook broke and where, so that I can fix the reset.

- Given a hook returns an error. When the library shows it. Then the message names the law, the hook and the run number, and holds the `%T` and `Error()` of the error.
- Given a hook panics, calls `runtime.Goexit`, skips or marks the outer test as failed. When the library shows it. Then the message names the law, the hook, the run number and which of these happened. A panic message holds the panic value.
- Given both hooks fail in one run. When the law reports. Then the output shows both, `BeforeRun` first.
- Given a hook returns a nil pointer of type `*pkg.T` as `error`, and its `Error` method panics. When the library shows it. Then the message ends with `*pkg.T: <nil>`. Given the method returns a text. Then the message holds that text.
- Given the `Error` method of another hook error value panics. When the library shows it. Then the message ends with `<type>: Error method panicked: <value>`, where `<type>` is the `%T` of the error (APV).
- Given `BeforeRun` returns an error of either kind whose `Error` method panics. When the law runs. Then the test process continues, `AfterRun` still runs once and the result is a hook failure.

These forms are the same as in [EX-7](spec-execution.md#ex-7-fail-on-an-unexpected-error). EX-7 does not list a hook as a source, so this story states them for hooks.

The run number counts, from 1, every run that the library started for the law: search, repeat and shrinking (APV). Example (APV):

```text
lexlegis: hook failure: law stock_never_negative, AfterRun, run 3: *errors.errorString: connection is closed
```

- Given a hook failure and a report directory, when the record is written, then its cause is this message, unchanged. When both hooks fail, the cause holds both messages, one on each line, `BeforeRun` first. When a configuration error was found in the same run, its message follows on a new line.

The command writes no JSON file after a hook failure, so the text output is the only copy of this information. `spec-reporting.md` owns how the command prints it.

### HK-7 Know what a reset does not undo

As a developer, I want a list of what stays after a run, so that I can replace or reset those effects before they mislead me.

- Given the repository. When a developer opens `doc/guide/reset.md`. Then it holds every fact and table row below and links to the [specification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#reset).
- Given a law whose hooks roll back a transaction and whose action also sets a package variable, writes a file and commits through a second connection. When the next run starts. Then all three changes remain.

The page must state these facts:

- The core resets nothing outside the new law value that the factory gives. Hook code does all other reset. A factory that shares a pointer, map or variable shares its state.
- Hooks run for every run, also in shrinking and replay, so a slow hook costs more.
- `AfterRun` runs after a failed `BeforeRun`. It must cope with a `BeforeRun` that stopped part way.
- A typed nil pointer returned as `error` is a non-nil error, so it is a hook failure.
- Items 1 to 3 of "Assumptions and open questions", with their effect on the exit code.
- The four undetected cases of HK-4: a hook that overrides an embedded one and does not call it, the same hook name at different embedding depths, a misspelled name, and a field of a function type with a hook name.
- Two embedded hooks at the same depth are a configuration error (LA-9).
- A hook must report a problem by its returned error. A hook must not use the outer `*testing.T`. A `t.Error` in a hook is a hook failure, but not if the test was already failed. `FailNow` and `SkipNow` in a hook are unsupported.
- A hook must not depend on the goroutine of another part of the run.
- A hook that blocks is not stopped by the library. The `go test` time limit ends the process.
- Hooks can destroy data. The library does not check which database a hook uses. Use a disposable database.
- A hook error can hold application data or credentials. The library shows its text as the application wrote it, for example in CI logs. Do not put secrets in a hook error.
- Under plain `go test`, other laws continue after a hook failure. Under the command, laws that already run in parallel also continue.

The page must list at least these effects:

| Remains after a run | What the developer can do |
| --- | --- |
| Sent HTTP requests, email, jobs on a queue | Replace the client or queue with a fake, or clear it in a hook |
| Package variables, singletons, environment variables | Restore them in a hook |
| In-process caches and external caches | Create a new one or clear it in a hook |
| Files | Delete or recreate them in a hook |
| Goroutines, timers and background workers that a run started and that still run in later runs. They can change stored state after `AfterRun` and break reset and replay | Stop them and wait for them in `AfterRun` |
| Writes that the application commits, or that use another connection | Use another isolation method. See the [open question](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#open-questions) |
| Statements that commit implicitly, and sequences that a rollback does not return (APV, depends on the database) | Recreate the database or do not depend on ID values |
| The real clock and the random numbers of the application | Inject a clock and a random source |
| Anything after a process ends: unrecovered panic in an application goroutine, `os.Exit`, `log.Fatal`, test time limit, kill | Clean the state in `BeforeRun` |

### HK-8 Use the core without a framework or a database

As a developer, I want the core to need no application framework and no database, so that I can use hooks with any application and storage ([Reset 5](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#reset)).

- Given the root package. When `go list -deps` lists its imports. Then each package is in the standard library or in this module, and `database/sql` is not in the list.
- Given the `go.mod` of the main module. When a test reads it. Then it has no `require` directive.
- Given a law with hooks that keep state in memory. When `go test` runs it with no framework and no database. Then the hooks run as HK-1 says.

## Non-functional requirements


- Performance: no target. Hooks run once for each run. Speed with a real database is an open question that `spec-execution.md` owns.
- Security and data safety: hooks are developer code that can destroy data. HK-7 documents the risk. The library takes no credentials.
- Privacy: the library sends nothing. A hook error can hold application data or credentials, and the library shows it as the application wrote it. The page must say so.
- Reliability: HK-2 and HK-5 protect against a false pass and against state that leaks between runs.
- Scale: not applicable. Concurrent runs are outside version 0.1.
- Boundaries: the core imports no database code and no application framework. The main module gets no dependency ([architecture rules](../rules/architecture.md)).
- Observability: HK-6.
- Rollout: a new module with nothing to migrate. Laws without hooks work.

## UX and design

The interface is two Go methods and `go test` or command output. There is no graphical interface and no design system, so responsive layout and visual accessibility do not apply. Messages are plain text and do not depend on color.

- First use: write both hooks in one law, then move them to an embedded struct (HK-4).
- Empty state: no hooks, nothing happens.
- Errors: HK-5 and HK-6.
- Waiting: the library shows no progress for a slow hook.
- Reuse: Go embedding, returned errors and `testing` output.

## Stakeholders and acceptance

The project owner is the author, the engineer and the only sign-off. Acceptance: every story has a passing integration test, and `doc/guide/reset.md` exists. Items 1 to 3 are documented limits.

## Phases

"Reporting phase" and "replay phase" mean the units of [`spec-reporting.md`](spec-reporting.md) and the phases of [`spec-replay-shrinking.md`](spec-replay-shrinking.md).

| Unit | Stories and criteria | Depends on | Risk | Done when |
| --- | --- | --- | --- | --- |
| 1. Hooks in the search | HK-1 without the `--law`, exit code and database criteria (Units 4 and 5). HK-2. HK-4. HK-8. The deferred hook assertions of EX-4 and EX-5 in `spec-execution.md`, and of LA-3, LA-9 and LA-10 in `spec-law-authoring.md` | Phase A of `spec-law-authoring.md` (declarations, LA-9). Run loop and failures of `spec-execution.md`. Reporting phase 1 (records, `runs`, `go test` output) | Low | Their tests pass |
| 2. Hook failures in the search | HK-5 and HK-6 without the repeat, shrinking and command criteria | Unit 1 | Medium. Exit classification and the mark check | Tests of status, record, `AfterRun`, kept failure and messages pass |
| 3. Repeat, shrinking and replay | HK-3. The repeat and shrinking criteria of HK-5, including "no repeat or shrinking after `AfterRun` fails" | Unit 2. Replay phases 1 to 3 | Medium. The best sequence so far must survive a hook failure | Tests pass |
| 4. Command | The `--law` criterion and the exit code criterion of HK-1. The stop file (the write, because reporting phase 1 builds the check), exit code and JSON criteria of HK-5 | Unit 2. Reporting phases 2 (command), 3 (`--json`) and 4 (`--law`) | Medium. The records were tried only with a stand-in, and the stop file is not tried | Both conformance cases pass in full |
| 5. Database form | The database tests of HK-1 and HK-7 | Unit 1. Unit 1 of [`spec-database-adapter.md`](spec-database-adapter.md), which creates the `dbtest/` module, its drivers and its database containers | Low | The `dbtest/` tests pass |
| 6. Limits page | HK-7 | Units 1 to 5, because the page states their behavior | Low | HK-7 tests pass |

These are phase dependencies, not cycles between PRDs.

## Testing and traceability

Each story has integration tests that run real laws through `go test` or the command ([testing rules](../rules/testing.md)). All scenarios are at the integration level. There is no separate end-to-end level. Pure logic, for example message building, can also have unit tests.

Test files are in the module root unless the table says otherwise. Fixture laws are under `testdata/<case>/laws/` (`go test` and the command worked from a path inside `testdata` with a stand-in module, [trial record](../trials/trial-sqlreset.md#tool-setup-of-the-nested-module)). A test starts them in a child process, so a failing fixture does not fail the suite. Fixtures write their hook calls to a file that the test names. Tests of the core use files and hand-written fakes as stored state, so the main module keeps no dependency.

The `dbtest/` tests use a real PostgreSQL server in a container and a hand-written reset with `database/sql`, not `sqlreset` (APV). PostgreSQL is chosen because the HK-7 test needs a second connection that commits while the run transaction is open. `spec-database-adapter.md` owns the module, the driver and the server version.

Tests that depend on chance set `LEXLEGIS_SEED`. Tests run in Docker with Go 1.26 and 1.27. The best-effort criteria run on both versions.

| Story | Integration test file (proposed) | Key scenarios |
| --- | --- | --- |
| HK-1 | `reset_hooks_integration_test.go`, `dbtest/reset_hooks_test.go`, `cmd/lexlegis/reset_test.go` | Order and count. Shared field. One hook only. No hooks before the first run. Filtered law. Rollback leaves no row. "Hooks" case with exit 0 |
| HK-2 | `reset_cleanup_integration_test.go` | Failing check. Each failing part, also `Rejections`, `Is`, `As`, `Unwrap` and a mark on the outer test. Configuration error during a run. Rejected factory value. Panic, `Goexit` and skip in the factory call no hook. Failure kept |
| HK-3 | `reset_shrink_integration_test.go` | Call counts in repeat and shrinking. Replay with the seed |
| HK-4 | `reset_shared_integration_test.go` | Embedded struct. Own hook that calls the embedded one. The configuration error is tested under LA-9 |
| HK-5 | `reset_failure_integration_test.go`, `cmd/lexlegis/reset_test.go` | Error, panic, `Goexit` and `t.Error` mark in each hook. Mark during repeat and shrinking. Outer `FailNow` and `SkipNow` (best effort). Rejection from a hook. Stop file that cannot be written (the hook removes the report directory). Two parallel hook failures. Run and `AfterRun` both fail. Failure during repeat and during shrinking, with and without an accepted candidate. "Failed hook" case with exit 2 and no JSON. Later law in a second package. Unselected law after a hook failure of the `--law` law stays filtered. Earlier failed law |
| HK-6 | `reset_message_integration_test.go` | Message content for each kind of hook failure. Both hooks fail. Nil pointer error with a panic and with a text. Panic in `Error` of another value. Each in `BeforeRun` with `AfterRun` still run, and in `AfterRun` |
| HK-7 | `reset_limits_integration_test.go`, `dbtest/reset_limits_test.go` | Variable and file remain. Second connection remains (`dbtest/`). Page holds each fact and row |
| HK-8 | `reset_core_integration_test.go` | `go list -deps` of the root package. No `require` in `go.mod`. In-memory hooks run |

| Specification requirement or case | Story |
| --- | --- |
| `beforeRun`, `afterRun` | HK-1, HK-4 |
| Reset 1 and 2 | HK-1, HK-3 |
| Reset 3 | HK-2 |
| Reset 4 | HK-5 |
| Reset 5 | HK-8 |
| Reset 6 (core), HTTP and queue effects | HK-7 |
| Case "Hooks" | HK-1 |
| Case "Failed hook" | HK-5 |

## Assumptions and open questions

Documented limits ([Language limits](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#language-limits)). `doc/guide/reset.md` must state items 1 to 3 and their effect on the exit code.

1. Reset 4 is not met in full. Plain `go test` cannot stop other laws after a hook failure. It also cannot exit with code 2, which is a documented limit. The command exits with code 2 and stops laws that start later, but laws that already run in parallel (`t.Parallel`) continue to their end.
2. Documented limit (the process ends before the report). A panic in an application goroutine, `os.Exit`, `log.Fatal` or the test time limit ends the process. The library then cannot call `AfterRun`, so Reset 3 cannot hold in these cases. Under the command the exit code is 2.
3. Documented limit (a hook reports only through a state that was already set). A `t.Error` mark in a hook on a test that was already failed is not detected (HK-5). The library then does not stop, later runs can use state that was not reset, and the command can exit with 1 and not 2. The test still does not pass. Go gives no way to see a second mark.

APV, each with the answer used above:

1. Not an assumption any more: ADRs 0002, 0004 and 0005 are accepted.
2. `BeforeRun` runs before `Given` on the same law value. `AfterRun` also runs after a failed `BeforeRun`.
3. "Stop" means all laws that start later under the command, not only the law with the failed hook.
4. The run number and the message form of HK-6.
5. Embedding is enough to combine the resets of a developer.
6. A trial on 2026-12-04 (`golang:1.26`, go1.26.11) showed that `t.SkipNow` in a child goroutine, then `t.Error`, gives a failed test, that two embedded methods at the same depth are not promoted, and that a typed nil error is non-nil. A skip or `FailNow` of the outer test in a hook is documented misuse, so its handling is best effort. The rest of the hook behavior, including the `t.Failed()` reads, is not tried.
7. Not an assumption any more: `cmd/lexlegis/reset_test.go` shows that the stop file works across packages.
