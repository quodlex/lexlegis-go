# Testing rules (mandatory)

To deviate from a rule, write a new ADR first.

## Levels

- Unit tests cover pure logic, with no database.
- Integration tests run real laws through `go test` or the `lexlegis` command.
- Database adapter tests use PostgreSQL, MySQL and SQLite, not a fake driver.
- The [wallet case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/wallet.md) and the [behavior cases](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/behavior.md) are tests of this module. The wallet case runs in CI (continuous integration).

## PRD, user story and test

- A PRD states each requirement as a user story with Given, When and Then acceptance criteria.
- Each user story maps to at least one integration test.
- The plan has a table that maps each story to its test file.
- A phase is complete only when those tests exist and pass.

## Bug fixes

- Write a failing test first, then fix the bug.

---

**Verification tag:** `LUXLDA`
