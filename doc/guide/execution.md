# How a law runs

[`laws.md`](laws.md) shows how to declare a law.

## What a pass means

A pass is not proof. It means only that the library found no failure.

## The search

By default the search has 500 runs of at most 20 actions each. Change the numbers with the methods `Runs` and `MaxActions`. A number below 1 is a configuration error. The library reads both once, before the first run.

Each run takes a new law from the factory, then calls `Given`, `Actions`, `Rejections` if the law has it, and `Check`. At each step the library selects one available action with equal chance, draws its inputs, calls it and calls `Check`. A run ends early if no action is available. This is not a failure. The search stops at the first run that fails. The library then repeats and shrinks the failure ([`replay.md`](replay.md)).

The library cannot reset package variables, singletons or stored data. Use hooks for this.

## Hooks

A law can have the methods `BeforeRun() error` and `AfterRun() error`. Each run calls the factory, `BeforeRun`, `Given`, the steps and checks, then `AfterRun`. `AfterRun` also runs after a failed run, a skip and a failed `BeforeRun`, so it must cope with a `BeforeRun` that stopped part way. A process that ends can prevent it.

A hook fails if it returns an error, panics, calls `runtime.Goexit`, skips the test or marks the outer test as failed. `Rejections` never accepts a hook error. A hook failure stops the law. The result is that the law did not run, and the output shows the hook failure before any failure of the run. The library cannot see a mark on a test that was already failed. Under the `lexlegis` command, each law that starts later also does not run. [`reset.md`](reset.md) lists what a reset does not undo.

The text of a hook error appears in the output. Do not put secrets in it.

## What the report shows

A failure shows the reason, message, seed, number of runs and each step with its inputs. The library encodes each input as JSON before the call, so it runs `MarshalJSON` and `MarshalText` of the value. A value that cannot be encoded shows as its Go type. A struct with no exported field shows as `{}`. Runes that cannot be printed are escaped. A report can hold secrets or personal data. The replay line names the `lexlegis` command.

Set `LEXLEGIS_SEED` to the seed of a report to replay it. [`replay.md`](replay.md) explains replay and shrinking.

## Cost and limits of the search

The defaults can mean 500 setups, 10000 action calls and 10500 checks. A failure adds up to 1001 runs for the repeat and shrinking, and the number of runs in a report counts them too. The default timeout of `go test` is 10 minutes and it applies. There is no timeout for each law.

Actions have real effects, so a law must use disposable state. Generated strings can hold control characters and NUL. If you call `t.Parallel` around a law, the risk is yours.

There are no weights and no custom generators. A low limit can hide a fault or make an action vacuous.

## Verifications

A verification is a call of `c.Verify`, `c.Errorf`, `c.Fail` or `c.FailNow`. `c.Log` and `c.Helper` are not verifications.

- `c.Verify(true, "")` records a pass. `c.Verify(false, "balance is %d", n)` records a failure, and the check continues.
- A passing `assert` call on `c` records nothing. Write `c.Verify(assert.Equal(c, want, got), "total")`.
- A failing `assert`, `require` or `gotest.tools` call on `c` fails the law with reason `check`.
- A passing `require` or `gotest.tools` call records nothing. After it, call `c.Verify(true, "")`.

`c` is safe for concurrent use. Call `FailNow`, also through `require`, only from the goroutine of the check, and wait for your goroutines before `Check` returns.

## Vacuous laws

A law fails with reason `vacuous` if no run accepted one of its actions, or if no check verified anything. The message names each such action and says what to do.

## Rejections

A rejection is an error that is correct behavior. `Rejections` lists them. An entry matches with `errors.Is`. `lexlegis.RejectAs[*MyError]()` matches with `errors.As`. Only an action can give a rejection. A rejected step counts toward `MaxActions`.

An error made with `errors.Join` is a rejection if any part matches, also when another part matches no entry.

## Errors, panics and exits

| Event | Result |
| --- | --- |
| A check records a failure | Reason `check` |
| `Given` or an action returns an error that is not a rejection | Reason `error` |
| A panic in project code of a run | Reason `error` |
| `runtime.Goexit` after a failure of `c` | Reason `check` |
| `runtime.Goexit` without a failure of `c` | Reason `error` |
| A panic or `runtime.Goexit` in the factory, `Runs` or `MaxActions` | Configuration error |

## Do not use the outer test

A law must not use the outer `*testing.T`. Use the `*lexlegis.C` of `Check`. The library handles some uses on a best effort basis: `Fatal` fails the law, a skip means that the law did not run, and a new failure mark fails the law with reason `error`.

The library cannot detect a new mark on a test that was already failed before `Run`. A data race under `go test -race` also marks the test as failed, so it fails the law.

## When the process ends

The library cannot report a law if the process ends. This happens after a panic in a goroutine that your application starts, `os.Exit` with a code other than 0, `log.Fatal` or the `go test` timeout. `go test` then fails the package, but shows no law report. The `lexlegis` command then exits with code 2 and shows the law name and seed. A call of `os.Exit(0)` in an action is different. It is a panic under `go test`, so it fails the law with reason `error`. An action that hangs ends only at the timeout. A goroutine that your application starts must handle its own panics.
