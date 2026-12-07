# Law authoring PRD

Status: Draft · Owner: project owner · Last updated: 2026-12-05

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Units A and C are built. The deferred assertions of reset and of replay and shrinking are added. The command assertions are added. "APV" means "assumption pending validation".

Read first: [ADR 0002](../adr/0002-public-api.md) (API and name rule), [ADR 0003](../adr/0003-own-generation-and-shrinking.md) (draws and choices), [ADR 0004](../adr/0004-verification.md) (checks and failures), [ADR 0005](../adr/0005-command-and-discovery.md) (discovery). All four are accepted.

## Problem and goal

A Go developer has rules that must always hold, for example "a balance is never negative". An example test checks only the call sequences that the developer thought of. The developer needs to state the rule, the starting state and the possible calls, and to let the library choose the calls.

Goal: a developer declares a law as one Go type in a `_test.go` file under `laws/`, and `go test` runs it. Automated coding agents are secondary users. They need predictable names and errors that say what to fix.

Success criteria:

- The [wallet case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/wallet.md) can be written with only the API in this document and the rejections of `spec-execution.md`.
- A law that needs a value from an earlier action can be written with the same API.
- A wrong declaration that the library can see never gives a passed law.

## Scope

| Topic | In or out | Owner file | Priority |
| --- | --- | --- | --- |
| Law form, setup, actions, inputs, `call` | In | this file | Must |
| Conditions, computed choices, values from earlier actions | In | this file | Must |
| Same declarations in every run | In | this file | Must |
| Law names, location in `laws/` | In | this file | Must |
| Configuration errors of declarations and their messages (LA-10) | In | this file | Must |
| Run loop, limits, checks and verification, rejections, how generators draw values | Out | `spec-execution.md` | Must |
| `BeforeRun` and `AfterRun` behavior | Out | `spec-reset.md` | Must |
| Seeds, replay, shrinking | Out | `spec-replay-shrinking.md` | Must |
| Duplicate law names, report, exit codes, command | Out | `spec-reporting.md` | Must |
| Database adapter | Out | `spec-database-adapter.md` | Must |
| Approval of changes to `laws/` | Out | `spec-law-protection.md` | Must |
| Custom generators, weights, a name override, a second law directory, struct tags or code generation for declarations | Out | none | Not in 0.1 |
| [Outside version 0.1](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#outside-version-01) | Out | none | Not in 0.1 |

## Terms and public API

The [specification terms](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#terms) apply. This document adds:

| Term | Meaning |
| --- | --- |
| Factory | The `newLaw` function that returns a new law object |
| Input | One named, generated argument of an action |
| Fixed list | A slice given to `gen.Choice` |
| Computed list | A function given to `gen.Choice` that returns a slice |
| Available | The action can be selected for the next step |
| Configuration error | A wrong declaration. The law never counts as passed |

[ADR 0002](../adr/0002-public-api.md) holds the signatures. This document uses:

| Name | Purpose |
| --- | --- |
| `lexlegis.Law` | `Given() error`, `Actions() []ActionDef`, `Check(*C)` |
| `lexlegis.Run[L Law](t, newLaw)` | Runs one law |
| `lexlegis.Action(name, inputs, call)` | Declares one action |
| `ActionDef.When(func() bool)` | Declares availability |
| `lexlegis.Inputs`, `lexlegis.In(name, generator)` | Ordered inputs of an action |
| `gen.Int(min, max)`, `gen.Bool()`, `gen.String()`, `gen.Choice(values)` | Generators |

The optional methods `Rejections`, `Runs`, `MaxActions`, `BeforeRun` and `AfterRun` belong to other PRDs. This document owns only the check of their form: the signature and the ambiguous name (LA-9).

`Wallet`, `Shop` and their errors belong to the application:

```go
type BalanceNeverNegativeLaw struct{ wallet *wallet.Wallet }

func (l *BalanceNeverNegativeLaw) Given() error {
	l.wallet = wallet.New(100)
	return nil
}

func (l *BalanceNeverNegativeLaw) Actions() []lexlegis.ActionDef {
	amount := lexlegis.Inputs{lexlegis.In("amount", gen.Int(-10, 200))}
	return []lexlegis.ActionDef{
		lexlegis.Action("deposit", amount, l.wallet.Deposit),
		lexlegis.Action("withdraw", amount, l.wallet.Withdraw),
	}
}

func (l *BalanceNeverNegativeLaw) Check(c *lexlegis.C) {
	balance := l.wallet.Balance()
	c.Verify(balance >= 0, "balance is %d", balance)
}

func (l *BalanceNeverNegativeLaw) Rejections() []error {
	return []error{wallet.ErrInvalidAmount}
}

func TestBalanceNeverNegativeLaw(t *testing.T) {
	lexlegis.Run(t, func() *BalanceNeverNegativeLaw { return &BalanceNeverNegativeLaw{} })
}
```

A value from an earlier action uses a computed list:

```go
lexlegis.Action("cancel",
	lexlegis.Inputs{lexlegis.In("id", gen.Choice(func() []string { return l.orderIDs }))},
	l.shop.Cancel,
).When(func() bool { return l.open })
```

## Requirements

The specification sections [Law](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#law) and [Shape](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#shape) define the rules. The stories add Go behavior.

| Specification requirement | Stories |
| --- | --- |
| One setup, one or more actions, checks, written in the application language | LA-1, LA-2 |
| Name derived from the name in code | LA-7 |
| Two actions with the same name, or no action, is a configuration error | LA-2 |
| Conditions, computed choice, empty list is unavailable, earlier values | LA-4, LA-5 |
| Same declarations in every run | LA-6 |
| Shape: `Law`, `given`, `actions`, `action`, `when`, `check` | LA-1, LA-2, LA-4 |
| Laws live in `laws/` | LA-8 |

Unique law names belong to `spec-reporting.md`. A limit below 1 belongs to `spec-execution.md`.

### When the library validates

The library takes the law type and the law name from the type argument `L` of `Run`, not from a value that the factory returns. It checks both before it calls the factory. It then calls the factory once before the runs, to read the limits. This call is not a run. It then calls the factory once for each run. In each run it calls `Actions()` after `Given()`, so a method value such as `l.wallet.Deposit` binds to the objects of that run. It checks the declarations after `Given()` and before the first `Check`. There is no separate read of the declarations.

A configuration error under plain `go test` is a `t.Error` message that starts with `lexlegis: configuration error:`.

This document owns all declaration errors, including those of `gen.Int` and `gen.Choice`. A generator returns no error when the code builds it. The library finds these errors in the first run, after `BeforeRun` and `Given` and before the first `Check`. No action runs. They are not errors from before the first run. `spec-execution.md` links here for them.

The errors that the library finds before the first run are errors of the law type, the factory, the law name, the optional methods and the limits. The limits belong to `spec-execution.md`.

### LA-1 Declare and run a law

As a developer, I want to declare a law as one Go type. Then the library tests my rule, and I give no call order.

- Given a law type with `Given`, `Actions` and `Check`, and a `Test` function that runs it, when `go test` runs, then the library calls the declared actions with generated input.
- Given the wallet law, when it runs against the faulty wallet, then it fails with reason `check`. Given the corrected wallet, it passes.
- Given a type without one of the three methods, when the developer compiles, then the build fails.
- Given a type argument `L` that is not a pointer to a named, non-generic struct, when `Run` starts, then it is a configuration error and the library calls no factory. This includes an interface type, such as a factory that is declared to return `lexlegis.Law`.
- Given a factory that returns nil or a nil pointer, when `Run` calls it, then it is a configuration error.
- Given a struct type with a size above zero, when the factory returns the same pointer as for the previous run, then it is a configuration error.
- Given a struct type of size zero (`reflect.Type.Size() == 0`), when the factory returns the same pointer again, then it is not an error, because Go can give two such values one address. This includes a struct that only embeds an empty base struct, such as `struct{ Base }`.
- Given the factory panics or calls `runtime.Goexit` in the extra call before the first run, when `Run` handles it, then it is a configuration error (APV).
- Given the factory skips the outer test in that extra call, when `Run` handles it, then the law did not run. This is not a configuration error (APV).
- Given the factory panics or calls `runtime.Goexit` in the call for a run, then it is also a configuration error (APV). No hook runs for that call, and no repeat or shrinking follows. A skip of the outer test there means that the law did not run. [`spec-execution.md`](spec-execution.md) EX-5 states the same rule and owns its test.

The factory must have no side effect. The documentation must say so. How each run starts from new state is in `spec-execution.md`.

### LA-2 Declare actions and inputs

As a developer, I want to declare each call with its name and inputs. Then the library can call my application, and reports can name each value.

- Given `inputs` in a given order, when the library selects the action, then `call` receives one value for each input in that order.
- Given nil or empty `inputs`, when the library selects the action, then it calls `call` with no argument.
- Given `call` returns nothing or one value of type `error`, when the law runs, then the declaration is valid.
- Given `Actions()` returns nil or no action, when the law runs, then it is a configuration error.
- Given an empty or repeated action name, or a zero `ActionDef`, when the law runs, then it is a configuration error.
- Given `call` is nil, is not a function, or is variadic, when the law runs, then it is a configuration error.
- Given the parameter count differs from the input count, when the law runs, then it is a configuration error.
- Given a parameter cannot accept the value type of its generator, when the law runs, then it is a configuration error.
- Given `call` returns anything else, such as two values or a concrete error type, when the law runs, then it is a configuration error.
- Given an empty or duplicate input name, or a zero `gen.Generator`, when the law runs, then it is a configuration error.
- Given `gen.Int` with `min` above `max`, when the law runs, then it is a configuration error.
- Given an argument of `gen.Choice` that is not a slice or a `func() []T`, when the law runs, then it is a configuration error.
- Given a nil function or an empty fixed list in `gen.Choice`, when the law runs, then it is a configuration error.

"Accept" means Go assignability. The library converts no value. For example, a `[]string` choice does not fit a parameter of a named string type, and `gen.Int` does not fit an `int64` parameter. A nil entry of a list reaches `call` as the zero value of the parameter.

### LA-3 Use ordinary Go state and test packages

As a developer, I want to keep law state in struct fields and use my usual test packages. Then I learn nothing new to hold state.

- Given `Given()` sets a field and an action changes it, when `Check` runs in the same run, then it reads the changed field.
- Given a law in an external test package such as `laws_test`, when `go test` runs, then the law runs.
- Given a law that embeds a base struct with shared methods, when it runs, then the library uses the promoted methods, including the optional ones.

### LA-4 Limit when an action is available

As a developer, I want to declare when an action is available. Then the library wastes no steps on calls that make no sense.

- Given `When` returns false, when the library selects a step, then it does not call that action.
- Given the condition becomes true after an earlier action, when later steps run, then the library can select the action.
- Given an action without `When`, when the law runs, then it is available unless LA-5 says otherwise.
- Given `When(nil)`, or `When` twice on one action, when the law runs, then it is a configuration error.
- Given a condition returns false, when the library selects a step, then it computes no computed list of that action.
- Given the [Condition case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md), when it runs, then it passes (exit 0 with the command).

A condition must have no side effect and must be cheap, because the library calls it before each selection. A panic in a condition is a failure of the law, as `spec-execution.md` defines. The case where no action is available is also there.

### LA-5 Use values from the setup or earlier actions

As a developer, I want inputs from values that exist. Then I can test calls on things that my application created.

- Given an action stores a value in a field, when a later action takes a computed list of that field, then it gets a stored value.
- Given `Given()` stores values, when the first step runs, then a computed list can offer them.
- Given a computed list is empty or nil, when the library selects a step, then the action is not available. This is not a configuration error.
- Given one action has two inputs and one computed list is empty, when the library selects a step, then the action is not available.

A function for a computed list must have no side effect, must be cheap and must return a stable order. A developer who builds the list from a map must sort it. Otherwise a seed does not repeat a sequence. An action must take such values as inputs and must not pick them with its own random source.

### LA-6 Keep declarations the same in every run

As a developer, I want an error when my declarations change between runs, so that a replay and a report mean what they say.

- Given the action names or their order differ from an earlier run, when the library validates, then it is a configuration error.
- Given the input names, generator kind, value type, integer bounds or fixed list length differ, when the library validates, then it is a configuration error.
- Given an input changes between a fixed list and a computed list, when the library validates, then it is a configuration error.
- Given a computed list has another length or other values in another run, when the law runs, then it is not an error.
- Given the [Changed declaration case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md), when it runs under the command, then the exit code is 2 and no JSON file exists.

The library does not compare the values of a fixed list, because they can be new objects in each run. A value that changes between runs belongs in a computed list.

### LA-7 Give each law a stable name

As a developer, I want the law name to come from the type name, so that reports are readable and I write the name once.

[ADR 0002](../adr/0002-public-api.md) holds the word rule. Only a final `Law` is removed. The specification removes the part that marks the name as a law or a test. In Go, the `Test` prefix of the test function marks a test, and the type name is the source of the law name. So this document reads a final `Test` in a type name as part of the name (APV, open item 4).

An underscore in a type name stays as written. The library adds no underscore next to one that is already there, so the word rule never creates a double underscore (APV). A double or final underscore that the developer wrote stays.

- Given `BalanceNeverNegativeLaw`, when the library names the law, then the name is `balance_never_negative`.
- Given `HTTPRetryLaw`, then the name is `http_retry`.
- Given `OAuth2TokenLaw`, then the name is `o_auth2_token`.
- Given `LoginTest`, then the name is `login_test`.
- Given `Balance_NeverLaw`, then the name is `balance_never`.
- Given a type named `Law`, when `Run` starts, then it is a configuration error because the name is empty.

Duplicate names, also across packages, are in `spec-reporting.md`.

### LA-8 Find laws in `laws/`

As a developer, I want `go test` to find my laws by their location, so that I do not register them by hand.

A law is a type in a `_test.go` file under `laws/` at the project root, with one `TestXxx` function that calls `Run`. The library keeps no registry.

- Given laws in `laws/` and its subdirectories, when `go test ./laws/...` runs, then each `Test` function that calls `Run` runs its law.
- Given a helper type or file in `laws/` that no `Run` call uses, when the tests run, then it does not run as a law.
- Given a `Test` function under `testdata` or under a directory whose name starts with `_`, when `go test ./laws/...` runs, then it does not run.

Go limits that the guide must state. Each one can give a false pass, because `go test ./laws/...` reports no error:

- A law type with no `Test` function is invisible.
- A file that a build tag excludes is ignored. So is a file that a `_GOOS` or `_GOARCH` name suffix excludes, such as `_windows_test.go`.
- A file whose name starts with `_` or `.` is ignored.
- A directory under `laws/` is skipped if its name starts with `.`, if it is inside a directory named `vendor` (files directly in `vendor` do run), if it is a symbolic link, or if it has its own `go.mod`.
- A `TestMain` that exits with 0 and does not call `m.Run` makes plain `go test` report `ok`. The command detects this ([RP-3](spec-reporting.md#rp-3-know-when-laws-did-not-run)), but not a `TestMain` that also prints `PASS` or that changes the test filter flags.

Trials in `golang:1.26` and `golang:1.27` on 2026-12-04 showed the cases for file and directory names. The integration test of 2026-12-05 showed that the `vendor` case was wrong as first written, and it is corrected above. See open item 1.

Zero laws found belongs to `spec-reporting.md`.

### LA-9 Reject a wrong optional method

As a developer, I want an error for a wrong or ambiguous optional method. A reset or a limit must not disappear without notice.

- Given an optional method name with a signature that differs from [ADR 0002](../adr/0002-public-api.md), when `Run` starts, then it is a configuration error and no run starts.
- Given a correct method on a pointer or value receiver, or promoted from an embedded struct, when `Run` starts, then the library uses it.
- Given an optional method name that an embedded type has, at any depth, but that Go does not promote to the law, when `Run` starts, then it is a configuration error and no run starts. For example, two embedded types that both have `BeforeRun` hide each other. The message names the method and tells the developer to declare it on the law type.
- Given two embedded types with the same optional method, when the law type declares that method itself, then the library uses the method of the law type.

Only a method counts as having the name. A struct field with an optional name is not an error by itself, for example a counter `Runs int` when no embedded type has a `Runs` method. A field that hides such a method of an embedded type, or that makes it ambiguous, is the case "not promoted" above. If the field is on the law type, the message tells the developer to rename the field, because Go forbids a field and a method with one name.

- Given a field with an optional name and no method of that name at any depth, when `Run` starts, then it is not a configuration error.
- Given a field with an optional name that hides the method of an embedded type, when `Run` starts, then it is a configuration error and no run starts.

Go reports no method for an ambiguous name. The library therefore walks the embedded fields with reflection, and visits each type once, so that a type that embeds itself through a pointer does not loop. A trial in `golang:1.26` on 2026-12-04 showed that `MethodByName` finds nothing on the outer type and finds the method on each embedded field. Unit A built the full walk, and unit tests cover it.

The library cannot detect a misspelled name such as `MaxAction`, because it is an ordinary method. It also does not detect a field of a function type with an optional name when no method of that name exists. The guide must say both.

### LA-10 Explain a wrong declaration

As a developer or a coding agent, I want to know what is wrong and where. Then I can fix it and read no library code.

- Given any configuration error in this document, when it is shown, then the message names the law, the action or method, and the expected form. If the law has no valid name, the message names its Go type.
- Given a configuration error, when the law ends, then it is not shown as passed.
- Given a configuration error before the first run, when `Run` returns, then no run started and no hook was called.
- Given a configuration error during a run, when the library handles it, then it does not shrink or repeat. Hook behavior is in `spec-reset.md`.
- Given a wrong `gen.Int` range or `gen.Choice` argument, when the law runs, then `Given` has run, no action runs, and the result is a configuration error.

An example of the form, not the final text: `lexlegis: configuration error: law balance_never_negative, action withdraw: parameter 1 is int64, but input amount gives int`.

## Non-functional requirements

- Performance: no target. The specification has an [open question](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#open-questions) on speed, and nothing is measured. The guide tells developers to keep conditions and computed lists cheap.
- Security: a law is developer code with the same trust as a test. The library takes no untrusted input here.
- Reliability: LA-6, LA-9 and LA-10 guard against a false pass. A wrong declaration must give a configuration error and not a panic from reflection.
- Privacy: this feature stores and sends no data. Report content is in `spec-reporting.md`.
- Boundaries: the main module has no dependency. The core imports no database code and no framework. Packages stay flat ([architecture rules](../rules/architecture.md)).
- Compatibility: Go 1.26 or later. CI uses Go 1.26 and 1.27.
- Observability: configuration error messages (LA-10).
- Rollout: a new module with no users to migrate. The specification is a draft, so names can change before a stable release.

## UX

The interface is Go code and `go test` output. There is no graphical interface, so responsive layout and visual accessibility do not apply. Messages are plain text with no color.

- First use: add the module, write one law under `laws/`, run it. The guide is `doc/guide/laws.md`.
- The compiler checks `Given`, `Actions`, `Check` and the form of a condition. It does not check `call` or the argument of `gen.Choice`. Those mistakes appear when the law runs, so LA-10 matters.
- Empty and error states: zero laws (`spec-reporting.md`) and configuration errors (LA-10).
- Reuse: the standard `testing` package. There is no new runner and no registry.

The guide `doc/guide/laws.md` must cover these topics:

- The law form and the factory.
- Conditions, computed lists and their order.
- The name rule and the exact method names.
- The location in `laws/`.
- Each limit of LA-8 and LA-9.
- `Actions()` is called once in each run, and a method value binds its receiver at that moment. If an action replaces `l.wallet` during a run, later steps still call the old object while `Check` reads the new one. This can give a false pass. Such a law must use a function literal, for example `func(n int) error { return l.wallet.Deposit(n) }`.
- The fix for an ambiguous optional method.

## Stakeholders and acceptance

The project owner is owner, engineer and the only sign-off. Acceptance needs all of these:

- Every story has a passing integration test. All stories are required.
- Both conformance cases of this document pass.
- The guide exists.

## Phases

| Unit | Content | Depends on | Risk | Done when |
| --- | --- | --- | --- | --- |
| A. Declare and validate | Names, law type, optional method signatures and ambiguity, validation of actions and inputs, the reflection call adapter. Also, as code that the run loop calls: the factory checks of LA-1 (nil, reused pointer, and panic, exit and skip in the call before the first run), `When` evaluation (LA-4), computed list evaluation and unavailability (LA-5) and the comparison of declarations between runs (LA-6). A trial from inside a fixture under `testdata` of the `go test` line of [ADR 0005](../adr/0005-command-and-discovery.md): `go test -count=1 -p=1 -json -run= -skip= -failfast=false -list= -bench= -fuzz= ./laws/...` | None | Medium. Built on 2026-12-05: unit tests cover the embedded field walk, and the `go test` line passed its trial. Unit 0 of `spec-execution.md` owns the trial of the reflection call adapter | Unit tests pass for LA-1 (factory checks), LA-2, LA-4, LA-5, LA-6, LA-7, LA-9 and LA-10, and the trial result is recorded |
| B. Run loop | Owned by `spec-execution.md`. It calls the code of unit A and handles the factory call of each run (EX-5) | Unit A | See that file | See that file |
| C. Run cases | Integration tests of LA-1 to LA-10 | Unit B, and report records from `spec-reporting.md` | Medium | All tests in the table below pass |
| D. Command assertions | Exit code and JSON assertions in the same tests | Command phase of `spec-reporting.md` | Low | Condition and Changed declaration cases match the specification in full |

Units B and D are phase dependencies between documents, not a cycle.

Unit C defers the assertions below, because the parts that they need do not exist yet. Each one joins the named test file in the named phase. The criterion counts as met only then. These are phase dependencies, not a cycle.

| Deferred assertion | Phase that adds it | Test file |
| --- | --- | --- |
| LA-3 and LA-9: the library calls the promoted or law level `BeforeRun` and `AfterRun` | [`spec-reset.md`](spec-reset.md) Unit 1 | `law_state_integration_test.go`, `law_optional_method_integration_test.go` |
| LA-10: no hook before the first run | [`spec-reset.md`](spec-reset.md) Unit 1 | `law_config_error_integration_test.go` |
| LA-10: no repeat and no shrinking | [`spec-replay-shrinking.md`](spec-replay-shrinking.md): repeat in phase 2, shrinking in phase 3 | `law_config_error_integration_test.go` |

## Testing and traceability

Integration tests live beside the code in the root package. Each runs real laws with `go test` on a fixture under `testdata/<case>/laws/`, and asserts status, reason and steps from the report records. Configuration error tests also assert the message. Command tests later add exit code 2 and the absence of a JSON file. Tests that depend on chance set `LEXLEGIS_SEED`, or use a fixture in which only one choice is possible.

Unit tests cover the name rule and the validation of declarations with tables.

A trial in `golang:1.26` on 2026-12-04 ran `go test -v ./laws/...` and `go test -json -p=1 ./laws/...` from inside `testdata/<case>/`. It worked with a subdirectory and an import of a module package. Nested `testdata` and `_` directories did not run. Unit A trialled the `go test` line of ADR 0005 there on 2026-12-05, and it works. `spec-reporting.md` tests the command.

| Story | Integration test file | Key scenarios, including edge cases |
| --- | --- | --- |
| LA-1 | `law_declare_integration_test.go` | Wallet fails and passes. Missing method does not build. Interface type argument. Non-pointer, nil, reused pointer, size zero struct, struct that only embeds an empty base, factory panic and exit and skip before the first run. A factory panic or exit in a run is owned by `limits_integration_test.go` of EX-5 |
| LA-2 | `law_actions_integration_test.go` | Argument order. No input. No action. Duplicate names. Each invalid `call`, input and generator |
| LA-3 | `law_state_integration_test.go` | Field state across steps. External test package. Embedded base struct |
| LA-4 | `law_condition_integration_test.go` | Condition case. Never true. True after a step. `When` twice and nil. Computed list not called |
| LA-5 | `law_values_integration_test.go` | Value from an action. Value from `Given`. Empty list. One of two lists empty |
| LA-6 | `law_identity_integration_test.go` | Changed declaration case. Changed names, order, type, length, fixed or computed. Changed computed values are accepted |
| LA-7 | `law_name_integration_test.go` | The six names of LA-7, including the underscore case |
| LA-8 | `law_discovery_integration_test.go` | Subdirectory. Helper type. `testdata` and `_` directories. Each silent case of LA-8 does not run under `go test` |
| LA-9 | `law_optional_method_integration_test.go` | Wrong signature of each of the five names. Pointer, value and promoted methods. Ambiguous name at depth one and deeper. Law method that resolves the ambiguity. Type that embeds itself. Field with an optional name and no method. Field that hides an embedded method |
| LA-10 | `law_config_error_integration_test.go` | Message parts for each error. No passed status. No hook before the first run. `Given` runs and no action runs for a generator error. No shrink |

## Assumptions and open questions

Open items:

1. Documented limits ([Language limits](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#language-limits)), shared with `spec-reporting.md` and `spec-law-protection.md`: the library cannot detect two things. One is a law type that no `Test` function runs, so the test runner never gives it to the library. The other is a law that `go test ./laws/...` skips silently, in each case that LA-8 lists. The guide must state each case and that the exit code can be 0. Version 0.1 guards them only by approval.
2. Non-blocking: the specification can state that these names are Go syntax and not new shape parts: `In`, `Inputs`, `ActionDef`, `C`, `RejectAs`.
3. Closed: ADRs 0002 to 0005 are accepted.
4. Non-blocking: the specification owner confirms that Go removes only a `Law` suffix, so `LoginTest` gives `login_test`. If the owner does not confirm it, LA-7 and ADR 0002 must also remove a final `Test`.

Settled:

- The specification asks whether a language can require another location than `laws/`. For Go, `laws/` works.

APV:

1. Not an assumption any more: the module path is `github.com/quodlex/lexlegis-go`, and the minimum version is Go 1.26.
2. A panic or `runtime.Goexit` in any factory call is a configuration error, and a skip there means that the law did not run.
3. A result type other than exactly `error` is rejected, which avoids the typed nil error trap.
4. Parameter matching uses assignability with no conversion.
5. Not an assumption any more: the reflection call adapter works for method values and function literals. Unit 03.0 of [plan 03](../plans/plan-03-run-laws.md#unit-030-trial-can-change-the-design) trialled it.
6. Not an assumption any more: fixtures under `testdata` run with the `go test` line of ADR 0005. [Plan 02](../plans/plan-02-write-discover-laws.md#unit-022-declare-and-validate-prd-unit-a) records the trial.
7. A final `Test` in a type name stays in the law name.
8. An underscore in a type name stays, and the library adds no second one.

A compile check on 2026-12-04 covered the signatures and both examples. Unit tests now cover the behavior of unit A.
