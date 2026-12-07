# Reporting PRD

Status: Draft · Owner: project owner · Last updated: 2026-12-05

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Phases 1 to 5 are built. CI has not run on a host, so the CI criteria of RP-11 are not shown. "APV" means "assumption pending validation". Prefix: `RP`.

## Problem and goal

A law of a Go developer fails. The developer needs to know the broken rule, the calls that broke it and how to repeat them. A CI (continuous integration) job needs to know if the laws passed, failed or did not run. `go test` returns 1 for a failed test, a failed build and a panic. It writes no lexlegis report and cannot see law names across packages.

Goal: a developer finds the broken rule from the report. If the command knows that a law did not run, the build is never green. The known gaps are open items 1 to 6. A second user is a program, such as a CI step or a coding agent. It needs a fixed JSON shape and exit codes that it can trust.

Success criteria:

- The [wallet case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/wallet.md) gives its expected reason, last step and exit code through the command.
- Each "did not run" case in RP-3 and RP-4 ends with exit code 2.
- Each JSON report has the shape in the [specification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#report).

## Scope

| Topic | In or out | Document | Priority |
|---|---|---|---|
| Records, text report, failure block under `go test`, printed seed | In | this file | Must |
| `cmd/lexlegis`, how it drives `go test`, exit codes | In | this file | Must |
| JSON report and `--json` | In | this file | Must |
| Duplicate law names | In | this file | Must |
| Conformance wiring in CI | In | this file | Must |
| README, install guide, report guide | In | this file | Must |
| `--law` | In | this file | Must (the specification requires it) |
| `--timeout` | In | this file | Next, first to cut |
| Law declaration, names, discovery in `laws/`, declaration errors | Out | [`spec-law-authoring.md`](spec-law-authoring.md) | |
| Run loop, limits, rejections, vacuity, error messages | Out | [`spec-execution.md`](spec-execution.md) | |
| Reset hooks, hook failures, the stop after a hook failure | Out | [`spec-reset.md`](spec-reset.md) | |
| `LEXLEGIS_SEED`, seed choice, repeat, shrinking | Out | [`spec-replay-shrinking.md`](spec-replay-shrinking.md) | |
| Database adapter | Out | [`spec-database-adapter.md`](spec-database-adapter.md) | |
| Approval of changes and the user CI workflow | Out | [`spec-law-protection.md`](spec-law-protection.md) | |

Also out of scope for 0.1:

- HTML and JUnit formats, and JSON on standard output.
- Colour, progress display and translation.
- Report history.
- Other `go test` options on the command line.
- A package pattern other than `./laws/...`.

## Terms and public API

The [specification terms](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#terms) apply. [ADR 0005](../adr/0005-command-and-discovery.md) decides the command, discovery, records and exit code rules. [ADR 0002](../adr/0002-public-api.md) decides the Go API. This PRD adds no exported name.

| Term | Meaning |
|---|---|
| Record | The internal file that one `Run` call writes for the command |
| State | `started`, `passed`, `failed`, `filtered` or `did not run` |
| Selected law | Each law, or the one law that `--law` names |
| Lexlegis report | A regular file that holds a JSON object with exactly the keys `spec` and `laws` |

| Public surface | Purpose |
|---|---|
| `go get -tool github.com/quodlex/lexlegis-go/cmd/lexlegis` | Adds the command to a project |
| `go tool lexlegis [--json=<file>] [--law=<name>] [--timeout=<duration>]` | Runs the laws |

The documentation never shows `go run`, because it turns exit code 2 into 1. `LEXLEGIS_REPORT_DIR` and `LEXLEGIS_LAW` are internal.

### Records

A record holds: law name, seed, state, reason, message, runs, steps, and cause (why the law did not run). Each step holds the action name, the inputs in declared order and `rejected`. The types are in `internal/report`.

`Run` takes the law name from its type argument ([LA-7](spec-law-authoring.md#la-7-give-each-law-a-stable-name)). It then does these steps in this order:

1. Creates the record file, writes the name and the state `started`, and links the file to its test with `t.Attr("lexlegis", <file name>)`.
2. If `--law` does not select the law, writes `filtered` and returns.
3. If the stop file of [`spec-reset.md`](spec-reset.md#hk-5-stop-when-a-hook-fails) exists, writes `did not run` and returns.
4. Reads `LEXLEGIS_SEED` or takes a new seed ([`spec-replay-shrinking.md`](spec-replay-shrinking.md#rs-2-reject-a-bad-seed)). A bad value gives `did not run`.
5. Adds the seed to the record.
6. Calls the factory.

At the end it replaces the record with a rename, so no partial record remains. Records and the JSON file are written with an `encoding/json` encoder that has `SetEscapeHTML(false)`. Input values are held as `json.RawMessage`, so their bytes do not change on the way.

If `LEXLEGIS_REPORT_DIR` is empty or unset, there is no record. The name field of a record holds the law name. If the type gives no valid name, the field holds the Go type string. This does not change the file name, which always comes from `os.CreateTemp`.

| How the `Run` call ends | State | The record also holds |
|---|---|---|
| Each run passes and the law is not vacuous | `passed` | Seed |
| Reason `check`, `error` or `vacuous` | `failed` | Seed, reason, message, steps |
| `--law` does not select the law | `filtered` | Nothing more |
| A configuration error, before or during a run, also an invalid `LEXLEGIS_SEED` | `did not run` | The configuration error message as cause |
| A hook failure | `did not run` | The hook failure as cause. A configuration error of the same run follows it on a new line |
| The stop file exists | `did not run` | A cause that names the first law with a hook failure |
| The outer test is skipped inside the law | `did not run` | A cause that says the test was skipped |
| The process ends, or the final replace fails | `started` | Seed, if `Run` already chose it |

A `did not run` record also keeps an earlier failure of the same law, if one exists: reason, message, steps, seed and runs. This applies to a hook failure, a configuration error or a skip after a failed run, such as during shrinking. With an invalid `LEXLEGIS_SEED` there is no seed, so the record and the text report show none. A configuration error is never `failed`.

A record error is any failure to create, write or replace the record, to find out if the stop file exists, or to write the stop file. A stop file that does not exist is not an error. On a record error, `Run`:

1. Calls `t.Error` with the cause and the law name.
2. Calls `t.Attr("lexlegis-error", "record")`.
3. Does not call the factory if the error comes before the law starts.

The second step is necessary. Without it, another `failed` record of the same test could explain the failed test, and the command could exit with 1. This attribute is a choice that this PRD adds to ADR 0005 (APV 6).

## Requirements

The specification sections [Report](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#report), [Exit codes](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#exit-codes) and [Command](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#command) define the rules. The stories add Go behaviour. All Go behaviour here is APV until its test passes.

### RP-1 See a failure under `go test`

As a developer, I want the failure report under `go test` or my editor, so that I can debug at once.

- Given a failing law, when `go test` runs it, then `Run` calls `t.Error` with the failure block of RP-5, including the seed.
- Given a passing law, when `go test -v` runs it, then `Run` logs one line with `passed`, the seed and the number of runs.
- Given no `LEXLEGIS_REPORT_DIR`, when a law runs, then `Run` writes no record and ignores `LEXLEGIS_LAW`.
- Given a law with a configuration error, when `go test` runs it, then the test fails and the output never calls the law passed.
- Given `LEXLEGIS_REPORT_DIR` names a path where `Run` cannot create the record, when a law that would pass runs, then `Run` calls `t.Error` with the cause, calls no factory and the test fails.
- Given the report directory disappears while the law runs, when `Run` cannot replace the record, then the test fails and the output names the cause.
- Given the stop path in the report directory is a symbolic link to itself, so `Run` cannot check for the stop file, then the test fails with the cause. The law does not run.
- Given a configuration error or an invalid `LEXLEGIS_SEED` and a report directory, when `Run` returns, then the record is `did not run` and its cause is the message.

Unit 1 of this document builds the stop file check. [`spec-reset.md`](spec-reset.md) Unit 4 builds the write.

Plain `go test` keeps its own exit codes (open item 2). It can show a cached result, so the guide says to add `-count=1`.

### RP-2 Get a trustworthy pass or fail

As a developer, I want one command with the specification exit codes, so that CI can act on the result.

- Given that each selected law passes and no case of RP-3 or RP-4 applies, when the command ends, then it exits with 0.
- Given that each selected law ran, one or more failed and no case of RP-3 or RP-4 applies, when the command ends, then it exits with 1. This applies to `check`, `error` and `vacuous`.
- Given the faulty wallet, when the command ends, then the code is 1 and the reason is `check`.
- Given the same run, when the report appears, then the last step is a `withdraw` that leaves -1.
- Given the reported seed in `LEXLEGIS_SEED`, when the command runs again, then the steps are the same.
- Given the corrected wallet, when the command ends, then the code is 0.
- Given a cached `go test` result, when the command runs, then each selected law runs again.
- Given `GOFLAGS` with `-run`, `-skip`, `-failfast` or `-list`, when the command runs, then each selected law runs.
- Given `GOFLAGS` with `-bench` or `-fuzz`, and a benchmark and a fuzz test under `laws/`, when the command runs with passing laws, then it exits with 0.
- Given an inherited `LEXLEGIS_REPORT_DIR` or `LEXLEGIS_LAW`, when the command starts, then it removes the value.
- Given `LEXLEGIS_SEED`, when the command runs, then it passes the value to the laws unchanged and does not validate it.

The command runs this in the current directory. A user starts it at the module root. The command does not check this, so a test can start it in a fixture directory that has its own `laws/`.

```sh
go test -count=1 -p=1 -json -run= -skip= -failfast=false -list= -bench= -fuzz= [-timeout=D] ./laws/...
```

The empty `-bench=` is necessary. A passing benchmark gives a `run` event and no `pass`, `fail` or `skip` event, which RP-3 would read as a cut off test. A trial in `golang:1.26` and `golang:1.27` on 2026-12-04 showed this, and that the empty flags are accepted with two packages.

It creates a temporary report directory and removes it when it ends. It reads each record file of that directory and never opens a path that a test attribute names. An attribute that matches no record file gives code 2. A line of `go test -json` that is not an event, or a failed `go test` that no failed law explains, also gives code 2. On Unix the command starts `go test` in its own process group, so that an interrupt also ends the test binaries.

Under `go test`, `os.Exit(0)` is a panic. A call in an action is then a failure with reason `error` and not a `started` record.

### RP-3 Know when laws did not run

As a developer, I want exit code 2 and a cause when laws did not run, so that no untested rule looks passed.

When the command meets a case below, then it exits with 2 and prints the cause on standard error. Code 2 wins over code 1.

| Given | Extra "then" |
|---|---|
| `laws/` is missing or holds no law (zero records) | |
| `--law` matches no law | The cause lists the known names |
| A configuration error from any PRD, also an invalid `LEXLEGIS_SEED`. The record is `did not run` | The cause names the law |
| A hook failure ([`spec-reset.md`](spec-reset.md)) | The output keeps all content that the reset PRD requires |
| A record is `did not run` for any other cause | The cause of the record appears |
| A record stays `started`: panic in an application goroutine, `os.Exit`, `log.Fatal` or timeout | The cause names the law and the seed |
| A build fails, or `go test` cannot start | The build output appears |
| The events show a skipped test, also one that is not a law | The cause names the test |
| A package or test fails and no failed record explains it | The output of that package appears |
| A test has a `run` event and no `pass`, `fail` or `skip` event | The cause names the test and its package |
| A package fails and has no end line (see below) | The cause names the package. Its output appears |
| A package passes and has no pass line (see below) | The cause names the package. Its output appears |
| An `attr` event has the key `lexlegis-error` (record error) | The cause names the test |
| The command cannot read a record, or it is interrupted | |

- A failed test is explained only if it, or one of its subtests, links a `failed` record. A failed package is explained only if it has an end line, it has a failed test, each of its failed tests is explained and each of its tests with a `run` event has a terminal event.
- The end line is an output event with no test name whose text is exactly `FAIL` and a line break. The `testing` package prints it after all tests of the package ended. The later line `FAIL <package> <time>` is not the end line. A process that dies between two tests leaves no test open, and later laws have no record. Only the missing end line shows this.
- The pass line is an output event with no test name whose text is exactly `PASS` and a line break. The `testing` package prints it when `m.Run` ran and passed. A `TestMain` that exits with 0 and does not call `m.Run` gives a `pass` event and no pass line. Its laws did not run.
- Given a package whose `TestMain` calls `os.Exit(0)` or returns without `m.Run`, and another package with a passing law, when the command ends, then the code is 2 and the cause names the first package.
- Given a law that fails and a later test in the same package that calls `os.Exit(1)`, when the command ends, then the code is 2 and the cause names the later test.
- Given a law that fails and a later test in which a goroutine panics, when the command ends, then the code is 2 and the cause names that test.
- Given events with an explained failed test, a failed package, no open test and no end line, when the command decides the exit code, then it is 2.
- Given a test that calls `Run` twice, where the first law fails and the second has a record error, when the command ends, then the code is 2.
- Given one law that passes and another law with a record error, when the command ends, then the code is 2.
- A package that has no test files gives a `skip` event with no test name. This is not a skipped test, and it needs no pass line.
- The command returns 0 only if it holds one or more selected records and each is `passed`. It does not infer a pass from the absence of a failure.
- Partial run: given law `a_fails` and law `b_broken` with no action, when the command ends, then the code is 2.
- In that case, no JSON file exists. The text report shows the failure and seed of `a_fails`.
- Given a directory `laws/` with no law (no laws), when the command ends, then the code is 2 and no JSON file exists.

### RP-4 Keep law names unique

As a developer, I want the command to reject two laws with one name, so that a report entry and `--law` point at one law.

- Given two law types with one name in two packages, when the command ends, then it exits with 2 and names the law.
- Given two `Run` calls for one law type, when the command ends, then it exits with 2.
- Given duplicate names and `--law` for any law, when the command ends, then it exits with 2.

[`spec-law-authoring.md`](spec-law-authoring.md) defines how a name comes from a type.

### RP-5 Read the text report

As a developer, I want a text report of each law, so that I can see what broke and what a green result covers.

- Given a complete execution, when the command ends, then standard output lists each selected law in name order.
- A complete execution is one with exit code 0 or 1.
- Given a failed law, when the report appears, then it shows name, reason, seed, runs, message, numbered steps and a replay line.
- Given a rejected step, when it appears, then it has the mark `(rejected)`.
- Given a failed law with no step, when the report appears, then it says that no step ran.
- Given a passed law, when the report appears, then it shows name, `PASSED`, seed and runs, and nothing else.
- Given a complete report, when it ends, then a summary line gives the counts of laws, passed and failed, and the exit code.
- Given that each law passes, when the report ends, then it says that no failure was found. It does not say "correct" or claim proof ([ADR 0002 of the specification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/adr/0002-search-for-counterexamples-not-proof.md)).
- Given exit code 2 after `go test` started, when the report appears, then standard output lists each selected law that has a readable record, in name order. A `filtered` law is not listed.
- In that report, a `passed` or `failed` record has its normal block. A `did not run` or `started` record has the label `DID NOT RUN`.
- A `DID NOT RUN` block shows the name, the seed if one exists, and the cause. For a `started` record the cause is that the test process ended before the law finished.
- Given a `did not run` record that keeps a failure, then the block shows the cause first. Then it shows `failure before the stop` with reason, runs, message, numbered steps and the replay line. All of this goes to standard output.
- In that report, the summary counts the listed laws as passed, failed and did not run. It says `Incomplete`. It never says that no failure was found, also when each listed law passed.
- A law that `go test` never reached has no record and is not counted. The summary says that other laws can be missing.
- Standard error also names the cause of each exit code 2, as RP-3 says. Package output that the command relays there can hold the kept failure a second time.
- Given a usage error or a `--json` path that RP-8 rejects, then there is no report, because no law ran.
- Given any report, when it appears, then it has no colour codes.

The `runs` value is the number of runs that the search and shrinking started, including the repeat. The call of the factory that reads declarations is not a run. The message content for each reason belongs to [`spec-execution.md`](spec-execution.md), [`spec-replay-shrinking.md`](spec-replay-shrinking.md) and [`spec-law-authoring.md`](spec-law-authoring.md).

```text
FAILED balance_never_negative (check), seed 48213, 17 runs
  balance is -1
  1. withdraw(amount: 101)
  replay: LEXLEGIS_SEED=48213 go tool lexlegis --law=balance_never_negative

1 law: 0 passed, 1 failed. Exit 1.
```

An example with exit code 2. A hook failed during shrinking of the second law:

```text
PASSED a_passes, seed 7, 500 runs

DID NOT RUN balance_never_negative, seed 48213
  lexlegis: hook failure: law balance_never_negative, AfterRun, run 18: *errors.errorString: connection lost
  failure before the stop (check), 18 runs
    balance is -1
    1. withdraw(amount: 101)
    replay: LEXLEGIS_SEED=48213 go tool lexlegis --law=balance_never_negative

2 laws: 1 passed, 0 failed, 1 did not run. Incomplete: other laws can be missing. Exit 2.
```

Application output and `t.Log` lines from explained or passed tests do not appear in command output. A developer who needs them uses `go test -v`.

### RP-6 Read any input value safely

As a developer, I want each input value in a readable and safe form, so that no value can break the report.

- Given an input, when the library calls the action, then it encodes the value with an `encoding/json` encoder that has `SetEscapeHTML(false)`, before the call, and drops the final line break. An action that changes the value does not change the report.
- Given the string `<a&b>`, when both reports appear, then they show `<a&b>`.
- Given an encoding that returns an error or panics, when the report appears, then the value is the string of its Go type (`%T`). Examples are a channel, a function, `NaN` and a cycle.
- Given a value in a failing step, when both reports appear, then they show the same encoding. In the text report, inputs keep the declared order.
- Given a non-printable rune in a name, input, message or cause, when the text report appears, then it is escaped. This includes the `cause` of a `DID NOT RUN` block and a kept failure.
- Given such a rune in a cause, law name, test name or package name, when the command names it on standard error (RP-3, RP-5, RP-8), then it is escaped.
- Given such a rune, when `Run` calls `t.Error` or `t.Logf` (the failure block, the pass line, a record error, a configuration error or a hook failure), then it is escaped.
- Given a hook that returns an error with the rune `U+001B`, when the command ends, then neither stream holds that rune from lexlegis text. The `DID NOT RUN` block shows `\x1b`.
- Given a message or cause with more than one line, then each line has the indent of its block, so it cannot pass as a report line.

A rune is non-printable if `unicode.IsPrint` is false. The escape is the Go form, such as `\x1b`. Line breaks in a message or cause stay. In a name, a line break is escaped. The root package and the command use one function in `internal/report`.

These stay raw: build output, the output of an unexplained or cut off package that the command relays, and what the application or `go test` writes itself. They can hold terminal control sequences, as under plain `go test`. The report guide says this. The JSON file follows `encoding/json` and is not terminal text.

The encoder runs `MarshalJSON` and `MarshalText` of the value. The report guide says this. It also says that a struct with no exported field shows as `{}`, so authors can choose identifiers to avoid this.

### RP-7 Get the result as JSON

As a developer or a coding agent, I want the result as JSON, so that a program can read it without a text parser.

- Given `--json=<file>` and exit code 0 or 1, when the command ends, then the file has the [specification shape](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#report).
- In that file, `spec` is `"0.1"` and there is no extra field.
- Given the same execution, when the file is written, then its laws, values and name order match the text report.
- Given a passed law, then it has no `reason`, `message` or `steps`.
- Given a failed law with no step, then `steps` is `[]` (`omitzero` on the slice, also in the record).
- Given a step with no input, then `input` is `{}`.
- Given any law, then `seed` is present as an exact integer.
- Given an integer input above 2^53, such as `math.MaxInt`, then the record, the text report and the JSON file hold the same digits. The command never decodes input values into `any`.
- Given no `--json`, then the command writes no report file.
- Given exit code 2, then the command writes no JSON file.

### RP-8 Keep my files safe

As a developer, I want the command to remove only an old report, so that I lose no file and read no old result.

The command does these before any law runs, after it parsed all options.

- Given a lexlegis report at the path, then the command removes it.
- Given any other file, a directory or a symbolic link at the path, then it stays, no law runs and the code is 2.
- Given a parent directory that is missing or not writable, then no law runs and the code is 2.
- Given a write that fails after the laws ran, then the code is 2 and no partial file remains. The command writes a temporary file in the same directory and renames it.
- Given a usage error, then the command changes no file.

A relative path starts at the current directory. Only the owner can read the new file, because a report can hold secrets.

### RP-9 Run one law

As a developer, I want to run one law by the name in the report, so that I can work on one failure.

- Given `--law=a_passes` and a failing law `b_fails`, when the command ends, then the code is 0.
- In that case, only `a_passes` ran and only it is in the reports.
- Given a law that is not selected, when its test calls `Run`, then `Run` writes a `filtered` record and returns. It calls no factory and no `t.Skip`.
- Given a name that no law has, then the code is 2.

A build failure, a skipped test or an unexplained failure in `laws/` still gives 2 with `--law`.

### RP-10 Control the command safely

As a developer, I want a wrong command line to stop the command, so that a wrong CI step is never green.

- A usage error is `--help`, an unknown or repeated option, an empty or missing value, or another argument.
- Given a usage error, then the code is 2 and usage appears on standard error. No law runs and no file changes.
- Given `--timeout=30m`, then the command passes the value to `go test`. It applies to each package.
- Given a `--timeout` value that `time.ParseDuration` rejects, then it is a usage error.
- Given no `--timeout`, then the command passes no `-timeout` flag. The `go test` default of 10 minutes applies, unless `GOFLAGS` sets another.

The command uses the standard `flag` package with a value type that accepts one set. Forms that `flag` accepts, such as `-law x`, work too.

### RP-11 Trust the library

As a user of lexlegis, I want its CI to run the conformance cases, so that it follows the specification.

- Given a change to the library, when CI runs on Go 1.26 and 1.27, then it runs the wallet case and each [behavior case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md).
- Given one failed case, then the CI job fails.

This PRD owns the cases Wallet (all four results), No laws, Partial run, Selected law and Other file. Other PRDs own the other cases. Each owner asserts status, reason and steps from records first. After phase 3 it adds exit code and JSON assertions to the same test. CI also runs the tests of the nested modules `dbtest/` and `compattest/`.

### RP-12 Start from the documentation

As a new user, I want a README and an install guide that work as written, so that I get a first result.

- Given an empty module, when the developer follows `doc/guide/install.md`, then the wallet law fails with code 1.
- Given the fixed wallet, when the command runs again, then it exits with 0.
- Given `README.md`, then it says what lexlegis is and that a pass is not proof.
- The README also shows installation, the wallet example, the command and the warning about secrets. It says that CI must use the command.
- Given `doc/guide/report.md`, then it states each case of [Language limits](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#language-limits) that applies, with its effect on the exit code. These include: no stop of other laws after a hook failure (without the command, or already in parallel), a law that the test runner never gives to the library, project code that imitates or changes the output or the filters of the test runner, and output that looks like the end of a test run when the process dies (exit code 1 is then possible). It also describes the text report, the JSON file, exit codes, options, input encoding, the limits of plain `go test` and this warning: a report can hold secrets or personal data.
- Given the report guide, then it says that a seed or an integer input can be larger than 2^53, so a JSON reader must keep it as an integer.

## Non-functional requirements

- Performance: no target. Nothing is measured. `-p=1` runs one package at a time (design choice, APV). `t.Parallel` is the choice of the developer.
- Security: the command runs developer code with the same trust as `go test`. RP-6 escapes terminal control sequences in the text that lexlegis formats. Relayed build and package output and application output stay raw. RP-8 stops the loss of other files.
- Privacy: messages and inputs can hold secrets or personal data. The command sends nothing over a network. It writes only the temporary report directory and the `--json` file. `go test` writes its own caches.
- Reliability: RP-3, RP-4 and RP-8 protect against a false pass and a stale report.
- Scale: one sequence at most for each law. Long strings stay complete.
- Observability: standard error names the cause of each exit code 2.
- Boundaries: the main module has no dependency. `internal/report` does not import the root package. `main` only calls a function that takes arguments, writers and the environment and returns the exit code.
- Rollout: a new module with no users to migrate. The `spec` field states the specification version. The specification is a draft, so the shape can change. The record format is internal. The command and the library come from one module version.

## UX and design

The interface is a command, plain text and a JSON file. There is no graphical interface or design system, so responsive layout does not apply.

- First use: `go get -tool`, write a law in `laws/`, run `go tool lexlegis`.
- Empty state: no law found gives code 2 with a cause that names `laws/`.
- Waiting: the report appears when `go test` ends. There is no progress display.
- Success: RP-5 says that no failure was found.
- Errors: each cause names the law, test, package or file if the command knows it.
- Output streams: the report goes to standard output. Causes, usage and build output go to standard error.
- Accessibility: words carry each status. No meaning depends on colour.
- Reuse: `go test` runs the laws. The standard `flag` and `encoding/json` packages do the rest.

## Stakeholders and acceptance

The project owner is author, engineer and the only sign-off. Acceptance: each story has a passing integration test, each owned conformance case passes in CI. The documented limits below are in the guide.

## Phases

| Unit | Stories | Depends on | Risk | Done when |
|---|---|---|---|---|
| 0. Trial | RP-3 | none | High. Done on 2026-12-05 ([result](../plans/plan-06-command-reports.md#result-of-unit-060-2026-12-05)). Before it, the record flow with `t.Attr` was not tried end to end | A trial links records to events in each case of the RP-3 table, or records the gap |
| 1. Records and `go test` output | RP-1, RP-6, the Records section | Unit 0, execution loop ([`spec-execution.md`](spec-execution.md)) | Low | Tests of RP-1 and RP-6 pass, except the deferred criteria below |
| 2. Command and exit codes | RP-2, RP-3, RP-4, RP-10 | Unit 1, units A to C of [`spec-law-authoring.md`](spec-law-authoring.md), [`spec-reset.md`](spec-reset.md) units 1 and 2 for the hook case, [`spec-replay-shrinking.md`](spec-replay-shrinking.md) phases 1 to 4 | High. A missed path gives a false pass | Their tests pass, except the deferred criteria below |
| 3. Text and JSON reports | RP-5, RP-7, RP-8 | Unit 2 | Low | Their tests pass, and the criteria deferred to unit 3 pass |
| 4. Selection with `--law` | RP-9 | Unit 3 | Medium. A wrong filter gives a false pass | Tests of RP-9 pass, and the criteria deferred to unit 4 pass |
| 5. Conformance, CI, documents | RP-11, RP-12 | Units 3 and 4, [`spec-replay-shrinking.md`](spec-replay-shrinking.md) | Medium. Needs each other PRD for the full case set | Tests pass on both Go versions, and the criteria deferred to unit 5 pass |

Unit 2 needs the replay phases for two reasons. The invalid `LEXLEGIS_SEED` row of RP-3 needs the seed validation of replay phase 1. The minimum seed read of the execution PRD does not validate. The replay PRD also places the command after its phase 4.

Unit 2 parses all three options, also `--json` and `--law`. It writes no report and selects nothing. Deferred criteria:

| Criterion | From unit | To unit |
|---|---|---|
| RP-1: the record of an invalid `LEXLEGIS_SEED` | 1 | 2 |
| RP-6: the text report and the JSON file show the same encoding, input order and escaping. Standard error escapes. The hook error with a control rune | 1 | 3 |
| RP-3: the partial run shows the failure and seed of `a_fails` on standard output | 2 | 3 |
| RP-3: no JSON file for partial run and no laws, tested with `--json` | 2 | 3 |
| RP-3: the text output keeps the content that the reset PRD requires after a hook failure | 2 | 3 |
| RP-10: a usage error leaves an old report at the `--json` path unchanged | 2 | 3 |
| RP-3: the `--law` row. RP-4: duplicate names with `--law` | 2 | 4 |
| RP-2: the last `withdraw` step of the wallet and the same steps on replay | 2 | 5 |

[`spec-database-adapter.md`](spec-database-adapter.md) (exit code 2 tests) and [`spec-law-protection.md`](spec-law-protection.md) need unit 2. This is a phase dependency, not a cycle between PRDs.

## Testing and traceability

All levels are integration unless stated. Command tests in `cmd/lexlegis` build the command, start it as a process in `testdata/<case>/` and assert on exit code, both streams and files. Each fixture has its laws in `testdata/<case>/laws/`. Tests that depend on chance set `LEXLEGIS_SEED`. Unit tests also cover the exit code decision, escaping, input encoding and option parsing.

| Story | Integration test file (proposed) | Key scenarios |
|---|---|---|
| RP-1 | `report_integration_test.go` | Fail, pass with `-v`, configuration error and invalid seed records, record cannot be created or replaced, stop path that loops, a control rune in the `t.Error` failure block |
| RP-2 | `cmd/lexlegis/wallet_test.go` | Faulty, replay, corrected, hostile `GOFLAGS` (also `-bench` and `-fuzz`) |
| RP-3 | `cmd/lexlegis/didnotrun_test.go` | Each table row, partial run, no laws, package with no test files. A failing law then a later test with `os.Exit(1)`, and with a goroutine panic. Record error with a passing law, and as the second `Run` of a failing test (the fixture sets `LEXLEGIS_REPORT_DIR` to a bad path with `t.Setenv`). A package with `TestMain` that calls `os.Exit(0)`, and one that returns, each without `m.Run`. A unit test of the decision function gives it events with no end line and no open test, and a `pass` event with no pass line |
| RP-4 | `cmd/lexlegis/duplicate_test.go` | Two packages, two calls, with `--law` |
| RP-5 | `cmd/lexlegis/text_test.go` | Check, vacuous, rejected step, all pass, order. Exit 2: did not run, started, kept failure on standard output, counts, no "no failure was found" |
| RP-6 | `cmd/lexlegis/input_test.go` | Mutated slice choice, failing and panicking marshaler, control runes in input, name and message, a hook error with `U+001B` on both streams, a multi-line cause |
| RP-7 | `cmd/lexlegis/json_test.go` | Shape, `[]` and `{}`, large seed and large input, no file on 2 |
| RP-8 | `cmd/lexlegis/jsonpath_test.go` | Old report removed, other file kept, link, missing directory. Failed write: a fixture law makes a directory at the `--json` path. Directory that is not writable: root ignores this, so the test skips under root, and CI runs the tests as a user that is not root |
| RP-9 | `cmd/lexlegis/select_test.go` | Selected law, unknown name |
| RP-10 | `cmd/lexlegis/usage_test.go` | Each usage error, `--timeout` ends a slow law |
| RP-11 | `cmd/lexlegis/wallet_test.go`, `didnotrun_test.go`, `select_test.go`, `jsonpath_test.go`, `ci_test.go` | The first four run real laws for the owned cases Wallet, No laws, Partial run, Selected law and Other file. The behavior cases of other PRDs run in the test files that those PRDs name. `ci_test.go` is a text check: `.github/workflows/ci.yml` (APV) runs all tests of all three modules on both versions, so none of these tests is left out |
| RP-12 | `cmd/lexlegis/docs_test.go` | Install steps in a temporary module with a local `replace`, guide examples match fixtures |

## Assumptions and open questions

### Documented limits

Items 1 to 4 are allowed by [Language limits](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#language-limits).

1. Documented limit (the process ends before the report). A panic in an application goroutine, `os.Exit`, `log.Fatal` or `-timeout` kills the test process. The command cannot report that law as `failed` with steps. The result is exit code 2, with the law and seed from the `started` record. The same events under the factory or a hook give the same result. Item 6 holds one exception.
2. Plain `go test` cannot give exit codes 0, 1 and 2, project-wide unique names or JSON. Only the command does. This is a documented limit (laws run without the command). Documented limit (the test runner cannot stop other laws): plain `go test` also cannot stop other laws after a hook failure. The same applies to laws that already run in parallel under the command.
3. Some laws that do not run are missed. In particular, these are not detected:

   - A law type that no `Test` function passes to `Run`.
   - A file or directory that `go test ./laws/...` skips silently, in each case that [LA-8](spec-law-authoring.md#la-8-find-laws-in-laws) lists.
   - A `TestMain` or `init` that prints the pass line itself and exits with 0 without `m.Run`.
   - A `TestMain` that changes the test filter flags, such as `test.run`, before `m.Run`. The package passes with its pass line.

   If other laws pass, the code is 0. Version 0.1 accepts this, guarded only by approval of changes to `laws/`.

   These are documented limits. The first case: the test runner never gives the law to the library. The second: the test runner skips a law with no signal. The third and fourth: project code imitates or changes the output or the filters of the test runner. The exit code can be 0.
4. Documented limit (the language tool fails to build or start the command). If `go tool` cannot build the command or resolve its module, for example after a bad `replace` line, it exits with 1 and not 2. No lexlegis code runs, so the library cannot change this. A trial in `golang:1.26` and `golang:1.27` on 2026-12-04 showed it for a build error. The build is still not green. A caller can tell the cases apart, because a real exit 1 prints a `FAILED` block.

### Accepted limit

5. A package that fails outside any test after all its tests ended can give exit code 1 and not 2. This needs an explained failed law in the same package. For example, `TestMain` calls `m.Run` and then `os.Exit(1)` because teardown failed. The events are the same as for the normal `os.Exit(m.Run())`, so the command cannot tell them apart. A panic in teardown adds output, but the command does not parse panic text. The end line shows that `m.Run` finished, so no test was cut off. The build is still not green.

6. The end line and the pass line are fixed texts, and application output can equal them. Output that `TestMain`, `init` or a background goroutine writes while no test runs is a package event with no test name. A written `FAIL` line can stand in for the end line when the process dies between tests, which can give 1 and not 2. A written `PASS` line can hide a missing `m.Run` (item 3). Both are documented limits. A written `PASS` line is project code that imitates the output. For the written `FAIL` line, [Language limits](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#language-limits) allows exit code 1 only in this case. The `OutputType:"frame"` field does not help: Go 1.27 also sets it on these written lines (trial below), and Go 1.26 does not have it.

### Checked

A trial on 2026-12-04 (image `golang:1.26`, go1.26.11, no lexlegis code) showed:

- `./laws/...` runs from a directory inside `testdata` of the module.
- `-list=` replaces `-list` from `GOFLAGS`.
- `go test -json` gives an `attr` event with the subtest name.
- A missing `laws/` gives a `build-fail` event and exit 1. A `laws/` with no package gives only a warning and exit 1.
- A package with no test files gives a `skip` event with no test name.
- `go get -tool` with a local `replace` works offline, and `go tool` keeps exit code 2.

A second trial on 2026-12-04 (go1.26.11 and go1.27.4, no lexlegis code) used a failing test with an `attr` event:

- A later test that calls `os.Exit(1)`, or in which a goroutine panics, has a `run` event and no terminal event. The package has no end line. A paused and continued parallel test behaves the same.
- A later test that calls `os.Exit(0)` gets a `fail` event. The package has no end line.
- `TestMain` with `os.Exit(1)` or `os.Exit(3)` after `m.Run` gives the same events as `os.Exit(m.Run())`. All have the end line.

A third trial on 2026-12-04 (go1.26.11 and go1.27.4, no lexlegis code) showed:

- A `TestMain` that calls `os.Exit(0)` or returns without `m.Run` gives an `ok` output line and a `pass` event, and no pass line.
- A package that ran `m.Run` and passed has the pass line, also with only a benchmark, with `-cover` and with `-v`.
- A `TestMain` that prints `PASS` and exits with 0 gives the same events as a real pass. One that sets `test.run` to match nothing passes with the pass line.
- A `TestMain` that prints `FAIL` and exits with 1 gives a package output event with that text. Go 1.27 marks it `frame`.

### APV

1. Not an assumption any more: the module path `github.com/quodlex/lexlegis-go` and Go 1.26 as the minimum are decided.
2. Not an assumption any more: ADRs 0002 to 0005 are accepted.
3. Not an assumption any more: the [trial of unit 0](../plans/plan-06-command-reports.md#result-of-unit-060-2026-12-05) showed the record flow with `t.Attr`, with a stand-in for the library.
4. Not an assumption any more: the same trial showed the same events on Go 1.26 and 1.27.
5. The explanation rule of RP-3 is enough. A test that has a failed law and also fails for another reason counts as explained, and the code is 1, not 2. A record error is the exception, because it has its own attribute. The end line is a fixed text of the `testing` package and not a documented guarantee. If a Go release changes it, each failed law gives 2, which is safe, and the wallet test fails. The pass line is also not a documented guarantee. If it changes, each passed package gives 2, which is safe, and the corrected wallet test fails.
6. Choices of this PRD that [ADR 0005](../adr/0005-command-and-discovery.md) also records or leaves open: the command validates `--timeout`, treats a symbolic link as "another file", lists known names for an unknown `--law`, and adds the `lexlegis-error` attribute.
7. A goroutine that ends the process between two tests cannot be started at a fixed point in a fixture. Only the unit test with given events covers that case.
