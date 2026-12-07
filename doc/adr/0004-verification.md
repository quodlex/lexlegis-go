# ADR: What a verification is

## Status

ACCEPTED (2026-12-04)

## RACI

| Who | Role | RACI |
| --- | --- | --- |
| Project owner | Author and sole engineer | R, A |

## Context

The [specification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#execution) fails a law as vacuous if its checks verify nothing in any run. The Go `testing` package has no count of assertions. In a trial on 2026-12-04, a passing `testify` assertion only called `Helper`, and a check that did nothing called no method.

## Decision

`Check` receives a `*lexlegis.C`. A verification is a call of `c.Verify`, or a failure through `c.Errorf`, `c.Fail` or `c.FailNow`. `c.Log` and `c.Helper` are not verifications.

- `c.Verify(true, ...)` records a passed verification. `c.Verify(false, ...)` records a failure with the message, and the check continues.
- `c.FailNow` records a failure and calls `runtime.Goexit`, as `testing.T` does.
- A check with a failure gives reason `check`. The message holds the failure messages and the log lines. Without a message it is `check failed`.
- The method set of `C` lets `testify` and `gotest.tools` assertions accept it. A passing assertion records nothing. The developer writes `c.Verify(assert.Equal(c, want, got), "balance")`. After a `require` or `gotest.tools` call, the developer calls `c.Verify(true, "")`.
- The vacuous message for a law with no verification says to use `c.Verify`.

### Errors, panics and exits

The library runs each hook and each run in its own goroutine, so that it can classify how the code ended.

| Event | Result |
| --- | --- |
| A check records a failure | Reason `check` |
| A panic in `Given`, `Actions`, a condition, a choice function, an action or a check | Reason `error`. A panic is never a rejection |
| `Given` or an action returns an error that is not accepted as a rejection | Reason `error`. A rejection counts only from an action |
| `runtime.Goexit` without a failure of `C` | Reason `error` |
| `FailNow` on the outer `*testing.T` (unsupported use, best effort) | As the row above |
| The outer test is skipped inside the law (unsupported use, best effort) | The law did not run |
| The outer test changes to failed during a run body of the search, and the run has no other failure | Reason `error`. This failure never matches a repeat |
| The outer test changes to failed during a hook, or a hook returns an error, panics or exits | Hook failure |

A law must not use the outer `*testing.T`. The library reads `t.Failed()` before and after each run body and each hook. It cannot see a new mark on a test that was already failed. `t.Failed()` is also true after the race detector reports a data race, so under `-race` a race fails the law.

## Consequences

- A developer who passes a bare assertion to `c` gets a vacuous failure, not a false pass.
- One rule covers every assertion library, with no dependency.
- A panic in a goroutine that the application starts kills the test process. The library cannot report that law as failed. The `lexlegis` command then exits with 2. The specification allows this as a documented limit ([Language limits](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#language-limits)). The library must document it.
