# Execution PRD

Status: Draft · Owner: project owner · Last updated: 2026-12-04

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Checked against specification 0.1 on 2026-12-04. Units 0 to 3 were built on 2026-12-05. The deferred assertions below are open, except those of reset and of replay and shrinking. "APV" means "assumption pending validation".

## Problem and goal

A Go developer who [declares a law](spec-law-authoring.md) does not choose the calls. Without a search, the developer tests only the orders and values that they thought of. The library must choose the calls, give them input that reaches edge cases, check the rules between them, and say when it tested nothing.

Goal: a developer runs a law with no tuning, and the library searches many call sequences for a failure. The developer can trade search size against time. Coding agents are secondary users. They need limits that they can read in code and failure messages that say what to fix.

A passed law means only that the library [found no failure](https://github.com/quodlex/lexlegis-spec/blob/main/doc/adr/0002-search-for-counterexamples-not-proof.md).

Success criteria:

- The five behavior cases of this document give their expected results.
- A law with an action that no run accepts does not pass. A law whose checks verify nothing does not pass.

## Scope

### In and out

| Topic | In this document | Where else | Priority |
|---|---|---|---|
| Generators and their values | Yes | | Must |
| Action selection, run loop, check timing, fresh setup | Yes | | Must |
| Limits `Runs` and `MaxActions`, limit below 1 | Yes | | Must |
| Rejections, unexpected errors, panics, exits | Yes | | Must |
| What a verification is, vacuous laws | Yes | | Must |
| Guide text that defines a verification (EX-9, Specification Execution 7) | Yes | | Must |
| Guide text on `errors.Join` rejections (EX-6) and on the outer `*testing.T` (EX-8) | Yes | | Must |
| Other guide points on the bounds of the search (EX-12) | Yes | | Could |
| Law declaration, names, conditions, computed choice lists, empty computed lists, declaration identity, form of configuration errors | No | [`spec-law-authoring.md`](spec-law-authoring.md) | |
| `BeforeRun`, `AfterRun`, hook failures, reset | No | [`spec-reset.md`](spec-reset.md) | |
| Seed variable, determinism, repeat, shrinking | No | [`spec-replay-shrinking.md`](spec-replay-shrinking.md) | |
| Report, JSON, exit codes, command, wallet case, duplicate law names | No | [`spec-reporting.md`](spec-reporting.md) | |
| Database adapter | No | [`spec-database-adapter.md`](spec-database-adapter.md) | |
| Approval of changes to `laws/` | No | [`spec-law-protection.md`](spec-law-protection.md) | |
| Concurrent actions, solvers, mutation testing, shared engine | No | [Outside version 0.1](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#outside-version-01) | |

Version 0.1 also has none of these:

- Action weights or a promised frequency.
- Custom generators or generator parameters.
- A timeout for each law, or parallel runs inside a law.
- Coverage statistics or stack traces in reports.
- Limits from the command line or the environment.

If time is short, cut EX-12 first. The guide criteria of EX-6, EX-8 and EX-9 are not part of the cut.

## Terms and public API

The [specification terms](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#terms) apply. This document adds these terms.

| Term | Meaning |
|---|---|
| Step | One selected action call in a run |
| Accepted | The action call returned no error and did not panic or exit |
| Rejected | The action call returned an error that the law declares as a rejection |
| Available | The condition of the action is true and each of its choice lists has an entry |
| Special value | An integer bound, or zero if the range contains it |
| Verification | A call of `c.Verify`, `c.Errorf`, `c.Fail` or `c.FailNow` |

The signatures are in [ADR 0002](../adr/0002-public-api.md). The value and draw rules are in [ADR 0003](../adr/0003-own-generation-and-shrinking.md). The verification and classification rules are in [ADR 0004](../adr/0004-verification.md). All three are accepted.

This document covers `gen.Int`, `gen.Bool`, `gen.String`, `gen.Choice`, `lexlegis.RejectAs`, `lexlegis.C`, and the optional methods `Rejections() []error`, `Runs() int` and `MaxActions() int`.

```go
func (l *TransferLaw) Runs() int       { return 200 }
func (l *TransferLaw) MaxActions() int { return 10 }

func (l *TransferLaw) Rejections() []error {
	return []error{bank.ErrInsufficientFunds, lexlegis.RejectAs[*bank.ValidationError]()}
}

func (l *TransferLaw) Check(c *lexlegis.C) {
	c.Verify(assert.Equal(c, 100, l.bank.Total()), "money is neither made nor lost")
}
```

## Requirements

The specification sections [Execution](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#execution) and [Input generation](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#input-generation) hold the rules. The stories add the Go behavior. Behavior that neither the specification nor an accepted ADR fixes is APV.

"Run" means a run of the search. A "configuration error" has the form that [`spec-law-authoring.md`](spec-law-authoring.md) defines, and the law is never passed.

### EX-1 Generate input

As a developer, I want input of the declared type and range, so that my action gets only values that I asked for.

- Given `gen.Int(min, max)`, when a law runs, then each value is an `int` from `min` to `max`, both included.
- Given `min` equals `max`, when a law runs, then each value is that number.
- Given the range `math.MinInt` to `math.MaxInt`, when a law runs, then generation does not panic and gives negative and positive values.
- Given `gen.Bool()`, a fixed seed and default limits, when a law runs, then the action gets `false` and `true`.
- Given `gen.String()`, when a law runs, then each value is valid UTF-8 of 0 to 32 characters (runes).
- Given `gen.String()`, a fixed seed and default limits, then the values include the empty string, printable ASCII, a character outside ASCII and a control character.
- Given `gen.Choice` with a slice `[]T`, also of a named slice type, when a law runs, then each value is an element of the slice. A pointer element is the same pointer.
- Given the developer changes the slice after the call of `gen.Choice`, then the generator still holds the entries from the time of the call. A copy is shallow.
- Given an action with several inputs, when it is selected, then the library draws each input from its own generator, in declared order, again for each step.
Three wrong generator declarations are configuration errors: `min` above `max`, an empty or nil fixed list, and an argument of `gen.Choice` that is not a slice or a `func() []T`. [LA-2](spec-law-authoring.md#la-2-declare-actions-and-inputs) owns their criteria and tests. As for every declaration, when the law runs, the library finds them after `Given` and before the first `Check`. `BeforeRun` and `Given` of that run have run. No check and no action runs.

[`spec-law-authoring.md`](spec-law-authoring.md) also covers `gen.Choice` with a function.

### EX-2 Try special values often

As a developer, I want bounds and zero to appear often, so that edge faults show without cases that I write by hand.

- Given `gen.Int(-1000000, 1000000)`, a fixed seed and default limits, when a law runs, then the action gets `-1000000`, `0`, `1000000` and also other values.
- Given a range without zero, when a law runs, then zero does not appear and both bounds do.
- Given a range where zero is a bound, then zero counts once in the set of special values.

The chance of a draw from the special values is 1 in 5 (ADR 0003). It is a design choice that no measurement supports. The guide does not promise a rate.

### EX-3 Build sequences from available actions

As a developer, I want the library to choose the calls, so that it tries orders that I missed.

- Given two actions that are always available, a fixed seed and default limits, when a law runs, then both orders occur. One action also occurs twice in a row.
- Given a step, when the library selects an action, then it selects one available action with equal chance, and then draws its inputs.
- Given an action that is not available at a step, then the library does not call it at that step.
- Given no action is available, after the setup or after a step, then the run ends. This is not a failure, and the next run starts.

### EX-4 Search many fresh runs and check after each call

As a developer, I want a default search with checks between calls, so that my first law does useful work and finds a rule that breaks for one moment.

- Given default limits and an action that is always available, when the law passes, then the search had 500 runs of 20 steps.
- Given each run, then the library calls the factory, `Given`, `Actions`, `Check`, then up to `MaxActions` times: select, draw, call, `Check`.
- Given a law with hooks, then `BeforeRun` comes after the factory and before `Given`, and `AfterRun` comes last. [`spec-reset.md`](spec-reset.md) covers the two hooks. This criterion is tested when reset is built (see Phases).
- Given each run, then it uses a new law value from the factory, and `Actions` is called after `Given`. State of an earlier law value is not visible.
- Given a run of three steps that does not fail, then `Check` runs four times, each time with a new `*lexlegis.C`.
- Given a check fails after the setup, then the law fails with reason `check` and no steps, and no action runs.
- Given a rule breaks after step 2 and a later step can repair it, then the law fails at step 2.
- Given a run fails, then the search starts no further run and takes no further step.
- Given two laws in one package and the first fails, then the second still runs.

A run takes `MaxActions` steps unless it fails or no action is available. This is APV: the specification says "at most".

The library cannot reset package variables, singletons or stored data. The developer does this with hooks.

### EX-5 Change the limits

As a developer, I want to change the limits of a law, so that I can trade search size for time.

- Given an action that is always available, `Runs` 3 and `MaxActions` 2, when the law passes, then the search had 3 runs of 2 steps.
- Given an embedded base struct that has `Runs`, when the law has no own `Runs`, then it uses the value of the base.
- Given `Runs` or `MaxActions` returns less than 1, when the law starts, then it is a configuration error that names the law, the method and the expected form. No run starts.
- Given `Runs` or `MaxActions` depends on a field that `Given` sets, then the field has no effect. The library reads both limits once, from the extra law value before the first run.
- Given the factory, `Runs` or `MaxActions` panics or calls `runtime.Goexit` before the first run, then it is a configuration error (APV). The message names the law, or its Go type, and the method. No run starts, and the test process continues. The library makes these calls in their own goroutine, as it does for a run.
- Given the factory panics or calls `runtime.Goexit` in the call for a run, then it is also a configuration error (APV), as [LA-1](spec-law-authoring.md#la-1-declare-and-run-a-law) says for every call. No hook runs for that call, and no repeat or shrinking follows.
- Given one of these calls skips the outer test, then the law did not run. This is best-effort handling of unsupported use (EX-8).

There is no upper limit.

### EX-6 Declare rejections

As a developer, I want to name the errors that are correct behavior, so that the search continues past them and still checks my rules.

- Given an action returns an error that matches an entry of `Rejections` with `errors.Is`, also a wrapped error, then the step is rejected, the run continues, and `Check` runs.
- Given an entry `lexlegis.RejectAs[*MyError]()` and an action returns an error that `errors.As` matches to `*MyError`, then the step is rejected.
- Given a rejected step, then it counts toward `MaxActions`.
- Given a law without `Rejections`, then no error is a rejection.
- Given a nil entry, then it is a configuration error.
- Given `RejectAs[E]()` where `E` is an interface type that every `error` satisfies, such as `error`, `interface{ error }` or `interface{ Error() string }`, then it is a configuration error (APV), because it would accept every error. An interface with a further method, such as `net.Error`, is valid.
- Given an `Is`, `As` or `Unwrap` method of the application panics while the library matches an action error, then the law fails with reason `error` and the message `action "<action>": panic: <value>`. The step stays in the steps with `rejected` false. `Check` does not run after it, and the test process continues (APV).
- Given `Given` returns an error that matches an entry, then the law fails with reason `error`.
- Given an action panics with a value that matches an entry, then the law fails with reason `error`.
- Given the behavior case [Check after rejection](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md), then the law is `failed` with reason `check` and one step `break` with `rejected` true.

- Given an action returns an error made with `errors.Join`, and any one part matches an entry, also a `RejectAs` entry, then the step is rejected, also when another part matches no entry.
- Given the guide `doc/guide/execution.md` (APV path), then it states that an error made with `errors.Join` is a rejection if any part matches.

The library calls `Rejections` once in each run, after `Given` and before the first `Check` (APV).

### EX-7 Fail on an unexpected error

As a developer, I want any other error to fail the law with its source, so that I can find the fault.

- Given an action returns an error that is not a rejection, then the law fails with reason `error` and the search stops. `Check` does not run after that step. The step stays in the steps with `rejected` false.
- Given the error is from `Given`, then the law fails with reason `error` and no steps.
- Given the action `explode` returns `errors.New("boom")`, then the message is `action "explode": *errors.errorString: boom`.
- Given any such error, then the message starts with its source, followed by the `%T` and the `Error()` of the error. The sources are `setup`, `actions`, `condition "<action>"`, `choice "<action>"`, `action "<action>"` and `check`.
- Given the action `x` returns a nil pointer of type `*pkg.T` as `error`, and no rejection matches it, then the library treats it as an error, as Go does. The law fails with reason `error`, and the step stays with `rejected` false.
- Given the `Error` method of that nil pointer panics, then the message is exactly `action "x": *pkg.T: <nil>`. This follows what `fmt` prints. Given the method returns a text, then the message holds that text.
- Given the `Error` method of another error value panics while the library builds a message, then the message is `<source>: <type>: Error method panicked: <value>`, where `<type>` is the `%T` of the error. The reason and the steps do not change, and the test process continues (APV). The same text applies to the error of a rejection in a vacuous message (EX-10).
- Given the behavior case [Unexpected error](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md), then the law is `failed` with reason `error` and one step `explode`.

### EX-8 Survive panics and exits

As a developer, I want a panic or an early exit to fail only the law, so that I get its steps and the other laws still run.

The library runs each run and each hook in its own goroutine, with a "returned" flag and `recover` (ADR 0004).

| Event | Result |
|---|---|
| Panic in `Given`, `Actions`, `Rejections`, a condition, a choice function, an action or a check | Reason `error`, message `<source>: panic: <value>` |
| `runtime.Goexit` after a failure of `C`, for example `require` on `c` | Reason `check` |
| `runtime.Goexit` without a failure of `C` | Reason `error`, message names the source and the exit |
| `Fatal` or `FailNow` on the outer `*testing.T` (unsupported use, best effort) | As the row above |
| The outer test is skipped inside the law (unsupported use, best effort) | The law did not run |
| The outer test is marked failed and the run has no other failure | Reason `error`, see below |

`Rejections` has the source `actions` (APV). A panic or an exit in the factory is a configuration error and not a row of this table (EX-5).

`go doc testing.T` says that `FailNow`, `Fatal`, `Fatalf`, `SkipNow`, `Skip`, `Skipf` and `Parallel` "must be called only from the goroutine running the Test function". A run has its own goroutine, so these calls from a law are documented misuse. A trial with Go 1.26 and 1.27 showed that `Skip` and `Fatal` from a child goroutine end that goroutine with the returned flag false, no panic, and `Skipped` or `Failed` set. This is observed behavior and not a guarantee. The library handles the two rows on a best-effort basis (APV).

`t.Error`, `t.Errorf` and `t.Fail` on the outer `*testing.T` end nothing, for example `assert.Equal(t, ...)` with a `t` from the `Test` function. Without a rule, such a law could be judged passed or vacuous while `go test` fails. So the library reads `t.Failed()` just before and just after the run body of each search run (APV). The run body starts after `BeforeRun` returns and ends before `AfterRun` starts. A mark during a hook is a hook failure ([HK-5](spec-reset.md#hk-5-stop-when-a-hook-fails)). A mark during a factory call, also the extra one, counts for the run body that follows.

`t.Failed()` is also true after the race detector reports a data race during the test, even if no code used `t`. Trials in `golang:1.26` and `golang:1.27` on 2026-12-04 showed this. So under `go test -race` a data race during a run body fails the law in the same way.

- Given `t.Failed()` is false just before the run body of a search run and true just after it, and the run has no other failure, then the law fails with reason `error`. The steps are all steps of that run. The message starts with `outer test marked as failed`. It says to use the `*lexlegis.C` of `Check`, and that a data race under `-race` has the same effect. The search stops.
- Given `go test -race` and an action with a data race, when the law runs, then it fails with reason `error` and the same message.
- Given such a failure, then it is never the same failure as the result of a repeat or a candidate, also not another mark. It has no error value and so no error type. The repeat still runs once, as the specification requires, and cannot match. The rule of [`spec-replay-shrinking.md`](spec-replay-shrinking.md) for a failure that does not repeat applies: the original steps and message, with the added text. The library does not shrink.
- Given a repeat or a candidate, then the library does not read `t.Failed()` for the run body. The law has already failed, and a mark there does not change its result or the comparison. The reads around hooks of HK-5 still apply (APV).
- Given the test was already failed before `Run`, then the library cannot detect a new mark. The law can be recorded as passed or vacuous. `go test` still fails. Under the command, a failed test with a passed record gives exit code 2, and with a failed record it gives exit code 1, by the rules of [`spec-reporting.md`](spec-reporting.md).
- Given the guide `doc/guide/execution.md` (APV path), then it states that a law must not use the outer `*testing.T`. It states that the library cannot detect a new mark on a test that was already failed before `Run`, and that a data race under `-race` marks the test as failed.

- Given each row of the table, when the law runs, then it gives that result.
- Given a check records a failure and then panics, then the reason is `error` (APV).
- Given `panic(nil)`, then the law fails with reason `error`. The value is a `*runtime.PanicNilError`.
- Given a law that panics, and a second law in the same package, then the second still runs.

A law must not use the outer `*testing.T`. The library does not detect every such use, for example `t.Log`, `t.Parallel`, or a call from a goroutine that outlives its run. A panic in a goroutine that the application starts, `os.Exit` and `log.Fatal` end the process. See open item 1.

### EX-9 Say what a verification is

As a developer, I want a clear rule for what counts as a verification, so that my check works with plain code and with assertion libraries.

- Given `c.Verify(true, "")`, then a verification is recorded and nothing fails.
- Given `c.Verify(false, "balance is %d", -1)`, then the check continues, and the law fails with reason `check` after `Check` returns. The message holds `balance is -1`.
- Given several failures and `c.Log` lines in one check, then the message holds all of them. Without any text, the message is `check failed`.
- Given `c.Errorf` or `c.Fail`, then a failure is recorded and the check continues. Given `c.FailNow`, then the check also stops at once.
- Given a check that calls only `c.Log` or `c.Helper`, then it verifies nothing.
- Given a passing `testify` or `gotest.tools` assertion on `c` and no other call, then it verifies nothing. Given `c.Verify(assert.Equal(c, want, got), "total")`, then it verifies.
- Given a failing `testify` or `gotest.tools` assertion on `c`, then the law fails with reason `check`.
- Given a check that uses `c` from several goroutines and waits for them, then `go test -race` reports no data race (APV). `FailNow` must come from the goroutine of the check, as with `testing.T`.

- Given the guide `doc/guide/execution.md` (APV path), then it states what a verification is, with the `assert`, `require` and `gotest.tools` forms. This is Must, because the specification says that a library which defines its own verification must document it.

After a `require` or `gotest.tools` assertion, the developer calls `c.Verify(true, "")`.

### EX-10 Fail a law that never accepts an action

As a developer or a coding agent, I want an untested action to fail the law, so that I do not trust a pass that tested nothing.

- Given an action that is rejected at each of its steps, when all runs pass, then the law fails with reason `vacuous` and steps is empty.
- Given an action that is never available, or available but never selected, then the law fails with reason `vacuous`.
- Given no action is ever available, then the message names all actions.
- Given an action that is accepted once in all runs, then it is not vacuous.
- Given several such actions, then the message names each one in declared order, and says `never available`, `never selected` or `always rejected`. For a rejected action it gives the `%T` and message of one rejection.
- Given a vacuous action, then the message also says what to do for its cause (APV text). For `never available` it says to check the condition and the choice lists. For `never selected` it says to raise `Runs` or `MaxActions`. For `always rejected` it says to check the inputs, the condition and `Rejections`.
- Given a check failure or an error in any run, then the law reports that reason, not `vacuous`.
- Given the behavior case [Rejected action](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md), then the law is `failed`, reason `vacuous`, steps empty.

### EX-11 Fail a law that verifies nothing

As a developer, I want a law with an empty check to fail, so that a forgotten verification is not a pass.

- Given no check call verifies anything in any run, when all runs pass, then the law fails with reason `vacuous` and steps is empty. The message says to use `c.Verify`.
- Given a check that verifies only in some runs or states, then the law is not vacuous. The behavior case [Late verification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md) passes.
- Given the behavior case [No verification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md), then the law is `failed`, reason `vacuous`.
- Given a vacuous action and no verification, then the message names both.

The library judges vacuity once for the law, after the last search run. It does not repeat or shrink a vacuous failure.

### EX-12 Know the limits of the search

As a developer, I want the guide to state the limits of the search, so that I do not read a pass as proof.

- Given `doc/guide/execution.md` (APV path), then it states that a pass is not proof. It states the default limits, how to change them, and when a run ends early.
- It states that the defaults can mean 500 setups, 10000 action calls and 10500 checks before shrinking, and that the 10 minute default timeout of `go test` applies. There is no timeout for each law.
- It states that actions have real effects, so laws must use disposable state, and that `t.Parallel` around a law is the risk of the developer.
- It keeps the verification rule that EX-9 requires. That text is not part of the cuttable points.
- It keeps the guide text that EX-6 requires on `errors.Join` and that EX-8 requires on the outer `*testing.T`. That text is not part of the cuttable points.
- It states that there are no weights and no custom generators, and that a low limit can hide a fault or make an action vacuous.
- Given a fixed seed and a law that fails only at step 3, when `MaxActions` is 2, then it passes. When `MaxActions` is 20, it fails.

## Non-functional requirements

- Performance: no target. Nothing is measured. The specification [open question](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#open-questions) on speed stays open.
- Reliability: EX-8, EX-10 and EX-11 guard against a false pass.
- Security: input goes only to the code of the developer. Generated strings hold control characters, so a law can send them to a real system. Use disposable state.
- Privacy: this feature stores and sends no data. [`spec-reporting.md`](spec-reporting.md) covers secrets in reports.
- Scale: one run at a time for each law.
- Boundaries: standard library only, no database or framework import. Draw code is in `internal/draw`. The random source is passed as an argument. There are no mutable package variables and no `init`.
- Observability: the messages of EX-7, EX-8, EX-10 and EX-11.
- Rollout: a new module with no users to move. A later change of draws or chances changes what a seed gives, and the release notes must say so.
- Platforms: Go 1.26 minimum, with CI on 1.26 and 1.27. Go runs only in Docker in this project.

## UX

The interface is Go code and `go test` output. There is no graphical interface, so screen layout and design system rules do not apply.

- First use: write a law and run it. No configuration is needed.
- Empty states: no available action (EX-3, EX-10), no verification (EX-11).
- Errors: each message names the source or the action and says what to do for a vacuous law. No message depends on color.
- Waiting: version 0.1 shows no progress.

## Stakeholders and acceptance

The project owner is author, engineer and the only sign-off. Acceptance needs all of these:

- Each story has a passing integration test.
- The five behavior cases pass, with exit code and JSON assertions after the command of [`spec-reporting.md`](spec-reporting.md) exists.

## Phases

The build order is law authoring, execution, reset, replay and shrinking, reporting.

| Unit | Stories | Depends on | Risk | Done when |
|---|---|---|---|---|
| 0. Trial | EX-1, EX-8 | Declarations of `spec-law-authoring.md` | High. Not tried: the reflect call adapter and PCG output across Go releases. A skip or `Fatal` of the outer `t` from the run goroutine is documented misuse (EX-8). Its observed behavior can change, so tests check it on each Go release in CI | Each point works in `golang:1.26` and `golang:1.27`, or the gap is recorded and the ADR changes |
| 1. Generators | EX-1, EX-2 draw code | Unit 0 | Low | Unit tests pass, with a golden draw sequence for a fixed seed |
| 2. Run loop and failures | EX-3 to EX-9, without the deferred assertions below, and the integration tests of EX-1 and EX-2. Creates `doc/guide/execution.md` with the text of EX-6, EX-8 and EX-9 | Unit 1. Builds the minimum seed read and record write (see below) | Medium. Exit classification | Their tests pass |
| 3. Vacuity and guide | EX-10 to EX-12, without the deferred assertion below. Completes the guide | Unit 2 | Medium. Shrink and repeat runs must not change the counts | Their tests pass |

After Unit 2, `spec-law-authoring.md` can test the behavior of its declarations in real runs.

Some phase points exist. None is a cycle between documents:

- Tests need a fixed seed. Unit 2 builds the minimum read of `LEXLEGIS_SEED`: a valid value sets the seed, and no value gives a new one. [`spec-replay-shrinking.md`](spec-replay-shrinking.md) then adds the validation and owns the code.
- The behavior cases assert status, reason and steps from the report records. Unit 2 builds the minimum record types in `internal/report` and the record write. [`spec-reporting.md`](spec-reporting.md) then completes and owns them. Exit code and JSON assertions join the same tests after the command phase of reporting.
- Unit 2 builds no hook calls. [`spec-reset.md`](spec-reset.md) builds them, and the hook criterion and hook assertions of EX-4 join `search_integration_test.go` in that phase.

Unit 2 also defers the assertions below, because the parts that they need do not exist yet. Each one joins the named test file in the named phase. The criterion counts as met only then. These are phase dependencies, not a cycle between documents.

| Deferred assertion | Phase that adds it | Test file |
|---|---|---|
| EX-4: hook order and hook assertions | [`spec-reset.md`](spec-reset.md), when it builds the hooks | `search_integration_test.go` |
| EX-5: no hook runs for a factory call that panics or exits | [`spec-reset.md`](spec-reset.md), when it builds the hooks | `limits_integration_test.go` |
| EX-5: no repeat or shrinking after a factory panic or `Goexit` in a run | [`spec-replay-shrinking.md`](spec-replay-shrinking.md): no repeat in phase 2, no shrinking in phase 3 | `limits_integration_test.go` |
| EX-8: the repeat of a mark on the outer test does not match, the message has the added text, and nothing is shrunk | [`spec-replay-shrinking.md`](spec-replay-shrinking.md): repeat in phase 2, no shrinking in phase 3 | `panics_integration_test.go` |
| EX-8: exit codes 2 and 1 for a test that was already failed | The command phase of [`spec-reporting.md`](spec-reporting.md) | `panics_integration_test.go` |
| EX-11, Unit 3: no repeat or shrinking of a vacuous failure | [`spec-replay-shrinking.md`](spec-replay-shrinking.md): no repeat in phase 2, no shrinking in phase 3 | `vacuous_checks_integration_test.go` |

## Testing and traceability

Each key scenario below is at integration level, because it is a promise about a law that `go test` runs. There is no separate end-to-end level before the command exists.

Integration tests live in the module root. Each runs `go test -count=1` on fixture laws under `testdata/<case>/laws/`, with `LEXLEGIS_SEED` set when the result depends on chance. A fixture records its calls, and the fixture test or the outer test asserts on that record, the output and the records. That `go test` works on a path inside `testdata` is APV and not tried.

Tests that need `testify` or `gotest.tools` live in the nested module `compattest/`, so the main module has no dependency. Unit tests also cover draw bounds, special values, full integer range, error matching and message text. A golden test holds the draw sequence for a fixed seed. The test of concurrent use of `C` (EX-9) runs its fixture with `go test -race`, and CI runs it that way. `-race` needs cgo (APV: the CI image provides it).

| Story | Integration test file (proposed) | Key scenarios |
|---|---|---|
| EX-1 | `generators_integration_test.go` | Bounds, single value, full range, strings, choice identity and copy. Wrong generator arguments are tested under LA-2 |
| EX-2 | `special_values_integration_test.go` | Wide range, range without zero, zero as bound |
| EX-3 | `sequence_integration_test.go` | Both orders, repeat, unavailable never called, nothing available |
| EX-4 | `search_integration_test.go` | 500 by 20, call order, hook order (added with reset), fresh law, check count, check after setup, short break, stop at first failure, next law runs |
| EX-5 | `limits_integration_test.go` | Override, embedded base, zero and negative, panic and `Goexit` in factory, `Runs` and `MaxActions` before the first run, panic and `Goexit` in the factory during a run |
| EX-6 | `rejections_integration_test.go` | `Is`, `As`, wrapped, `errors.Join` with one matching part, guide text on `errors.Join`, nil entry, each catch-all interface, panic in `Is` and `As`, from `Given`, panic, Check after rejection case |
| EX-7 | `errors_integration_test.go` | Action and setup error, no check after it, message, nil pointer error with and without a panic, panic in `Error`, Unexpected error case |
| EX-8 | `panics_integration_test.go` | Each source, `Goexit`, outer skip and `Fatal` (best effort), `t.Error` on the outer test, data race with `-race`, test already failed, `panic(nil)`, next law runs, guide text on the outer test |
| EX-9 | `verification_integration_test.go`, `compattest/assertions_integration_test.go` | Each method of `C`, messages, passing and failing assertions, concurrent use with `-race`, guide text defines a verification |
| EX-10 | `vacuous_actions_integration_test.go` | Three causes and the advice for each, accepted once, other failure wins, Rejected action case |
| EX-11 | `vacuous_checks_integration_test.go` | No verification case, Late verification case, both causes in one message |
| EX-12 | `search_bounds_integration_test.go` | Failure beyond and within the limit, guide text states each point |

| Specification requirement or case | Story |
|---|---|
| Limit below 1, `runs`, `maxActions` | EX-5 |
| `rejections` | EX-6 |
| `Gen.*`, input generation | EX-1, EX-2 |
| Execution 1 and 2 | EX-4 |
| Execution 3 | EX-6 |
| Execution 4 | EX-7, EX-8 |
| Execution 5 | EX-10 |
| Execution 6 | EX-4, EX-5 |
| Execution 7, verification definition | EX-9, EX-11 |
| Execution 8 | EX-3, EX-4 |
| Cases Rejected action, Check after rejection, Unexpected error, No verification, Late verification | EX-10, EX-6, EX-7, EX-11, EX-11 |

## Assumptions and open questions

Decided by the specification: the four generators, more frequent special values, a fresh setup, check timing, rejection handling, vacuity, stop at the first failure, and defaults of 500 runs and 20 actions.

Settled here on best practice and Go idiom, all APV until the owner accepts them:

1. A run takes `MaxActions` steps unless it fails or no action is available.
2. Rejected steps count toward `MaxActions`.
3. Limits have no upper bound.
4. `RejectAs[error]()` is a configuration error.
5. `Rejections` is read once in each run, after `Given`.
6. A panic wins over a recorded check failure.
7. A panic or `runtime.Goexit` in the factory (any call), or in `Runs` or `MaxActions` before the first run, is a configuration error.
8. The special value chance of 1 in 5 and the string rules are unmeasured. The small set of control characters includes NUL. Some databases refuse NUL in text, and a developer has no generator setting to remove it.
9. `C` is safe for concurrent use.
10. The guide path is `doc/guide/execution.md`.
11. Every interface that all errors satisfy is refused in `RejectAs`.
12. Not an assumption any more: a new failure mark on the outer test, also from a data race, fails the law with reason `error`. That this failure never matches a repeat, so it is never shrunk, follows ADR 0004.
13. A panic in `Error`, `Is`, `As` or `Unwrap` does not stop the test process, with the results of EX-6 and EX-7.

Decided: the module path `github.com/quodlex/lexlegis-go`, Go 1.26 or later, and ADRs 0002 to 0004.

Limits and open items:

1. Documented limit ([Language limits](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#language-limits), shared with [`spec-reporting.md`](spec-reporting.md)). A panic in an application goroutine, `os.Exit`, `log.Fatal` or the `go test` timeout kills the process. The law cannot be reported `failed` with steps. The result under the command is exit code 2, with the law name and seed. The guide `doc/guide/execution.md` must state this.
2. Open question of the specification: is 500 runs of 20 actions fast enough with a real database? It stays open until someone measures it.
