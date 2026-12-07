# ADR: Own generation and shrinking engine

## Status

ACCEPTED (2026-12-04)

## RACI

| Who | Role | RACI |
| --- | --- | --- |
| Project owner | Author and sole engineer | R, A |

## Context

The library must generate sequences with conditions and with choices that the law computes during a run. A seed must repeat a sequence. Shrinking must accept only the same failure and start at most 1000 runs.

A trial on 2026-12-04 compared `pgregory.net/rapid` v1.3.0, `github.com/leanovate/gopter` v0.2.11 and a small own prototype on `math/rand/v2`.

- `rapid` has no fixed run length, no run limit for shrinking and no filter for reason and error type. Its seed for a run differs from the input seed.
- `gopter` generates the whole sequence before the run, so run time conditions and choices do not fit.
- The prototype found the wallet fault with each of 200 seeds. Its shrinker used at most 458 runs in those cases. The pass that lowers two values together mattered most. The prototype had no conditions and no computed choices.

## Decision

The module has its own generator and shrinker on the standard library. It adds no third-party dependency, so no interface for a generation library is needed.

### Random source

- One law execution uses one `rand.NewPCG(uint64(seed), 0)`. Every seed from 0 to 9223372036854775807 is ordinary.
- Without `LEXLEGIS_SEED`, the library takes a new seed for each law with `rand.Int64()`.
- The library maps `PCG.Uint64` to ranges with its own code, without bias. It does not use `IntN` or `Shuffle`. A test holds a fixed sequence for a fixed seed, so a change is visible.

### Values

| Generator | Value |
| --- | --- |
| `Int` | With a chance of 1 in 5, one of the distinct special values (both bounds, and zero if in range). Otherwise any value of the range. The code handles a range as wide as `int` |
| `Bool` | `false` or `true` |
| `String` | Valid UTF-8 of 0 to 32 characters. With a chance of 1 in 5, the empty string. Characters are mostly printable ASCII, with a fixed small set of other and control characters |
| `Choice` | One entry of the list |

The chances and the string rules are design choices. No measurement supports them.

### Runs

At each step the library evaluates every condition. For each action whose condition is true, it computes each choice list. It selects one available action with equal chance, then draws each input in order. A run takes `MaxActions` steps unless it fails or no action is available.

### Shrinking

The library records each input. A choice is recorded as its position in the list. A candidate is a list of recorded steps. It runs through the same code as a search run. The library skips a candidate step if its action is not available or its position is outside the list. The candidate result holds only the steps that ran.

The library first runs the recorded steps once. If reason and error type match, it shrinks with these passes, in this order, with no random choice:

1. Remove blocks of steps, large blocks first.
2. Make each value smaller. An integer moves towards zero, or towards the bound nearest to zero. A boolean becomes `false`. A string becomes shorter. A choice moves to an earlier position.
3. Lower two integers by the same amount.

It repeats the passes until one full round changes nothing, or until it started 1000 candidate runs. It accepts a candidate only if the reason is the same and, for `error`, the error type is the same, and the candidate is smaller. The error type is the list of dynamic types of the error and the errors that it wraps. A panic is a different type from a returned error. The walk recovers a panic of `Unwrap` and visits at most 100 errors.

## Consequences

- The project owns and tests the generator and the shrinker.
- A seed gives the same sequence only with the same library version, law code and stored state. A function for a choice must return a stable order.
- The result is not always the shortest sequence.
- A later change of draws, passes or chances changes what a seed gives. The release notes must say so.
