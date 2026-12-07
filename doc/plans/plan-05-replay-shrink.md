# Plan 05: Replay and shrink failures

**Status: Proposed.** Sequences the [replay and shrinking PRD](../specs/spec-replay-shrinking.md) (RS-1 to RS-8) with [ADR 0003](../adr/0003-own-generation-and-shrinking.md) and [ADR 0004](../adr/0004-verification.md).

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Build order: see [plan 01](plan-01-foundation.md#build-order-of-the-set). Needs 03.2, 04.1, 04.2 and 06.1.

## Scope

**In scope:** seed choice and validation, replay, one repeat, three shrinking passes, the run limit and `doc/guide/replay.md`.

**Out of scope:** replay from a file or JSON, saved failures, a seed option, per law seeds, shrink settings, and a promise of the shortest sequence.

## Assumptions this plan makes (flagged, not decided)

1. Root files `seed.go`, `repeat.go`, `shrink.go`. Seed parsing and the shrinker do no input or output. The shrinker gets a run function, so unit tests use a fake one.
2. The seed code replaces the minimum read of 03.2. No second reader remains.
3. Parse with `strconv.ParseUint(s, 10, 63)`.
4. The PRD APV rules for error type, smaller values and pass order are built as written.

## Unit 05.1: Seed and replay (PRD phase 1)

**Why first:** all later tests depend on a stable seed.

- `LEXLEGIS_SEED` validation with a lookup of the `os.LookupEnv` form, read after the `--law` and stop file checks and before the factory. New seed from `rand.Int64()`.

**Tests:** `seed_integration_test.go`, `replay_integration_test.go` for search runs. Unit table for parsing. A fixed sequence test on both Go versions.

**Observability and rollback:** a bad value names the variable and the accepted form. The seed is in every record.

**Acceptance:** RS-1 to RS-3 tests pass for search runs.

## Unit 05.2: Repeat and step record (PRD phase 2)

**Why second:** shrinking starts from a matching repeat.

- Record each input, a choice as its position. Same failure and error type, with recovery of a panicking `Unwrap` and a limit of 100 errors.
- One repeat through the one run function. Skip rules and evaluation points of RS-7.
- The phase 2 column of the PRD split table. The deferred "no repeat" assertions of plans 02 and 03, and the EX-8 rule that a repeat does not read `t.Failed()` for the run body.

**Tests:** `repeat_integration_test.go` and the phase 2 rows of `shrink_integration_test.go`. Unit tests for the error type table and the skip rule.

**Observability and rollback:** the added text says that the failure did not repeat.

**Acceptance:** the phase 2 criteria pass.

## Unit 05.3: Shrinking (PRD phase 3, high risk)

**Why here:** needs the repeat. The trial prototype had no conditions and no computed choices, so show those first with a creator step fixture.

- Block removal, value pass, lower two integers, in the order and arithmetic of the PRD. Distances are `uint64`.
- Rest of RS-4 and RS-7. The deferred "no shrinking" assertions of plans 02 and 03, and the same `t.Failed()` rule for candidates.
- If conditions or computed choices break the design, stop and change ADR 0003 first.

**Tests:** `shrink_integration_test.go`. Unit tests for block sizes, candidate order, bisection and pairs.

**Observability and rollback:** reason, message and steps come from one observed run.

**Acceptance:** phase 3 criteria pass, and two replays of a law that shrinks are equal.

## Unit 05.4: Limit and guide (PRD phase 4)

**Why last:** the guide states the final rules.

- At most 1000 candidate runs. Do not run an identical candidate again.
- `doc/guide/replay.md` with the points of RS-3 and the shrinking rules. Add it to the documentation index.

**Tests:** the limit fixture of RS-8 (`runs` 1002). Guide text check in `replay_integration_test.go`.

**Observability and rollback:** `runs` shows the work done. Revert.

**Acceptance:** RS-8 tests and the guide check pass.

After this plan, build 04.3.

### Result of units 05.1 to 05.4 (2026-12-05)

Built: `seed.go`, `repeat.go`, `shrink.go` and `doc/guide/replay.md`. The tests of RS-1 to RS-8 pass on Go 1.26 and 1.27, also with `-race`, except for the command criteria. The deferred "no repeat" and "no shrinking" assertions of plans 02 and 03 are added. Conditions and computed choices needed no design change, so ADR 0003 stays. The public API did not change.

One choice that the PRD did not state: after a configuration error in a repeat or a candidate, the record keeps the best failure so far, and the output shows it after the error. The PRD says so now (APV).

## Deferred assertions

The three assertions below are added (2026-12-05, units 06.2 to 06.4).

| Assertion | Added in | Test file |
| --- | --- | --- |
| Invalid seed: exit code 2 | 06.2 | `cmd/lexlegis/seed_test.go` |
| Invalid seed: no JSON file | 06.3 | `cmd/lexlegis/seed_test.go` |
| RS-3: same sequences with `--law` | 06.4 | `replay_integration_test.go` |

## Story and test file table

| Story | Integration test file | Built in | Complete after |
| --- | --- | --- | --- |
| RS-1 | `seed_integration_test.go` | 05.1 | 05.1 |
| RS-2 | `seed_integration_test.go`, `cmd/lexlegis/seed_test.go` | 05.1 | 06.3 |
| RS-3 | `replay_integration_test.go` | 05.1, 05.4 | 06.4 |
| RS-4 | `repeat_integration_test.go` | 05.2, 05.3 | 05.3 |
| RS-5 | `shrink_integration_test.go` | 05.3 | 05.3 |
| RS-6 | `shrink_integration_test.go` | 05.3 | 05.3 |
| RS-7 | `shrink_integration_test.go` | 05.2, 05.3 | 05.3 |
| RS-8 | `shrink_integration_test.go` | 05.4 | 05.4 |

## Conformance cases owned

| Case | Story | Test file |
| --- | --- | --- |
| Invalid seed | RS-2 | `seed_integration_test.go`, `cmd/lexlegis/seed_test.go` |

## Security review

`LEXLEGIS_SEED` is the only outside input, and it is validated. The seed is not a secret and the source is not cryptographic. Shrinking calls a faulty application up to 1001 more times, so effects that a reset cannot undo happen again. The guide says so. Recorded inputs stay in memory. The error walk has a limit, so a cycle ends.

## Compatibility and rollout

No users yet. After release, a change of draws, passes or chances changes what a seed gives, and the release notes must say so. The `go test` timeout also covers shrinking.

## Open items for the owner

1. PCG stability across Go versions, the 1 in 5 chance and the limit of 1000 are not measured.
