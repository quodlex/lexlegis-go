# ADR: The lexlegis command and law discovery

## Status

ACCEPTED (2026-12-04)

## RACI

| Who | Role | RACI |
| --- | --- | --- |
| Project owner | Author and sole engineer | R, A |

## Context

`go test` returns 1 for a failed test, a failed build and a panic. It cannot give the [exit codes](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#exit-codes) of the specification. Each package runs in its own process, so one process cannot see all law names. `go run` turns the exit code 2 of a program into 1. `go tool` and a built binary keep it.

## Decision

### Discovery

Laws are in `_test.go` files under `laws/` at the project root. Each law has one `Test` function that calls `lexlegis.Run`. Go finds them. The library keeps no registry.

### Command

The command is `cmd/lexlegis` and uses only the standard library. The developer adds it with `go get -tool github.com/quodlex/lexlegis-go/cmd/lexlegis` and runs `go tool lexlegis`. The documentation never shows `go run`.

Options: `--json=<file>`, `--law=<name>` and `--timeout=<duration>`. The last one goes to `go test`. `--help`, an unknown option, a repeated option, an empty value or another argument gives exit code 2.

It runs, from the current directory:

```sh
go test -count=1 -p=1 -json -run= -skip= -failfast=false -list= -bench= -fuzz= [-timeout=D] ./laws/...
```

`-count=1` stops cached results. `-p=1` stops two packages from using one database at the same time. The other flags replace values from `GOFLAGS`. Trials on 2026-12-04 showed this for `-run`, `-skip`, `-failfast` and `-list`. `-bench=` is necessary because a passing benchmark has a `run` event and no end event.

### Records

The command creates a temporary directory and passes it in `LEXLEGIS_REPORT_DIR`. It passes the `--law` value in `LEXLEGIS_LAW`, and removes an inherited value of both. These two variables are internal. `Run` reads `LEXLEGIS_LAW` only when `LEXLEGIS_REPORT_DIR` is set.

With the directory set, each `Run`:

1. Creates one file with `os.CreateTemp`, writes the law name and the state `started`, and calls `t.Attr("lexlegis", <file name>)`. This links the test in the `go test -json` events to the file.
2. Checks the `--law` filter, then the stop file, then the seed. It adds the seed to the record before it calls the factory.
3. At the end, replaces the file with the final record: passed, failed, filtered or did not run. A configuration error gives did not run.

If `Run` cannot write a record or the stop file, it fails the test and calls `t.Attr("lexlegis-error", "record")`.

A trial showed that `go test -json` loses a large `t.Attr` value. For this reason, the attribute holds only the file name.

A law that `--law` does not select writes a `filtered` record and returns. It does not call `t.Skip`. The command still sees its name.

After a hook failure, `Run` creates a stop file in the directory, with `os.Link` so that the first writer wins. A later `Run` that finds it does not start and records did not run.

The command reads the record files that it finds in its directory. It never opens a path from a test attribute. On Unix it runs `go test` in its own process group and ends the group on an interrupt. The JSON file has mode 0600.

### Exit code

The command exits with 2 if any of these is true. Otherwise it exits with 1 if a law failed, and with 0 if not.

- No record of a selected law exists, or `--law` matches no law.
- Two records have the same law name.
- A record is `started` or did not run.
- A build fails, or `go test` cannot run.
- The events show a skipped test.
- A package or test failed, and no failed law record explains it.
- A test has a `run` event and no `pass`, `fail` or `skip` event.
- A failed package has no `FAIL` end line, or a passed package has no `PASS` line.
- An `attr` event has the key `lexlegis-error`.
- A `lexlegis` attribute names no record file of the directory, or a record cannot be read.
- A line of `go test -json` is not an event.
- `go test` fails and no failed law explains it.
- The command is interrupted.

### Code layout

- Package `lexlegis` in the module root, and package `gen`.
- `internal/draw` for generators, and `internal/report` for the record types that the core and the command share.
- `cmd/lexlegis`. `main` only calls a function that takes arguments, writers and the environment and returns the exit code.

## Consequences

- Plain `go test` gives its own exit codes, does not detect duplicate law names, writes no JSON and does not stop other laws after a hook failure. CI must use the command. The specification allows all of these as documented limits ([Language limits](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#language-limits)). The library must document them and their effect on the exit code.
- A law type that no `Test` function runs is invisible. So is a file that a build tag excludes. Approval of changes to `laws/` is the only guard.
- Each skipped test under `laws/`, also one that is not a law, gives exit code 2.
- If `go tool` cannot build the command, it exits with 1 and not 2. The specification allows this as a documented limit ([Language limits](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#language-limits)).
- A developer who runs laws with plain `go test` must add `-count=1`.
