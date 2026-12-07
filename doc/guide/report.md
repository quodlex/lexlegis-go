# The command, reports and exit codes

**A report can hold secrets or personal data.** Messages, inputs and causes appear in the terminal, in CI (continuous integration) logs and in the JSON file. Use test data only.

## The command

Add it with `go get -tool github.com/quodlex/lexlegis-go/cmd/lexlegis` and run it at the module root with `go tool lexlegis`. It runs the laws under `./laws` with `go test`, with the same trust as `go test`. It runs one package at a time and does not use cached results.

| Option | Meaning |
| --- | --- |
| `--json=<file>` | Also write the JSON report to this file |
| `--law=<name>` | Run only the law with this name. The report and exit code cover only that law |
| `--timeout=<duration>` | The `go test` time limit of each package, such as `30m`. Without it, the `go test` default of 10 minutes applies, unless `GOFLAGS` sets another |

`--help`, an unknown or repeated option, an empty value and any other argument give exit code 2. No law runs then.

Set `LEXLEGIS_SEED` to replay a failure ([`replay.md`](replay.md)).

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | All selected laws passed |
| 1 | One or more laws failed |
| 2 | The laws did not run, in full or in part |

Code 2 wins over code 1. Standard error names each cause. Examples are no law found, an unknown `--law` name, two laws with one name, a configuration error, an invalid `LEXLEGIS_SEED`, a hook failure, a build failure, a skipped test under `laws/` (also one that is not a law), a failed test that no failed law explains, a record that cannot be written or read, and an interrupt.

A build failure, a skipped test or an unexplained failure under `laws/` gives code 2 also with `--law`.

## The text report

The report goes to standard output. It lists the laws in name order. Causes, usage and build output go to standard error. The report has no colour.

```text
FAILED balance_never_negative (check), seed 48213, 163 runs
  balance is -1
  1. withdraw(amount: 56)
  2. withdraw(amount: 29)
  3. withdraw(amount: 16)
  replay: LEXLEGIS_SEED=48213 go tool lexlegis --law=balance_never_negative

1 law: 0 passed, 1 failed. Exit 1.
```

- A passed law shows only its name, `PASSED`, seed and number of runs.
- A failed law shows the reason (`check`, `error` or `vacuous`), seed, runs, message, numbered steps and a replay line. A rejected step has the mark `(rejected)`.
- `runs` counts the runs that the search and shrinking started.
- With exit code 2, a law that did not run has the label `DID NOT RUN` and a cause. If it failed before it stopped, that failure follows. The summary says `Incomplete`, because other laws can be missing.
- A usage error or a rejected `--json` path gives no report, because no law ran.

Application output and `t.Log` lines of tests that passed or that a failed law explains do not appear. Use `go test -v` to see them.

## The JSON file

```json
{"spec":"0.1","laws":[{"name":"balance_never_negative","status":"failed","reason":"check","message":"balance is -1","seed":48213,"runs":163,"steps":[{"action":"withdraw","input":{"amount":56},"rejected":false},{"action":"withdraw","input":{"amount":29},"rejected":false},{"action":"withdraw","input":{"amount":16},"rejected":false}]}]}
```

- `status` is `passed` or `failed`. A passed law has no `reason`, `message` or `steps`.
- `steps` is `[]` if no step ran. `input` is `{}` for an action with no input.
- A seed or an integer input can be larger than 2^53. A JSON reader must keep it as an integer, not as a floating point number.
- With exit code 2 there is no JSON file.
- Before any law runs, the command removes an earlier lexlegis report at the path. Any other file, a directory or a symbolic link stays. No law runs then, and the code is 2. The parent directory must exist and be writable.
- Only the owner of the file can read it (mode 0600). A CI step that runs as another user cannot read it.

## Input values and escaping

The library encodes each input with `encoding/json`, without the HTML escape, before it calls the action. This runs the `MarshalJSON` and `MarshalText` methods of the value. A value that cannot be encoded shows as the name of its Go type. A struct with no exported field shows as `{}`, so give an action an identifier and not such a struct.

In the text that lexlegis formats, a character that cannot be printed is escaped, such as `\x1b`. Build output, relayed package output and output that your application or `go test` writes stay raw. They can hold terminal control sequences.

## Plain `go test`

Plain `go test` shows the failure report of each law, but:

- It exits with its own codes. A failed law, a configuration error, a hook failure and a build failure all give 1. It cannot give code 2 for them.
- It does not detect two laws with one name.
- It writes no JSON file.
- It does not stop other laws after a hook failure.
- It can show a cached result. Add `-count=1`.

CI must use the command.

## Limits

The [specification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#language-limits) allows these. Each line gives the effect on the exit code.

| Case | Effect |
| --- | --- |
| The test process ends before the library can report: a panic in a goroutine that your application starts, `os.Exit`, `log.Fatal` or the time limit | The command exits with 2 and names the law and seed. It cannot show the steps. A failure that was found is lost if the process ends during shrinking |
| Laws run without the command | Only the command gives these exit codes, unique names and the JSON file. Plain `go test` gives 1 or 0 |
| The test runner skips a law with no signal, such as a file that a build tag or a file name excludes ([`laws.md`](laws.md#where-laws-live)) | Not detected. The code can be 0 |
| The test runner never gives the law to the library: no `Test` function passes the law type to `Run` | Not detected. The code can be 0 |
| `go tool` cannot build or start the command, for example after a bad `replace` line | The code is 1, not 2. No `FAILED` block appears |
| A hook reports an error only through `t.Error` on a test that was already failed | Not detected. Later runs can use state that was not reset, and the code can be 1 and not 2 |
| A hook failure without the command, or with laws that already run in parallel (`t.Parallel`) | Other laws are not stopped. Under the command the code is 2. Under plain `go test` it is 1 |
| Project code imitates or changes the output or the filters of the test runner: a `TestMain` or `init` that prints `PASS` and exits with 0 without `m.Run`, or a `TestMain` that changes the test filter flags | Not detected. The code can be 0 |
| Output that looks like the end of a test run: your code writes a `FAIL` line while no test runs, and the process then dies between tests | The code can be 1 and not 2 |

Other limits:

- A package that fails outside any test after all its tests ended, such as a teardown in `TestMain` that exits with 1, can give 1 and not 2 if a law of that package failed.
- A failed test that links a failed law counts as explained, also if it failed for a second reason. The code is then 1.
- A data race under `go test -race` marks the test as failed, so it fails the law. The command does not use `-race` unless `GOFLAGS` sets it.
- A passing `require`, `assert` or `gotest.tools` call records no verification ([`execution.md`](execution.md#verifications)).
- A law must not use the outer `*testing.T`.
- On Windows, an interrupt can leave a test binary running. This is not tested.

Only approval of changes to `laws/` guards the cases that are not detected ([`law-protection.md`](law-protection.md)).
