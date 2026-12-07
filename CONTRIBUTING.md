# Contributing

## Before you start

For a large change, open an issue first. To report a security problem, read [SECURITY.md](SECURITY.md) and do not open an issue. All contributors follow the [code of conduct](CODE_OF_CONDUCT.md).

You need Docker. You do not need a local Go. The project runs Go only in containers.

## Run the tests

`scripts/go.sh <go version> <module directory> <go arguments>` runs Go in a container as your user. The project supports Go 1.26 and 1.27.

```sh
scripts/go.sh 1.26 . vet ./...
scripts/go.sh 1.26 . test ./...
scripts/go.sh 1.26 . test -race ./...
scripts/go.sh 1.26 compattest test ./...
```

Format check:

```sh
scripts/go.sh 1.26 . gofmt -l .
```

The module `dbtest/` tests the database adapter on PostgreSQL, MySQL and SQLite, and needs Docker Compose:

```sh
GO_VERSION=1.26 UID_GID="$(id -u):$(id -g)" docker compose -f dbtest/compose.yaml run --rm go go test ./...
```

Stop the databases with the same variables and `down -v` in place of `run`. Before you open a pull request, run all of these on both Go versions, including the lint and vulnerability checks. Set `GO_CPUS` to limit the CPUs of a container.

## Coverage

SonarQube reads one profile, `coverage.out`. Some code is tested only through other modules and processes: `sqlreset` by `dbtest`, and the `lexlegis` command and the fixture laws by tests that run them as separate processes. `scripts/coverage.sh` runs all of these and merges their counters into `coverage.out` at the repository root:

```sh
scripts/coverage.sh 1.26
```

It needs Docker Compose, as `dbtest` does, and takes a few minutes. The tests see the output directory in `COVERAGE_DIR`. If it is not set, they build and run the command and the fixtures without coverage. The race fixtures count no coverage, because `-race` needs another counter mode. `coverage.out` and `.covdata/` are not committed. Show the result with `scripts/go.sh 1.26 . tool cover -func=coverage.out`.

## Lint and check for known vulnerabilities

The project uses golangci-lint and govulncheck, each at one pinned version. The lint rules are in `.golangci.yml`. Run both tools on each of the three modules (`.`, `compattest` and `dbtest`):

```sh
scripts/go.sh 1.26 . run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...
scripts/go.sh 1.26 . run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
```

For the other modules, write `compattest` or `dbtest` in place of the first `.`. The commands need network access to the Go module proxy and to the vulnerability database. They need no database server.

Fix each finding in the code. Do not weaken a test to silence a linter. A `//nolint:<linter> // <reason>` comment is allowed only if the code is right and the linter is wrong. It must name the linter and give the reason.

## Rules for a change

- Read the [architecture rules](doc/rules/architecture.md) and the [testing rules](doc/rules/testing.md). Follow them.
- Keep the public API small. A change to the public API needs an ADR (architecture decision record) in `doc/adr/`.
- The module follows the specification in the [`lexlegis-spec` repository](https://github.com/quodlex/lexlegis-spec), which is shared by all languages. If the module cannot follow a requirement, change the specification first.
- For a bug fix, write a test that fails first.
- A new requirement is a user story with Given, When and Then criteria, and each story has an integration test.
- Do not add a dependency for a few lines of code. The main module has no dependency.
- Add each new document to the [documentation index](doc/documentation_index.md).
- Add a line to [CHANGELOG.md](CHANGELOG.md) for each change that a user can see.
- Start the commit message with a type, such as `feat:`, `fix:`, `docs:` or `test:`.
- Write documents in plain English: short sentences, active voice, no contractions.
- Do not add private names, secrets or private paths. The project is public.

## Laws are protected

A person who is not the author must approve each change to a law in `laws/`. See [Protect your laws](doc/guide/law-protection.md).

When you contribute, you agree that your work has the [MIT licence](LICENSE).
