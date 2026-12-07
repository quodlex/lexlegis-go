# Architecture rules (mandatory)

To deviate from a rule, write a new ADR first.

## Specification

- The module must follow the specification in `lexlegis-spec`, including its [shape](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#shape).
- If the module cannot follow a requirement, change the specification first.

## Boundaries

- The core must not import database code or an application framework.
- An adapter is optional and lives in its own package.
- A third-party library for sequence generation stays behind an interface that this project owns.

## Structure

- Use flat packages. Do not add layer folders such as `domain/` or `infrastructure/`.
- Dependencies point to the core. Commands and adapters import the core, and the core never imports them.
- Code that users must not import goes in `internal/`. A package in `internal/` does not import the root package.
- Declare a small interface in the package that uses it. Return concrete types.
- Pass dependencies, such as the random source, output writers and environment lookup, as arguments. Do not use mutable package variables or `init()`.
- Keep logic free of input and output where possible, so that a unit test can run it alone.
- `main` only calls a function that takes arguments and writers and returns the exit code.
- In tests, use the standard `testing` package, table-driven tests and hand-written fakes. Do not use a mock framework.

## Public API

- Keep the public API small.
- Each change to the public API needs an ADR.

## Simplicity

- Do not add an abstraction before a second real use exists.
- Do not add a dependency for a few lines of code.

## Environment

- Run Go in Docker.

---

**Verification tag:** `OIXSHQ`
