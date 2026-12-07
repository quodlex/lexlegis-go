# Reset state between runs

A law runs many times. State that one run leaves behind can make a later run fail or pass for the wrong reason, and a seed can stop repeating a failure. The [specification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#reset) sets the rules for a reset.

A law can have the methods `BeforeRun() error` and `AfterRun() error`. [`execution.md`](execution.md#hooks) shows when they run and when a hook fails. For rows in a SQL database, see [`database.md`](database.md).

## What a reset does

- The core resets nothing outside the new law value that the factory gives. Hook code does all other reset. A factory that shares a pointer, map or variable shares its state.
- Hooks run for every run, also in shrinking and replay, so a slow hook costs more.
- `AfterRun` runs after a failed `BeforeRun`. It must cope with a `BeforeRun` that stopped part way.
- A typed nil pointer returned as `error` is a non-nil error, so it is a hook failure.

## Rules for a hook

- A hook must report a problem by its returned error. A hook must not use the outer `*testing.T`. A `t.Error` in a hook is a hook failure, but not if the test was already failed. `FailNow` and `SkipNow` in a hook are unsupported.
- A hook must not depend on the goroutine of another part of the run.
- A hook that blocks is not stopped by the library. The `go test` time limit ends the process.
- Hooks can destroy data. The library does not check which database a hook uses. Use a disposable database.
- A hook error can hold application data or credentials. The library shows its text as the application wrote it, for example in CI logs. Do not put secrets in a hook error.

## When a hook fails

The law stops and did not run. Under the command, each law that starts later also does not run, and the exit code is 2. Under plain `go test`, other laws continue after a hook failure. Under the command, laws that already run in parallel also continue.

## Shared hooks

Write a reset once on a type and embed that type in each law. A law that declares its own hook must call the embedded one. Two embedded hooks at the same depth are a configuration error.

The library does not detect these four cases, and no error appears:

- A law, or a type between the law and the embedded type, declares a hook and does not call the embedded one. The embedded reset does not run.
- Two embedded types have the same hook name at different depths. Go uses the shallower one. The deeper reset does not run.
- A hook name is misspelled. The method never runs.
- A field of a function type has a hook name and no method of that name exists at any depth. The library never calls the field.

## What remains after a run

| Remains after a run | What you can do |
| --- | --- |
| Sent HTTP requests, email, jobs on a queue | Replace the client or queue with a fake, or clear it in a hook |
| Package variables, singletons, environment variables | Restore them in a hook |
| In-process caches and external caches | Create a new one or clear it in a hook |
| Files | Delete or recreate them in a hook |
| Goroutines, timers and background workers that a run started and that still run in later runs. They can change stored state after `AfterRun` and break reset and replay | Stop them and wait for them in `AfterRun` |
| Writes that the application commits, or that use another connection | Use another isolation method. See the [open question](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#open-questions) |
| Statements that commit implicitly, and sequences that a rollback does not return (this depends on the database) | Recreate the database or do not depend on ID values |
| The real clock and the random numbers of the application | Inject a clock and a random source |
| Anything after a process ends: unrecovered panic in an application goroutine, `os.Exit`, `log.Fatal`, test time limit, kill | Clean the state in `BeforeRun` |

## Documented limits

1. Plain `go test` cannot stop other laws after a hook failure. It also cannot exit with code 2. It exits with code 1. The command exits with code 2 and stops laws that start later, but laws that already run in parallel (`t.Parallel`) continue to their end.
2. A panic in an application goroutine, `os.Exit`, `log.Fatal` or the test time limit ends the process. The library then cannot call `AfterRun`. Under the command the exit code is 2.
3. A `t.Error` mark in a hook on a test that was already failed is not detected. The library then does not stop, later runs can use state that was not reset, and the command can exit with 1 and not 2. The test still does not pass.
