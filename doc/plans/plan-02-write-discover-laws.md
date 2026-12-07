# Plan 02: Write and discover laws

**Status: Proposed.** Sequences the [law authoring PRD](../specs/spec-law-authoring.md) (LA-1 to LA-10) with [ADR 0002](../adr/0002-public-api.md), [ADR 0003](../adr/0003-own-generation-and-shrinking.md), [ADR 0004](../adr/0004-verification.md) and [ADR 0005](../adr/0005-command-and-discovery.md).

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Build order: see [plan 01](plan-01-foundation.md#build-order-of-the-set). **Unit 02.3 needs plan 03 unit 2. The plan finishes only after units 05.3 and 06.3.**

## Scope

**In scope:** the public declaration API, names, validation, discovery in `laws/`, configuration errors and `doc/guide/laws.md`.

**Out of scope:** the run loop, draws and limits (plan 03), hook behavior (plan 04), repeat and shrinking (plan 05), duplicate names and the command (plan 06). There are no custom generators, weights, name override or second law directory.

## Assumptions this plan makes (flagged, not decided)

1. Root files: `law.go`, `action.go`, `name.go`, `validate.go`, `errors.go`. `gen/gen.go` and `internal/draw/`.
2. `gen.Generator` is an alias of `draw.Generator` (ADR 0002), so users can call any exported method or field of it. `draw.Generator` therefore has none. Package level functions in `internal/draw` give kind, value type, bounds, list and declaration fault. This adds no public API.
3. Validation is a function of declaration values that returns an error. It does no input or output.
4. The PRD marks several behaviors APV. This plan builds them as written.

## Unit 02.1: Declaration types

**Why first:** the trial in 03.0 and all validation need these types.

- `Law`, `ActionDef`, `Action`, `When`, `Inputs`, `In`, `RejectAs` signature, `gen.Int`, `gen.Bool`, `gen.String`, `gen.Choice`, as ADR 0002 gives them. `C` and `Run` can be stubs.

**Tests:** both examples of ADR 0002 compile (`go vet`).

**Observability and rollback:** none at run time. Revert.

**Acceptance:** the examples compile on Go 1.26 and 1.27.

## Unit 02.2: Declare and validate (PRD unit A)

**Why here:** the run loop of plan 03 calls this code. It needs the result of trial 03.0 for the call adapter.

- Name rule of LA-7, taken from the type argument `L`.
- Check of `L` and of factory results: nil, reused pointer, size zero (LA-1). Panic, `runtime.Goexit` and skip in the call before the first run.
- Optional method signatures and the reflection walk of embedded fields, with a visited set (LA-9).
- Validation of actions, inputs and generators (LA-2). The reflection call adapter, with assignability and no conversion.
- `When` and computed list evaluation (LA-4, LA-5), declaration identity between runs (LA-6), messages (LA-10).
- All reflection faults become configuration errors. Reflection must not panic.
- A trial from inside a fixture under `testdata` of the `go test` line of ADR 0005. Record the result in this plan. **If it fails**, stop and change ADR 0005 before plan 06.

**Tests:** table driven unit tests for the name rule, the embedded walk and every declaration fault.

**Observability and rollback:** every message starts with `lexlegis: configuration error:` and names the law, the action or method, and the expected form. Revert.

**Acceptance:** PRD unit A "Done when": unit tests pass for LA-1 factory checks, LA-2, LA-4, LA-5, LA-6, LA-7, LA-9 and LA-10, and the trial result is recorded.

### Result (2026-12-05)

Built. `Run` is still a stub that always fails the test. The run loop of unit 03.2 calls `inspectLaw`, `newLawValue`, `validate`, `sameDeclarations`, `available` and `invoke`. The integration tests of LA-1 to LA-10 wait for unit 02.3, so no story is complete yet.

The trial of the `go test` line passed on go1.26.11 and go1.27.4. It ran from a fixture directory under `testdata` in a copy of this module. The law packages in `laws/` and `laws/sub/` ran and imported a module package. Test files under `laws/testdata/` and `laws/_x/` did not run. The result was the same with `GOFLAGS` that set `-run`, `-list`, `-skip` and `-failfast`. ADR 0005 does not change.

## Unit 02.3: Run cases and guide (PRD unit C)

**Why here:** needs the run loop and the minimum report records of 03.2.

- Integration tests of LA-1 to LA-10 with fixtures under `testdata/<case>/laws/`. Reuse the child process helper that 03.2 adds. Do not write a second one.
- LA-8 needs no library code. `go test` finds the laws.
- `doc/guide/laws.md` with each topic that the PRD lists, including each silent case of LA-8 and that the exit code can be 0.
- Add the guide to the documentation index.

**Tests:** the table below. All are integration tests.

**Observability and rollback:** configuration error messages (LA-10). Revert.

**Acceptance:** the tests in the table pass, except the deferred assertions. The guide exists.

### Result (2026-12-05)

Built. The tests of LA-1 to LA-10 and `doc/guide/laws.md` exist, and the tests pass on Go 1.26 and 1.27, except for the deferred assertions. LA-8 was wrong about `vendor`: `go test ./laws/...` runs test files directly in a directory named `vendor` and skips only the directories inside it. The PRD and the guide now say so.

## Unit 02.4: Command assertions (PRD unit D)

**Why last:** needs the command of 06.2 and `--json` of 06.3.

- Add exit code and JSON assertions to the Condition and Changed declaration tests.

**Tests:** the same files.

**Observability and rollback:** as 02.3.

**Acceptance:** both cases match the specification in full.

### Result of unit 02.4 (2026-12-05)

Built. The Condition test asserts exit code 0 and the JSON law of the command. The Changed declaration test asserts exit code 2 and no JSON file. No code changed.

## Deferred assertions

A criterion counts as met only when its assertion passes. The assertions of units 04.1, 05.2 and 05.3 are added (2026-12-05).

| Assertion | Added in | Test file |
| --- | --- | --- |
| LA-3 and LA-9: promoted or law level `BeforeRun` and `AfterRun` are called | 04.1 | `law_state_integration_test.go`, `law_optional_method_integration_test.go` |
| LA-10: no hook before the first run | 04.1 | `law_config_error_integration_test.go` |
| LA-10: no repeat | 05.2 | `law_config_error_integration_test.go` |
| LA-10: no shrinking | 05.3 | `law_config_error_integration_test.go` |
| Condition case exit 0. Changed declaration case exit 2 and no JSON file | 02.4 | `law_condition_integration_test.go`, `law_identity_integration_test.go` |

## Story and test file table

| Story | Integration test file | Built in | Complete after |
| --- | --- | --- | --- |
| LA-1 | `law_declare_integration_test.go` | 02.2, 02.3 | 02.3 |
| LA-2 | `law_actions_integration_test.go` | 02.2, 02.3 | 02.3 |
| LA-3 | `law_state_integration_test.go` | 02.3 | 04.1 |
| LA-4 | `law_condition_integration_test.go` | 02.2, 02.3 | 02.4 |
| LA-5 | `law_values_integration_test.go` | 02.2, 02.3 | 02.3 |
| LA-6 | `law_identity_integration_test.go` | 02.2, 02.3 | 02.4 |
| LA-7 | `law_name_integration_test.go` | 02.2, 02.3 | 02.3 |
| LA-8 | `law_discovery_integration_test.go` | 02.3 | 02.3 |
| LA-9 | `law_optional_method_integration_test.go` | 02.2, 02.3 | 04.1 |
| LA-10 | `law_config_error_integration_test.go` | 02.2, 02.3 | 05.3 |

The factory panic or exit inside a run is a criterion of LA-1 that `limits_integration_test.go` of EX-5 tests (plan 03).

## Conformance cases owned

| Case | Story | Test file |
| --- | --- | --- |
| Condition | LA-4 | `law_condition_integration_test.go` |
| Changed declaration | LA-6 | `law_identity_integration_test.go` |

## Security review

A law is developer code with the same trust as a test. There is no untrusted input. The risk is a false pass. LA-6, LA-9 and LA-10 guard against it. The embedded type walk uses a visited set, so a self embedding type cannot loop. LA-8 lists files that `go test` skips silently. The guide states each one, and only approval (plan 08) guards them.

## Compatibility and rollout

New public API with no users. A later change needs an ADR. Names can change while the specification is a draft.

## Open items for the owner

1. PRD open item 4: the specification owner confirms that `LoginTest` gives `login_test`. This plan builds that.
2. PRD open item 2: the specification could state that `In`, `Inputs`, `ActionDef`, `C` and `RejectAs` are Go syntax. Not blocking.
