# Replay and shrinking PRD

Status: Draft · Owner: project owner · Last updated: 2026-12-05

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Phases 1 to 4 are built ([plan 05](../plans/plan-05-replay-shrink.md#result-of-units-051-to-054-2026-12-05)). The command criteria of RS-2 and the `--law` criterion of RS-3 are open. "APV" means "assumption pending validation". The decisions come from the [specification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#replay-and-shrinking), [ADR 0003](../adr/0003-own-generation-and-shrinking.md), [ADR 0004](../adr/0004-verification.md) and [ADR 0005](../adr/0005-command-and-discovery.md). ADRs 0002 to 0006 are accepted.

## Problem and goal

lexlegis selects actions and input at random. A Go developer who sees a law fail cannot debug it or prove a fix without the same sequence again. The first failing sequence can also hold many steps that do not matter.

Goal: every failure comes with a seed that repeats it, and with a shortened sequence that the library saw fail. Automated coding agents are secondary users (APV). They need a fixed way to supply a seed and a result that they can compare.

Success criteria:

- A second execution with the reported seed gives the same steps, as the [wallet case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/wallet.md) requires.
- The fixtures in RS-5 and RS-6 give the exact steps and values that those stories state.
- The library never reports a sequence that it did not see fail.

## Scope

| Topic | In or out | Document | Priority |
|---|---|---|---|
| Seed choice, `LEXLEGIS_SEED`, replay (RS-1 to RS-3) | In | This file | Must |
| Repeat of a failure (RS-4) | In | This file | Must |
| Shrinking of steps and values, the run limit (RS-5 to RS-8) | In | This file | Must |
| Conformance case "Invalid seed" (RS-2) | In | This file | Must |
| Law API, names, conditions, computed choices, declaration identity | Out | `spec-law-authoring.md` | |
| Draws, run loop, limits, rejections, failure classes, vacuity | Out | `spec-execution.md` | |
| Reset hooks and hook failures, also during shrinking | Out | `spec-reset.md` | |
| Printed seed, text report, JSON, `runs`, exit codes, command, wallet case | Out | `spec-reporting.md` | |
| Database reset | Out | `spec-database-adapter.md` | |
| Approval of changes to `laws/` | Out | `spec-law-protection.md` | |

All requirements are "must" because the specification requires them or [ADR 0003](../adr/0003-own-generation-and-shrinking.md) relies on them. This document also leaves out:

- Replay of a step list from a file or from JSON.
- A saved store of past failures, and the native Go fuzz corpus.
- A command option for the seed. The environment variable is the only input.
- A seed for each law.
- A setting that turns off or tunes shrinking.
- A guarantee of the shortest sequence.
- Replay between library versions or between libraries.

## Terms and public API

The [specification terms](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#terms) apply. This document adds:

| Term | Meaning |
|---|---|
| Execution | One test of one law: the search runs and, after a failure, the repeat and shrinking |
| Replay | A new execution with a seed that the developer supplies |
| Original steps | The steps of the first search run that failed |
| Repeat | One run of the original steps, before shrinking |
| Candidate | A changed list of recorded steps that shrinking runs |
| Same failure | The same reason (`check` or `error`) and, for `error`, the same error type. Messages can differ. A failure from a mark on the outer test ([EX-8](spec-execution.md#ex-8-survive-panics-and-exits)) never matches, also not another mark |
| Error type | The dynamic types of the error and of every error that it wraps ([ADR 0003](../adr/0003-own-generation-and-shrinking.md#shrinking)) |

APV details of the error type: the library follows both `Unwrap() error` and `Unwrap() []error`, depth first. For a panic it uses the dynamic type of the panic value, and a panic never equals a returned error. A `runtime.Goexit` without a failure of `C` is its own type. The walk calls application code. It recovers a panic of `Unwrap`, stops there and adds the fixed entry `Unwrap panicked` to the type. It visits at most 100 errors, so a cycle ends. Neither case stops the test process.

This feature adds no Go identifier to the public API. The only public name is the environment variable `LEXLEGIS_SEED`:

```sh
LEXLEGIS_SEED=48213 go tool lexlegis --law=balance_never_negative
```

With plain `go test`, add `-count=1`:

```sh
LEXLEGIS_SEED=48213 go test -count=1 -run 'TestBalanceNeverNegativeLaw$' ./laws/...
```

## Requirements

### RS-1 Get a seed for every execution

As a Go developer, I want each law execution to have a seed, so that I can repeat any result that I see.

- Given `LEXLEGIS_SEED` is not set, when a law runs, then the library takes a new seed for that law from `rand.Int64()` of `math/rand/v2`.
- Given a fixture that records the seeds of several separate executions without the variable, when they finish, then the seeds are not all equal.
- Given a law passes or fails with any reason, when it ends, then its record holds the seed.
- Given a seed from a record, when the developer sets it as `LEXLEGIS_SEED`, then the library accepts it unchanged.

`spec-reporting.md` defines where the seed appears, also for a process that dies.

### RS-2 Reject a bad seed

As a Go developer, I want a clear error for a bad seed, so that I do not believe that I replayed a failure when I did not.

A valid value holds ASCII digits only and is from 0 to 9223372036854775807. Leading zeros are valid (APV). The library reads the variable with a lookup function of the `os.LookupEnv` form, so a variable that is set and empty differs from one that is not set.

`Run` reads it after the `--law` filter and the stop file check, and before it calls the factory, in the order of [`spec-reporting.md`](spec-reporting.md#records). A law that is not selected does not check it. A bad value therefore wins over each error that needs the factory. The record is `did not run`, with the message as its cause and no seed.

- Given `LEXLEGIS_SEED` is `0` or `9223372036854775807`, when a law runs, then the library uses that seed.
- Given the value is empty, `-1`, `+5`, `-0`, `1.5`, `0x10`, `1_000`, has a space, or is `9223372036854775808`, when a law starts, then it is a configuration error. The message names `LEXLEGIS_SEED` and the accepted form.
- Given a bad value, when several laws run, then each law has this error. No law runs `Given` or a hook, and no law is shown as passed.
- Given the [behavior case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md) "Invalid seed" (`-1`), when the command runs, then it exits with 2 and writes no JSON file.

Under plain `go test` the error is a failed test. The command alone gives exit code 2.

### RS-3 Replay a failure

As a Go developer, I want to supply a seed, so that I see the same failure while I debug it.

Replay is a complete execution: the same search runs in the same order, then the same repeat and shrinking. The result stays the same only while these stay the same: the seed, the law and application code, the lexlegis version, `Runs`, `MaxActions` and the starting state of each run.

- Given a failed law and its seed, when the developer replays it twice, then both results have the same reason, steps and `runs`.
- Given the seed of a law that failed as `vacuous`, when it is replayed, then it fails as `vacuous` again.
- Given `LEXLEGIS_SEED` is set, when several laws run, then each uses that value in its own random stream.
- Given the same seed, when `-run`, `--law`, `-shuffle`, `t.Parallel` or another law order is used, then each law has the same sequences as before. Laws that share stored state are excluded from this promise.
- Given a fixed seed and a fixture law, when it runs, then it gives the fixed sequence that the test holds. A change of this sequence needs a release note.
- Given the developer fixed the fault, when they replay the seed, then the library tests the corrected code. The sequences can differ from before.

Go points that the replay guide (`doc/guide/replay.md`) must state:

- A choice function must return a stable order. A function that reads a map must sort the keys.
- Application randomness, the clock and goroutine order can break replay.
- A developer who leaves `LEXLEGIS_SEED` set tests the same sequences each time.
- Plain `go test` needs `-count=1`, or it can print a cached result.

### RS-4 Repeat the failure first

As a Go developer, I want to know when a failure does not repeat, so that I look for hidden state or randomness.

- Given a run fails with `check` or `error`, when the search stops, then the library runs the original steps once. It does this also when there are zero steps.
- Given the repeat gives the same failure, when there are steps, then shrinking starts.
- Given the repeat gives the same failure and no candidate is accepted, when the execution ends, then the reason, the message (with its error text) and the steps all come from the repeat run, not from the search run.
- Given the repeat passes or gives another failure, when the execution ends, then the law still fails and the library does not shrink. The reason, the message and the steps all come from the original search run. The message ends with the added text "the failure did not repeat, so these are the original steps".
- Given a fixture law that fails only the first time, when it runs, then it is never shown as passed.
- Given a `vacuous` failure or a configuration error, when the execution ends, then there is no repeat and no shrinking.

A repeat follows the candidate rules in RS-7, also the rule on conditions and choice lists. So a failure that the search raised while it selected a step, with source `condition "<action>"` or `choice "<action>"`, repeats in the same place. If it skips a step and still gives the same failure, the library reports only the steps that ran (APV). A failure that happens only sometimes can pass one repeat. The library then reports a sequence that it did see fail.

### RS-5 Remove steps that do not matter

As a Go developer, I want a short failing sequence, so that I read only what leads to the failure.

- Given a run fails and the repeat matches, when shrinking ends, then the reported sequence is not longer than the original and the library saw it give the same failure.
- Given a law that fails after any one call of `break`, among harmless actions, when it runs, then the reported sequence is exactly one `break`.
- Given a law that fails only after `open` and then `break`, when it runs, then the reported sequence is exactly those two steps.
- Given a candidate fails with another reason or error type, also a panic in place of a returned error, when shrinking compares it, then it rejects the candidate.
- Given the law fails with zero steps, when it runs, then the reported steps are empty and no candidate runs.
- Given shrinking accepted one or more candidates, when the execution ends, then the reason, the message (with its error text) and the steps all come from the last accepted candidate run. For example, a law that fails when `add(n)` has `n >= 10` and puts `n` in its message reports the message with 10 next to the step `add(10)`.

The passes and their order are in [ADR 0003](../adr/0003-own-generation-and-shrinking.md#shrinking). They use no random numbers. The result does not have to be the shortest possible one.

APV, block removal (the first pass):

- Let `n` be the number of steps when the pass starts. The block sizes are `n`, then `n/2`, then each next half (integer division), down to 1.
- For one size `k`, the pass starts at index 0 and removes the block of `k` steps that starts there. The last block can be shorter.
- If the candidate is accepted, the pass tries the same index again in the shorter list. If not, the index moves forward by `k`.
- The pass ends all block sizes before the value pass starts.
- A later round computes `n` again from the current steps.

### RS-6 Make input values smaller

As a Go developer, I want small input values that still fail, so that I see the boundary that my code gets wrong.

| Generator | Smaller |
|---|---|
| `gen.Int` | Nearer to the target and on the same side of it. The target is zero, or the bound closest to zero if the range excludes zero |
| `gen.Bool` | `false` |
| `gen.String` | Fewer characters |
| `gen.Choice` | An earlier position in the list |

- Given a law that fails when `add(n)` has `n >= 10`, with `gen.Int(0, 1000)`, when it runs, then the reported input is 10.
- Given a law that fails when `add(n)` has `n <= -10`, with `gen.Int(-1000, -5)`, when it runs, then the reported input is -10.
- Given an action with a boolean, a string and a fixed choice that fails for every input, when it runs, then the report shows `false`, the empty string and the first choice.
- Given a law that fails when `pair(a, b)` has `a-b == 5`, with `gen.Int(0, 100)` for both, when it runs, then the reported input is 5 and 0. One value alone cannot move, so the library must lower both together.
- Given an integer range as wide as `int`, when shrinking runs, then no step overflows and every value is in the range.

- Given a law that fails when `add(n)` has `n >= 5` or `n <= -5`, with `gen.Int(-100, 100)`, when the original value is negative, then the reported input is -5. When it is positive, the reported input is 5.

APV: a candidate is smaller if it has fewer steps, or the same number of steps and its first changed value is smaller. "Smaller" for one value is the meaning in the table. A change from -5 to 5, or from 5 to -5, does not count as smaller. The value pass never tries it.

APV, the value pass (the second pass):

- The pass visits one value at a time: the steps from first to last, and in each step the inputs in declared order.
- Each candidate differs from the current steps in this one value only.
- `gen.Int`: if the value is the target, the pass does nothing. If not, it tries the target first. If that is rejected, it bisects the distance from the target, on the side of the current value. `lo` is the distance 0 (rejected) and `hi` is the current distance. While `hi - lo > 1`, it tries the distance `mid = lo + (hi-lo)/2`. If accepted, `hi = mid`. If not, `lo = mid`. The distances are `uint64`.
- `gen.Bool`: if the value is `true`, it tries `false`.
- `gen.String`: if the string is not empty, it tries the empty string first. If that is rejected, it removes blocks of runes. With `n` runes at the start, the block sizes are `n/2`, then each next half, down to 1. Each size follows the index rules of block removal. Runes that remain do not change.
- `gen.Choice`: the value is the recorded position. It follows the `gen.Int` rule with the target position 0.
- If an accepted candidate has fewer steps than before (a step was skipped or did not run), the pass stops its work on this value. It starts again at the same step index and input index of the new list, if they exist. If they do not, it moves to the next value that exists.
- Bisection finds a boundary that the library saw fail. If failures are not one unbroken range of values, it may not be the smallest failing value.

For example, a law that fails when `n >= 10`, with `gen.Int(0, 1000)` and a current value of 700, tries 0, 350, 175, 87, 43, 21, 10, 5, 7, 8 and 9, and keeps 10.

APV, "lower two integers" (the third pass):

- The pass lists every `gen.Int` input of all steps, in step order and then in declared input order. Choice positions are not part of this list.
- Every two entries of the list are a pair, from the same step or from different steps. The pass tries pairs in the order (1,2), (1,3) and so on, then (2,3).
- Both values move by the same amount `d` in the same direction. The direction is the one that makes the first (earlier) value smaller. If the first value cannot become smaller, the pass skips the pair.
- The first `d` is the largest amount that does not move the first value past its smallest value and keeps the second in its range. If `d` is 0, the pass skips the pair.
- If the candidate is rejected, `d` is halved (integer division). The pair ends when `d` is 0. If it is accepted, the pass computes `d` again for the same pair from the new values.
- If an accepted candidate has fewer steps than before (a step was skipped or did not run), the pass builds the list again from the new steps and starts again at the pair (1,2).
- The distance arithmetic uses `uint64`, so a range as wide as `int` does not overflow.

### RS-7 Run each candidate as a valid run

As a Go developer, I want every shortened sequence to be one that my law allows, so that I do not chase an impossible failure.

A recorded choice is a position in the list. Each candidate computes conditions and choice lists again, so IDs that differ between runs still work.

A repeat and each candidate evaluate conditions and choice lists exactly as a search step does: every condition, in declared order, then the choice lists of each action whose condition is true. This covers all actions, not only the recorded one. It happens once after the setup and once after each step that ran. So it also happens after the last recorded step, and when there are zero steps. As in the search, there is no evaluation after `MaxActions` steps. A skipped step does not change the state, so it causes no new evaluation. A panic here ends the run with reason `error`, and the result holds the steps that ran.

- Given a candidate without the step that created a value, when a later step finds no entry at its position, then the library skips that step and does not report it.
- Given a candidate step whose condition is false, when the candidate runs, then the library does not call the action and does not report it.
- Given an application with random IDs, when the library shrinks or replays, then each call receives an ID from that run, and the positions and results match.
- Given any repeat or candidate, when it runs, then it uses the same run function as a search run: a new law from the factory, both hooks, `Given`, and checks after the setup and each step.
- Given a candidate fails before its last step, when it ends, then the candidate result holds only the steps that ran.
- Given a hook failure or a configuration error during the repeat or shrinking, when it happens, then no further candidate runs. A configuration error keeps the best failure so far, as a hook failure does (APV). `spec-reset.md` and `spec-execution.md` define the result.
- Given the code of the law skips the outer test inside a repeat or a candidate, outside a hook, when it happens, then no further candidate runs and the law did not run ([ADR 0004](../adr/0004-verification.md#errors-panics-and-exits)). It is not shown as passed or failed. APV: the text output keeps the best failure so far and its seed. A skip inside a hook is a hook failure.
- Given a law with the actions `arm` and `probe`, where the condition of `probe` is false until `arm` ran and then panics, when it runs, then it fails with reason `error`, the message names `condition "probe"`, the steps are one `arm`, the failure repeats, and `runs` is 3 (search, repeat and the empty candidate, which passes).
- Given a law whose condition panics after the setup, when it runs, then it fails with reason `error`, the steps are empty, the failure repeats and `runs` is 2. The same applies to a computed choice function that panics.

### RS-8 Limit the work of shrinking

As a Go developer, I want a limit on shrinking runs, so that shrinking ends even with a slow application.

- Given any failure, when the law is shrunk, then the library starts at most 1000 candidate runs after the repeat.
- Given a long sequence that reaches the limit, when shrinking stops, then the library reports the smallest sequence that it saw give the same failure, with the reason and message of the run that gave it.
- Given a full round of all passes changes nothing, when the round ends, then shrinking stops.
- Given a candidate that is identical to one that already ran, when a pass makes it again, then the library does not run it again and treats it as rejected.

The limit is fixed, with no setting. It counts runs and not time, so replay gives the same result.

## Non-functional requirements

- Performance: no time target. Nothing is measured. Each repeat and candidate runs setup and hooks, and RS-8 bounds only the count. The `go test` timeout (default 10 minutes) also covers shrinking.
- Reliability: the same inputs give the same result (RS-3). Reported steps are observed steps (RS-4, RS-5).
- Security: `LEXLEGIS_SEED` is the only outside input of this feature, and RS-2 validates it. The seed is not a secret and the random source is not for cryptography. Shrinking calls the application many times after a fault, so effects that a reset cannot undo happen again.
- Privacy: this feature stores nothing. `spec-reporting.md` covers printed input values.
- Boundaries ([architecture rules](../rules/architecture.md)): standard library only. The environment lookup and the source of new seeds are arguments of the engine. Seed parsing and the shrinker have no input or output, so unit tests can run them alone.
- Observability: the seed, the message of RS-4 and the report.
- Rollout: a new module with no users to migrate. A later change of draws, passes or chances changes what a seed gives, and the release notes must say so.

## UX

The interface is one environment variable and plain text from `go test` or `go tool lexlegis`. There is no graphical interface, so responsive layout and visual accessibility do not apply.

Flow: a law fails. The developer reads the short sequence, sets the seed to debug it, fixes the code, runs with the seed, then removes the variable. The first run of a law needs no setup. Error states are a bad seed (RS-2) and a failure that does not repeat (RS-4). Shrinking shows no progress (APV: this is acceptable for version 0.1).

## Stakeholders and acceptance

The project owner is author, engineer and the only sign-off. Acceptance: every story has a passing integration test, and `doc/guide/replay.md` states the points in RS-3 and the shrinking rules.

## Phases

| Phase | Stories | Depends on | Risk | Done when |
|---|---|---|---|---|
| 1. Seed and replay | RS-1 to RS-3 | Run loop from `spec-execution.md`, hooks from `spec-reset.md`, phase 1 "Records and `go test` output" of `spec-reporting.md` | Medium. PCG output across Go releases is not checked | Tests for RS-1 to RS-3 pass for search runs |
| 2. Repeat and step record | RS-4 and RS-7, in part (list below) | Phase 1, computed choices and conditions from `spec-law-authoring.md` | Medium | The phase 2 criteria below pass |
| 3. Shrinking | RS-5, RS-6, the rest of RS-4 and RS-7 | Phase 2 | High. The trial prototype had no conditions and no computed choices | The phase 3 criteria below pass, and the RS-3 test of two equal replays passes for a law that shrinks |
| 4. Limit and guide | RS-8, and `doc/guide/replay.md` | Phase 3 | Low | Tests for RS-8 pass. The guide states the points of RS-3 and the shrinking rules, and `replay_integration_test.go` checks its text |

Criteria of the split stories:

| Story | Phase 2 | Phase 3 |
|---|---|---|
| RS-4 | Repeat runs once, also with zero steps. No candidate accepted: result from the repeat run (a zero step law shows this). No match: result from the search run, with the added text. Fails only the first time. No repeat for `vacuous` or a configuration error | Shrinking starts after a matching repeat with steps |
| RS-7 | Condition false in a repeat. A repeat uses the search run function. A repeat holds only the steps that ran. Hook failure, configuration error or outer test skip in a repeat. Condition or choice function that panics, after one step and with zero steps (`runs` is checked in phase 3 for the one step case). The position skip rule as a unit test | `runs` 3 for the panic after `arm`. Outer test skip in a candidate. Creator step removed. Random IDs in shrinking and replay. Candidates use the search run function and hold only the steps that ran. Hook failure or configuration error in a candidate |

The report records come from phase 1 of `spec-reporting.md`: the types in `internal/report` and the record write in `Run` ([ADR 0005](../adr/0005-command-and-discovery.md#records)). That phase needs the run loop, which needs the reading of `LEXLEGIS_SEED`. `spec-execution.md` allows that small part to be built first. These are phase dependencies, not a cycle between documents.

The command arrives with a later phase of `spec-reporting.md`, after phase 4 of this file. Then the "Invalid seed" test gains its exit code and JSON assertions. The `--law` part of the RS-3 order criterion joins its test after unit 4 of `spec-reporting.md`, which builds the filter. This is a phase dependency, not a cycle. The wallet case belongs to `spec-reporting.md`.

## Testing and traceability

The Given, When, Then criteria above are the scenarios. Each story has an integration test that runs real laws through `go test` ([testing rules](../rules/testing.md)). Tests read status, reason, message, seed, `runs` and steps from the report records. To get them, a test starts `go test` with `LEXLEGIS_REPORT_DIR` set to a new `t.TempDir()`, removes an inherited `LEXLEGIS_LAW`, and reads the record files with the types of `internal/report`. Fixtures are under `testdata/<case>/laws/` (APV: `go test` from a path inside `testdata` is not tried). All tests set `LEXLEGIS_SEED`, except the unset-seed test of RS-1. That test removes an inherited `LEXLEGIS_SEED` from the environment of the child process. Replay tests start separate `go test -count=1` processes.

| Story | Integration test file | Key scenarios | Unit tests |
|---|---|---|---|
| RS-1 | `seed_integration_test.go` | Seeds differ without the variable, seed on pass and fail, reported seed accepted | None |
| RS-2 | `seed_integration_test.go`, later `cmd/lexlegis/seed_test.go` | Bounds, bad values, no `Given` or hook, case "Invalid seed" | Seed parsing table |
| RS-3 | `replay_integration_test.go` | Same result twice, vacuous, filter and order, fixed sequence, fixed fault, guide text (phase 4) | Draw sequence for a fixed seed |
| RS-4 | `repeat_integration_test.go` | Fails once only, zero steps, no repeat for vacuous, message from the repeat run or the search run | Same failure and error type table, with a panicking `Unwrap`, an `Unwrap` cycle and a mark on the outer test |
| RS-5 | `shrink_integration_test.go` | One step, two ordered steps, other failure, panic against error, message matches the shrunk steps | Block sizes and order |
| RS-6 | `shrink_integration_test.go` | Positive and negative bound, boolean, string, choice, pair, wide range, sign kept | Value order (candidates for each generator with a fake run function, also the 700 example), accepted candidate with fewer steps in the value pass and in the pair pass, pair order and amounts |
| RS-7 | `shrink_integration_test.go` | Creator removed, condition false, random IDs, hooks counted, hook fails, condition panics after step 1 and with zero steps, choice function panics, outer test skip in a repeat and in a candidate | Skip rules, points of evaluation |
| RS-8 | `shrink_integration_test.go` | The limit fixture below reports `runs` 1002 and all 1500 steps with their original values | Limit and identical candidates with a fake run function |

The limit fixture of RS-8 has one action `tick(n)` with `gen.Int(0, math.MaxInt)`. `Given` sets a call count to zero. The check fails when the count is 1500. `Runs` is 1 and `MaxActions` is 1500. The values of the steps differ, so removed blocks give distinct candidates. Every shorter list passes, so no candidate is accepted. With the block sizes of RS-5, the sizes 1500 down to 5 give 569 candidates and size 2 gives 750 more, 1319 in total. This is arithmetic, not a run, and it assumes that no two candidates are equal. A margin of 319 covers the few equal ones that the special values can cause. So the limit stops the block pass, before the value pass can change a value. `runs` is 1 search run, 1 repeat and 1000 candidates. An action with no input does not work here, because all removals of one size give the same candidate.

## Assumptions and open questions

Decided by the specification: the variable name and range, the same sequence for the same seed, code and version, one repeat before shrinking, the same reason and error type, and at most 1000 runs after the repeat.

Settled here from best practice, all APV:

1. Leading zeros in the seed are valid. `strconv.ParseUint(s, 10, 63)` gives the rule of RS-2. A check on 2026-12-04 in `golang:1.26` confirmed it for empty, signs, spaces, `_`, `0x`, a non-ASCII digit and both bounds.
2. The details of the error type in "Terms and public API".
3. The meaning of "smaller" (a value never changes sign in the value pass), the block sizes and order in RS-5, and in RS-6 the value pass (order, target, bisection, strings, choices) and the pairs, order and amounts of "lower two integers".
4. A repeat that skips a step but gives the same failure counts as a match.
5. A string only becomes shorter. Its characters do not become simpler.

To check:

6. The fixed sequence tests pass on Go 1.26 and 1.27. A later Go release can still change PCG output.
7. Not an assumption any more: the shrinker works with conditions and computed choices (`shrink_integration_test.go`, `repeat_integration_test.go`).
8. The special-value chance and the limit of 1000 have no measurement.
9. Not an assumption any more: the fixtures of RS-6 and RS-8 give the stated results.
10. Not an assumption any more: the module path `github.com/quodlex/lexlegis-go` and Go 1.26 as the minimum.

This feature needs no change to the specification. `spec-reporting.md` holds the documented limit for a process that dies, which also affects shrinking.
