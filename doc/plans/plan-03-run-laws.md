# Plan 03: Run laws and find failures

**Status: Proposed.** Sequences the [execution PRD](../specs/spec-execution.md) (EX-1 to EX-12) with [ADR 0002](../adr/0002-public-api.md), [ADR 0003](../adr/0003-own-generation-and-shrinking.md) and [ADR 0004](../adr/0004-verification.md).

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Build order: see [plan 01](plan-01-foundation.md#build-order-of-the-set). Needs 02.1 for unit 0 and 02.2 for unit 2.

## Scope

**In scope:** generators and draws, action selection, the run loop, limits, rejections, error and panic classification, `C`, vacuity and `doc/guide/execution.md`.

**Out of scope:** hooks (plan 04), seed validation, repeat and shrinking (plan 05), full records, reports and the command (plan 06). No weights, custom generators, per law timeout, parallel runs, coverage or limit options.

## Assumptions this plan makes (flagged, not decided)

1. Root files: `run.go`, `search.go`, `check.go`, `classify.go`, `vacuity.go`. Draw code is in `internal/draw`.
2. One run function serves search, repeat, shrinking and replay (RS-7 and HK-3 need this). Design it that way now. Add no unused parameter for later plans.
3. The engine takes the environment lookup, the new seed source and the output as arguments. `Run` supplies the real ones.
4. One test helper, `fixture_test.go`, runs `go test -count=1` on a fixture in a child process with a seed and a report directory, and reads the records. Plans 02 to 05 and 07 reuse the idea. `dbtest/` is a separate module and has its own copy.
5. The PRD APV choices 1 to 13 are built as written.

## Unit 03.0: Trial (can change the design)

**Why first:** two points are untried and the design rests on them. It can run as soon as 02.1 exists.

- The reflect call adapter with method values and function literals.
- The same PCG output on Go 1.26 and 1.27.
- A skip and a `Fatal` of the outer `t` from the run goroutine.

**Tests:** throwaway trial code, not kept.

**Observability and rollback:** record each result in this plan. If a point fails, the PRD says to record the gap and change the ADR. Stop and ask the owner.

**Acceptance:** each point works on both versions, or the gap is recorded.

### Result (2026-12-05)

Every point works on go1.26.11 and go1.27.4 in Docker. No gap and no design change. The trial code was throwaway and is not part of this repository.

- Call adapter: `reflect.Value.Call` works with a method value and a function literal. A method value keeps the receiver that it had when the code took the value. A nil entry of a `[]any` list reaches an `any` parameter.
- PCG: `rand.NewPCG(seed, 0)` gave the same values on both versions for the seeds 0, 1 and 9223372036854775807. The trial compared the first three values and one value after a million more.
- Outer `t` from a child goroutine: `Skip` ended the goroutine with the returned flag false, no panic and `Skipped` true. `Fatal` did the same with `Failed` true. `runtime.Goexit` left both false. The test process continued.

## Unit 03.1: Generators

**Why here:** the run loop draws from them.

- `internal/draw`: unbiased mapping of `PCG.Uint64` to ranges, including the full `int` range. No `IntN` or `Shuffle` (ADR 0003).
- Special values with chance 1 in 5, string rules, shallow copy of a fixed list.

**Tests:** unit tests for bounds, special values and full range. A golden draw sequence for a fixed seed.

**Observability and rollback:** a golden test failure shows a changed sequence. A change needs a release note.

**Acceptance:** unit tests pass on both versions.

## Unit 03.2: Run loop and failures

**Why here:** unblocks 02.3 and all later plans.

- `Run`: limits (read once, in their own goroutine), search, fresh law, check after setup and each step.
- Each run in its own goroutine with a returned flag and `recover`. The classification table of EX-8. The `t.Failed()` read before and after each run body.
- Rejections with `errors.Is`, `errors.As` and `RejectAs`. Recover a panic in `Is`, `As`, `Unwrap` and `Error`.
- `C`, safe for concurrent use.
- Minimum read of `LEXLEGIS_SEED` (valid value or new seed). Plan 05 owns it later.
- Minimum record types in `internal/report` and the record write. Plan 06 owns them later.
- The `fixture_test.go` helper. The nested module `compattest/` with `testify` and `gotest.tools`, and its CI step.
- `doc/guide/execution.md` with the text of EX-6, EX-8 and EX-9, and the process death limit of PRD open item 1 (also the application goroutine limit of ADR 0004).
- Integration tests of EX-1 to EX-9.

**Tests:** the table below. Unit tests for error matching and message text. The EX-9 concurrency fixture runs with `go test -race`.

**Observability and rollback:** each failure message names its source (EX-7). Revert.

**Acceptance:** tests of EX-1 to EX-9 pass, except the deferred assertions.

## Unit 03.3: Vacuity and guide

**Why last:** needs counts from a complete search.

- Per action accepted, selected and available counts, and a verification count. Judge once after the last search run. Repeat and shrinking runs must not change the counts.
- Complete the guide (EX-12) and add it to the documentation index.

**Tests:** EX-10 to EX-12. If time is short, cut the EX-12 points that the PRD allows to cut.

**Observability and rollback:** the vacuous message names each action, its cause and the advice.

**Acceptance:** tests of EX-10 to EX-12 pass, except the deferred assertion.

## Result of units 03.1 to 03.3 (2026-12-05)

Built. The tests of EX-1 to EX-12 pass on Go 1.26 and 1.27, also with `-race`, except for the deferred assertions. The public API did not change.

- `BeforeRun` and `AfterRun` are not called until unit 04.1. A law that needs them must not be run before then. The guides say so.
- `LEXLEGIS_SEED` already rejects a bad value, so that a mistake cannot start an unrelated search. Unit 05.1 owns the code and its tests.
- The record holds the action name and `rejected` for each step. Inputs join in unit 06.1.
- The CI steps for `compattest/` are written. They have not run on a CI host.

## Deferred assertions

The hook assertions of unit 04.1 and the repeat and shrinking assertions of units 05.2 and 05.3 are added (2026-12-05). The exit code and JSON assertions of units 06.2 and 06.3 are also added.

| Assertion | Added in | Test file |
| --- | --- | --- |
| EX-4: hook order and hook assertions | 04.1 | `search_integration_test.go` |
| EX-5: no hook for a factory call that panics or exits | 04.1 | `limits_integration_test.go` |
| EX-5: no repeat after a factory panic or `Goexit` in a run | 05.2 | `limits_integration_test.go` |
| EX-5: no shrinking after the same | 05.3 | `limits_integration_test.go` |
| EX-8: the repeat of an outer test mark does not match, and the added text | 05.2 | `panics_integration_test.go` |
| EX-8: nothing is shrunk for that mark | 05.3 | `panics_integration_test.go` |
| EX-8: a repeat does not read `t.Failed()` for the run body | 05.2 | `panics_integration_test.go` |
| EX-8: a candidate does not read it | 05.3 | `panics_integration_test.go` |
| EX-8: exit codes 2 and 1 for an already failed test | 06.2 | `panics_integration_test.go` |
| EX-11: no repeat of a vacuous failure | 05.2 | `vacuous_checks_integration_test.go` |
| EX-11: no shrinking of a vacuous failure | 05.3 | `vacuous_checks_integration_test.go` |
| Exit code assertions of the five cases below | 06.2 | The files of the case table |
| JSON assertions of the five cases below | 06.3 | The files of the case table |

## Story and test file table

| Story | Integration test file | Built in | Complete after |
| --- | --- | --- | --- |
| EX-1 | `generators_integration_test.go` | 03.1, 03.2 | 03.2 |
| EX-2 | `special_values_integration_test.go` | 03.1, 03.2 | 03.2 |
| EX-3 | `sequence_integration_test.go` | 03.2 | 03.2 |
| EX-4 | `search_integration_test.go` | 03.2 | 04.1 |
| EX-5 | `limits_integration_test.go` | 03.2 | 05.3 |
| EX-6 | `rejections_integration_test.go` | 03.2 | 06.3 |
| EX-7 | `errors_integration_test.go` | 03.2 | 06.3 |
| EX-8 | `panics_integration_test.go` | 03.2 | 06.2 |
| EX-9 | `verification_integration_test.go`, `compattest/assertions_integration_test.go` | 03.2 | 03.2 |
| EX-10 | `vacuous_actions_integration_test.go` | 03.3 | 06.3 |
| EX-11 | `vacuous_checks_integration_test.go` | 03.3 | 06.3 |
| EX-12 | `search_bounds_integration_test.go` | 03.3 | 03.3 |

## Conformance cases owned

| Case | Story | Test file |
| --- | --- | --- |
| Check after rejection | EX-6 | `rejections_integration_test.go` |
| Unexpected error | EX-7 | `errors_integration_test.go` |
| Rejected action | EX-10 | `vacuous_actions_integration_test.go` |
| No verification | EX-11 | `vacuous_checks_integration_test.go` |
| Late verification | EX-11 | `vacuous_checks_integration_test.go` |

## Security review

Generated input reaches only developer code. Strings hold control characters and NUL, so a law can send them to a real system. The guide says to use disposable state. Application `Error`, `Is`, `As` and `Unwrap` methods can panic, so each call is recovered. A panic in an application goroutine, `os.Exit` or a timeout ends the process. This is a documented limit. A hanging action ends only at the `go test` timeout. Messages can hold secrets. Plan 06 escapes them and warns about them.

## Compatibility and rollout

No users yet. A later change of draws or chances changes what a seed gives, and the release notes must say so. The record format is internal and can change in plan 06.

## Open items for the owner

1. Is 500 runs of 20 actions fast enough with a real database? Not measured. Stays open.
2. The PRD APV choices wait for owner acceptance.
