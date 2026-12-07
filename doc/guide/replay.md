# How to replay a failure

[`execution.md`](execution.md) shows how a law runs.

## Seeds

Each execution of a law has a seed. The report of a law shows it, and also for a pass. Without `LEXLEGIS_SEED`, each law gets a new seed.

To replay, set `LEXLEGIS_SEED` to the seed of the report. The value holds digits only, from 0 to 9223372036854775807. Another value is a configuration error. Plain `go test` needs `-count=1`, or it can print a cached result.

```sh
LEXLEGIS_SEED=48213 go test -count=1 -run 'TestBalanceNeverNegativeLaw$' ./laws/...
```

Remove the variable after the work. A developer who leaves `LEXLEGIS_SEED` set tests the same sequences each time.

## What stays the same

A replay gives the same result only while these stay the same: the seed, the law and application code, the lexlegis version, `Runs`, `MaxActions` and the starting state of each run. After you fix a fault, the replay tests the new code, so the sequences can differ.

- A choice function must return a stable order. A function that reads a map must sort the keys.
- Application randomness, the clock and goroutine order can break replay.
- Use hooks to give each run the same stored state.

## Repeat

After a failure, the library runs the steps once more. If this repeat does not fail with the same reason and error type, the law still fails. The report then shows the first run, with the text "the failure did not repeat, so these are the original steps". Look for hidden state or randomness. A mark on the outer test never repeats.

## Shrinking

If the failure repeats, the library makes the steps smaller. It uses these passes, in this order, until a full round changes nothing:

1. Remove blocks of steps, large blocks first.
2. Make each value smaller. An integer moves towards zero, or towards the bound nearest to zero, and keeps its sign. A boolean becomes `false`. A string becomes shorter. A choice moves to an earlier position.
3. Lower two integers by the same amount. If the first integer is below zero, or below its bound nearest to zero, both go up instead. The second integer can move away from zero and change its sign.

A change is accepted only if it gives the same reason and error type. A step whose condition is false, or whose choice position no longer exists, does not run. The reason, message and steps of the report come from one run that the library saw. The result is not always the shortest one.

The library starts at most 1000 runs after the repeat. There is no setting.

## Cost

Each repeat and each shrinking run calls the factory, the hooks, `Given` and the application. Effects that a reset cannot undo happen again, up to 1001 times. The `go test` timeout also covers shrinking. If the process ends during shrinking, also by that timeout, `go test` shows no report, not even for the failure that was found.
