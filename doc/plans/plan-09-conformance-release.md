# Plan 09: Conformance check and first public release

**Status: Proposed.** Sequences RP-11 and RP-12 of the [reporting PRD](../specs/spec-reporting.md) (unit 5) and the [wallet case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/wallet.md).

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Build order: see [plan 01](plan-01-foundation.md#build-order-of-the-set). Needs plans 01 to 07. Unit 09.4 also needs plan 08.

## Scope

**In scope:** the full wallet case, proof that CI runs every case, README, install and report guides, publication of the repository and the first tag.

**Out of scope:** new features, other code hosts, release automation and the [outside version 0.1](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#outside-version-01) list.

## Assumptions this plan makes (flagged, not decided)

1. The first tag is `v0.1.0`. See open item 2.
2. The release is a git tag made by hand. There is no release tool.

## Unit 09.1: Conformance and CI

**Why first:** nothing is released before the cases pass.

- `cmd/lexlegis/wallet_test.go`: faulty wallet (`check`, exit 1, last `withdraw` leaves -1), replay gives the same steps, corrected wallet passes (RP-2 deferred part).
- `ci_test.go`: the workflow runs all tests of the three modules on Go 1.26 and 1.27.
- A map in the test from each case name in the specification to its test file. The plans that own the cases are 02 to 06. CI cannot read the sibling repository, so the map is a list in this repository.

**Tests:** as above. Break one case on a branch once and see the job fail.

**Observability and rollback:** the CI log.

**Acceptance:** all 15 cases pass in CI on both versions.

Built: `cmd/lexlegis/ci_test.go`. `cmd/lexlegis/wallet_test.go` already held the deferred part of RP-2. The cases pass in Docker on Go 1.26 and 1.27. Not met: they did not run in CI, and no broken case was shown to fail the job, because there is no repository on a host.

## Unit 09.2: Documents

**Why second:** the documents show the behavior that 09.1 proved.

- `README.md`: what lexlegis is, a pass is not proof, installation, wallet example, command, secrets warning, CI must use the command. Never `go run`.
- `doc/guide/install.md` and `doc/guide/report.md` with every point of RP-12, RP-6 and the reporting documented limits. Include the limits of ADR 0004 and ADR 0005.
- Add the report guide link to `doc/guide/law-protection.md` and its check in `protection_integration_test.go` (needs 08.2).
- Add `install.md` and `report.md` to the documentation index. `README.md` links them.
- Check that the guides of plans 02 to 08 exist and are indexed.

**Tests:** `cmd/lexlegis/docs_test.go`: the install steps in a temporary module with a local `replace`, and guide examples that match fixtures.

**Observability and rollback:** none. Revert.

**Acceptance:** RP-12 tests pass.

Built: `README.md`, `doc/guide/install.md`, `doc/guide/report.md` and `cmd/lexlegis/docs_test.go`. The install test uses a local `replace`, because there is no release. The public API did not change.

## Unit 09.3: Make the repository public

**Why here:** unit 08.3 needs a public module. Publication cannot be undone, so the checks come first.

- Preconditions: units 09.1 and 09.2 are done, the licence file is present, a person read the tree and the full history for private names, paths and secrets, and links to the specification work for a public reader.
- Do not commit a list of private names to the repository.
- The owner makes the repository public. No tag yet.

**Tests:** from an empty module in Docker, `go get -tool` the command at the public commit.

**Observability and rollback:** none that is safe. A copy can exist after the repository is private again. Revoke any secret that leaked.

**Acceptance:** the person records the review, and the check above passes.

After this unit, build 08.3.

## Unit 09.4: First public release

**Why last:** a published tag cannot be taken back. The Go module proxy keeps it.

- Preconditions: all plans complete, including 08.3, and the review of 09.3 repeated for the commits since then.
- Tag `v0.1.0`.
- Release notes say that the specification is a draft, and that a later change of draws changes what a seed gives.

**Tests:** from an empty module outside the repository, in Docker, follow `install.md` against the published tag with no `replace`. The faulty wallet exits 1 and the fixed one exits 0.

**Observability and rollback:** a bad release gets a `retract` line and a new patch tag. Never move a tag.

**Acceptance:** the check above passes.

## Story and test file table

| Story | Integration test file | Built in | Complete after |
| --- | --- | --- | --- |
| RP-11 | `cmd/lexlegis/wallet_test.go`, `cmd/lexlegis/didnotrun_test.go`, `cmd/lexlegis/select_test.go`, `cmd/lexlegis/jsonpath_test.go`, `cmd/lexlegis/ci_test.go` | 09.1 | 09.1 |
| RP-12 | `cmd/lexlegis/docs_test.go` | 09.2 | 09.2 |

## Conformance cases owned

| Case | Story | Test file |
| --- | --- | --- |
| Wallet | RP-11 | `cmd/lexlegis/wallet_test.go` |

The other 14 cases belong to plans 02 (2), 03 (5), 04 (2), 05 (1) and 06 (4). RP-11 only checks that CI runs them.

## Security review

Publication is the main risk. A private name or secret in history stays public. A person reviews the tree and history in 09.3, before the repository becomes public. CI keeps read-only permission and no secret. Documents warn that reports can hold secrets and personal data, and that hooks and the adapter need a disposable database.

## Compatibility and rollout

First release, so nothing breaks. `v0` allows later API changes, each with an ADR. Go 1.26 is the minimum.

## Open items for the owner

1. Licence: decided (MIT, file `LICENSE`).
2. Confirm the tag `v0.1.0`.
3. The specification is at `https://github.com/quodlex/lexlegis-spec`. Publish it before this repository. The conformance cases are copied into this repository as fixtures, and no document decides how to detect drift from the specification.
4. The PRDs are Draft and their latest edits had no independent review. Decide if they need one before the build. The specification ADRs 0001 and 0002 are still PROPOSED.
