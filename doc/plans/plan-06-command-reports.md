# Plan 06: Command and reports

**Status: Proposed.** Sequences RP-1 to RP-10 of the [reporting PRD](../specs/spec-reporting.md) with [ADR 0004](../adr/0004-verification.md) and [ADR 0005](../adr/0005-command-and-discovery.md). RP-11 and RP-12 are in [plan 09](plan-09-conformance-release.md).

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Build order: see [plan 01](plan-01-foundation.md#build-order-of-the-set). **Units 06.0 and 06.1 come before plans 04 and 05. Units 06.2 to 06.4 come after them.**

## Scope

**In scope:** records, failure block under `go test`, input encoding and escaping, `cmd/lexlegis`, exit codes, text and JSON reports, `--json`, `--law`, `--timeout`.

**Out of scope:** HTML, JUnit, JSON on standard output, colour, progress, history, other options and other package patterns. Guides and README (plan 09).

## Assumptions this plan makes (flagged, not decided)

1. `internal/report` holds record types, text formatting and escaping. It does not import the root package.
2. `cmd/lexlegis`: `main` calls `run(args, stdout, stderr, environ) int`. The exit code decision is a pure function over events and records.
3. Use the standard `flag`, `encoding/json`, `os/exec` and `os.CreateTemp`. No dependency.
4. `--timeout` is cut first if time is short.

## Unit 06.0: Trial (can change the design, can run early)

**Why first:** the record flow with `t.Attr` is not tried end to end. It needs no library code.

- A hand written test that writes record files and calls `t.Attr`. Run it for each row of the RP-3 table, including timeout and process exit.

**Tests:** throwaway.

**Observability and rollback:** record each case or the gap in this plan. A gap needs an ADR 0005 change before 06.2.

**Acceptance:** records link to events in each case, or the gap is recorded.

### Result of unit 06.0 (2026-12-05)

**Done. No gap was found, so ADR 0005 does not change.**

A throwaway module outside the repository held a stand-in for the record flow and one package for each case. It ran the `go test` line of ADR 0005 on go1.26.11 and go1.27.4, each with and without `-race`. The four outputs had the same events and records, apart from times, file names and the `OutputType` field of 1.27.

| Case | `go test` exit | What links the case |
| --- | --- | --- |
| Pass, failure, filtered, configuration error | 0, 1, 0, 1 | `attr` event on the test, final record |
| Two parallel subtests with a space in a name, two `Run` calls in one test | 1 | One `attr` event for each record, on the right test |
| Goroutine panic, `os.Exit(1)`, `log.Fatal`, timeout, two parallel laws at a timeout | 1 | `attr` event arrives before the process dies. Record stays `started` with the seed. No terminal test event, no end line |
| `os.Exit(0)` inside the law | 1 | As above, but the test has a `fail` event |
| SIGINT from `timeout` | 124 (from `timeout`) | `attr` event, record `started` |
| A later test calls `os.Exit(1)` after a failed law | 1 | The later test has no terminal event and the package has no end line |
| Skip inside the law | **0** | `skip` event, record `did not run` |
| A skipped test that is not a law | **0** | `skip` event |
| `TestMain` calls `os.Exit(0)` or returns without `m.Run` | **0** | No record, `pass` event, no pass line |
| Record cannot be created | 1 | `attr` event `lexlegis-error`, no `lexlegis` event |
| Record cannot be replaced | 1 | Both `attr` events |
| A failed test with no record | 1 | The failed test has no `attr` event |
| Build failure, missing `laws/` | 1 | `build-fail` event |
| An empty `laws/` directory | 1 | No event. A warning on standard error. No record |
| `laws/` with a package and no test file | **0** | Package `skip` event. No record |
| Output with no line break before and after the record calls | As without it | Events stay whole |

The bold exit codes show that the command cannot trust the exit code of `go test`. RP-3 already covers each of these cases.

Not tried, because they need the command: reading a record that is damaged, an interrupt of the command itself, an unknown `--law` name and duplicate names. A hook failure and the stop file give a `did not run` record, which has the same flow as the configuration error. The hooks themselves do not exist yet.

## Unit 06.1: Records and `go test` output (PRD unit 1)

**Why here:** reset and replay need records, `runs` and the failure block. It needs 03.2.

- Complete the minimum records of 03.2. Order of steps in "Records": file, `started`, `t.Attr`, filter, stop file check, seed, factory. The filter step stays empty until 06.4. Replace with a rename.
- Record errors: `t.Error` and `t.Attr("lexlegis-error", "record")`.
- Input encoding before the call with `SetEscapeHTML(false)`, held as `json.RawMessage`. One escape function for non printable runes.
- Failure block and pass line.

**Tests:** `report_integration_test.go` carries RP-1 and the parts of RP-6 that records and `go test` output can show. Unit tests in `internal/report` cover escaping and encoding. `cmd/lexlegis/input_test.go` starts in 06.3.

**Observability and rollback:** each record error names the cause and the law. Revert.

**Acceptance:** RP-1 tests and the RP-6 parts above pass, except the deferred criteria.

### Result of unit 06.1 (2026-12-05)

Built. The RP-1 tests and the RP-6 parts that records and `go test` output can show pass on Go 1.26 and 1.27, also with `-race`. The record of an invalid `LEXLEGIS_SEED`, deferred to unit 06.2, is already asserted. The stop file check exists. The failure block is in `internal/report`, so that the command can use it. The `compattest/` assertions now match the failure block of RP-5. The public API did not change.

## Unit 06.2: Command and exit codes (PRD unit 2, high risk)

**Why here:** needs 05.4, 04.2 and plan 02 unit 3.

- Parse all three options. Build the `go test` line of ADR 0005. Remove inherited report variables. Remove the temporary directory at the end.
- Read events and records. Every row of RP-3 and RP-4. Code 2 wins. Return 0 only if all selected records are `passed`.
- An interrupt gives 2.
- Accept a record file name from an event only if it is a plain file name in the report directory. Otherwise give code 2.
- Add the exit code assertions that other plans send here: EX-8 (`panics_integration_test.go`), the five behavior cases of plan 03, and Invalid seed (`cmd/lexlegis/seed_test.go`).

**Tests:** `cmd/lexlegis/wallet_test.go`, `didnotrun_test.go`, `duplicate_test.go`, `usage_test.go`. A unit table for the decision function with hand written events, and for the record file name check. The assertions of other plans listed above.

**Observability and rollback:** standard error names the cause of each code 2. Revert.

**Acceptance:** RP-2, RP-3, RP-4 and RP-10 tests pass, except the deferred criteria. The assertions of other plans listed above pass. The criteria deferred to unit 2 pass, also the RP-1 record of an invalid seed in `report_integration_test.go`.

## Unit 06.3: Text and JSON reports (PRD unit 3)

**Why here:** reports need the decision result.

- RP-5 text layout, RP-7 JSON shape with `omitzero`, RP-8 path rules. Remove an old report before any run. Write with a temporary file and a rename.
- Add the JSON assertions that other plans send here: the five behavior cases of plan 03, and no JSON file for Invalid seed.

**Tests:** `text_test.go`, `json_test.go`, `jsonpath_test.go`, `input_test.go`. The not writable directory test skips under root, so CI runs as a user that is not root.

**Observability and rollback:** the summary says `Incomplete` for code 2.

**Acceptance:** RP-5, RP-7 and RP-8 tests pass, criteria deferred to unit 3 pass, and the JSON assertions above pass.

## Unit 06.4: Selection with `--law` (PRD unit 4)

**Why last:** a wrong filter gives a false pass, so build it on tested reports.

- `LEXLEGIS_LAW` filter, `filtered` record, unknown name lists the known names.

**Tests:** `select_test.go`, and the RS-3 `--law` assertion of plan 05 in `replay_integration_test.go`.

**Observability and rollback:** the cause lists known names.

**Acceptance:** RP-9 tests pass, criteria deferred to unit 4 pass, and the RS-3 `--law` assertion passes.

## Result of units 06.2 to 06.4 (2026-12-05)

Built: `cmd/lexlegis` and the `--law` filter in `Run`. The tests of RP-2 to RP-10 pass on Go 1.26 and 1.27, also with `-race`. The deferred criteria below are added, also RP-2 of unit 09.1, because shrinking exists. The public API did not change.

Changes to this plan:

- The command lists the record files of its directory. It does not open a file that an event names, so no separate file name check exists. The unit table of the decision function holds names outside the directory.
- The exit code and JSON assertions of the behavior cases run the command with `--law`. Check after rejection has its own fixture, because another test of the old fixture fails when its law is filtered.
- `os.Exit(0)` in an action is a panic under `go test`, so the fixture for a dead process uses `os.Exit(1)`.
- `GOOS=windows go vet ./cmd/...` passes. No test ran on Windows.

## Deferred criteria

| Criterion | Added in | Test file |
| --- | --- | --- |
| RP-1: record of an invalid `LEXLEGIS_SEED` | 06.2 | `report_integration_test.go` |
| RP-2: the reason `check` of the faulty wallet (unit 06.2 writes no report, so it cannot see the reason) | 06.3 | `cmd/lexlegis/wallet_test.go` |
| RP-6: same encoding in text and JSON, order, escaping, standard error, hook control rune | 06.3 | `cmd/lexlegis/input_test.go` |
| RP-3: partial run shows failure and seed. No JSON for partial run and no laws. Hook failure content | 06.3 | `cmd/lexlegis/didnotrun_test.go` |
| RP-10: usage error keeps an old report | 06.3 | `cmd/lexlegis/usage_test.go` |
| RP-3 `--law` row and RP-4 duplicates with `--law` | 06.4 | `didnotrun_test.go`, `duplicate_test.go` |
| RP-2: last `withdraw` step and same steps on replay | 09.1 | `cmd/lexlegis/wallet_test.go` |

## Story and test file table

| Story | Integration test file | Built in | Complete after |
| --- | --- | --- | --- |
| RP-1 | `report_integration_test.go` | 06.1 | 06.2 |
| RP-2 | `cmd/lexlegis/wallet_test.go` | 06.2 | 09.1 |
| RP-3 | `cmd/lexlegis/didnotrun_test.go` | 06.2 | 06.4 |
| RP-4 | `cmd/lexlegis/duplicate_test.go` | 06.2 | 06.4 |
| RP-5 | `cmd/lexlegis/text_test.go` | 06.3 | 06.3 |
| RP-6 | `cmd/lexlegis/input_test.go` | 06.1, 06.3 | 06.3 |
| RP-7 | `cmd/lexlegis/json_test.go` | 06.3 | 06.3 |
| RP-8 | `cmd/lexlegis/jsonpath_test.go` | 06.3 | 06.3 |
| RP-9 | `cmd/lexlegis/select_test.go` | 06.4 | 06.4 |
| RP-10 | `cmd/lexlegis/usage_test.go` | 06.2 | 06.3 |

## Conformance cases owned

| Case | Story | Test file |
| --- | --- | --- |
| No laws | RP-3 | `cmd/lexlegis/didnotrun_test.go` |
| Partial run | RP-3 | `cmd/lexlegis/didnotrun_test.go` |
| Other file | RP-8 | `cmd/lexlegis/jsonpath_test.go` |
| Selected law | RP-9 | `cmd/lexlegis/select_test.go` |

The Wallet case is in plan 09.

## Security review

The command runs developer code with the trust of `go test`. `--law` goes to the child in an environment variable and `--timeout` as one argument after `time.ParseDuration`, with no shell. RP-8 removes only a regular file that is a lexlegis report, keeps links and other files, and writes atomically. Record file names come from `os.CreateTemp` and not from law names. The command reads only the record files that it lists in its own directory, and never opens a name from a test attribute. A passed test can imitate output or records, which is a documented limit. Text from laws is escaped. Relayed build and application output stays raw. Reports can hold secrets, and the report guide says so. Long values stay complete, so a huge input gives a huge report.

## Compatibility and rollout

New tool with no users. `spec` is `"0.1"`. The command and library come from one module version. Records are internal.

## Open items for the owner

1. The end line and pass line are not documented Go guarantees. A Go change gives code 2, which is safe.
2. `-p=1` runs packages one by one. The time cost is not measured.
