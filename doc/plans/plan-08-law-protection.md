# Plan 08: Protect laws from unapproved changes

**Status: Proposed.** Sequences the [law protection PRD](../specs/spec-law-protection.md) (LP-1 to LP-5) with [ADR 0005](../adr/0005-command-and-discovery.md).

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

Build order: see [plan 01](plan-01-foundation.md#build-order-of-the-set). **Unit 08.0 can run early, at any time after the owner supplies its inputs. Units 08.1 and 08.2 need plan 06. Unit 08.3 needs units 09.2 and 09.3.**

## Scope

**In scope:** `doc/guide/law-protection.md`, `doc/guide/protection/CODEOWNERS`, `doc/guide/protection/laws.yml` and two recorded trials.

**Out of scope:** git hooks, host API calls, file generation, and detection of a weaker law. No Go code in the module.

**Cut order:** LP-5 first.

## Inputs needed from the owner

1. A trial repository.
2. A second person who is an approver.
3. An agent identity that is not an approver.
4. A token that can write commit statuses.

## Assumptions this plan makes (flagged, not decided)

1. Unit 0 picks the current major versions of `actions/checkout` and `actions/setup-go` (PRD APV 9).
2. Text checks of shipped files with one real command run count as integration tests (PRD APV 10). See open item 2.

## Unit 08.0: Host trial (can change the design, can run early)

**State (2026-12-05): the drafts and the empty [trial record](../trials/trial-law-protection.md) exist. No case ran. The unit is blocked on the owner inputs.**

**Why first:** GitHub behavior is not verified. The guide cannot claim anything before this.

- Draft `doc/trials/law-protection/CODEOWNERS` and `laws.yml`, and a placeholder job that can be made to fail.
- A person runs each case that needs no real law, including cases A and B and the six skip or missing cases. Set the expected source for the status case.
- Record in `doc/trials/trial-law-protection.md`, section "Unit 0", with roles only. No token, account name or private repository name. Index it.
- A person changes host settings, not a coding agent.

**Tests:** manual.

**Observability and rollback:** the trial record. Turn the host settings off to roll back. Delete the token after the trial.

**Acceptance:** each case is recorded, the drafts match what happened, and the observed answers to PRD open items 2 and 3 are in the trial record. This plan does not edit the PRD. The owner updates it. If a case without approval is mergeable, stop. The guide is not released until a host setting blocks it.

## Unit 08.1: Law job

**Why here:** needs the draft, the command and discovery. Its assertions read the `FAILED` line, so it needs 06.3. The PRD phase table names only the command phase.

- Ship `doc/guide/protection/laws.yml` from the draft, with each property of LP-3.

**Tests:** `TestLawJob`: exit 0, 1 (wallet) and 2 (no laws), with required and forbidden text. The fixture is copied into a temporary module with `require`, `tool` and `replace` lines (APV, not tried). The test reads the command line from the workflow and runs only a line that equals `go tool lexlegis`.

**Observability and rollback:** the job log. Revert the example.

**Acceptance:** the exit code and workflow text tests pass.

### Result (2026-12-05)

Built: `doc/guide/protection/laws.yml` and `TestLawJob`. The command ran from a temporary module with `require`, `tool` and `replace` lines and no `go.sum`. The job has not run on a host.

## Unit 08.2: Guide and code owners file

**Why here:** the guide describes the results of 08.0 and the job of 08.1.

- The guide (LP-1, LP-2, LP-3 guide criteria, LP-5) and the example `CODEOWNERS`. Mark each host statement "(not verified)" unless 08.0 showed it. Until case B shows a blocked merge, do not claim that the specification is met.
- The guide must link the report guide, which unit 09.2 creates. Unit 09.2 adds the link and its check.
- Index the guide and add the guide statements to `TestLawJob`.

**Tests:** `TestProtectedFiles`, `TestCodeOwnersExample`, `TestProtectionLimits`. Matching rules of LP-1 are test code and fail on an unknown pattern form.

**Observability and rollback:** the guide. Revert.

**Acceptance:** LP-1, LP-2 and LP-5 tests and LP-3 guide criteria pass.

### Result (2026-12-05)

Built: `doc/guide/law-protection.md`, the example `CODEOWNERS`, `TestProtectedFiles`, `TestCodeOwnersExample` and `TestProtectionLimits`. Unit 08.0 did not run, so each host statement is marked "(not verified)" or names a need, and the guide does not claim that the specification is met. Unit 09.2 added the link to the report guide and its check.

## Unit 08.3: Trial section and full trial

**Why last:** a person follows only the finished guide. The trial job fetches the module, so unit 09.3 must be done.

- Add the LP-4 section to the guide. A person runs every case and records section "Full trial".

**Tests:** `TestTrialGuide`, then manual.

**Observability and rollback:** the trial record.

**Acceptance:** LP-4 tests pass and each case gives the expected result, or an exception that the PRD allows.

## Story and test file table

All tests are in `protection_integration_test.go` in the module root.

| Story | Integration test file | Built in | Complete after |
| --- | --- | --- | --- |
| LP-1 | `protection_integration_test.go` (`TestProtectedFiles`) | 08.2 | 08.2 |
| LP-2 | `protection_integration_test.go` (`TestCodeOwnersExample`) | 08.0, 08.2 | 08.3 |
| LP-3 | `protection_integration_test.go` (`TestLawJob`) | 08.1, 08.2 | 08.2 |
| LP-4 | `protection_integration_test.go` (`TestTrialGuide`), and manual | 08.0, 08.3 | 08.3 |
| LP-5 | `protection_integration_test.go` (`TestProtectionLimits`) | 08.2 | 08.2 |

## Conformance cases owned

None.

## Security review

The threat is an author, human or agent, who weakens a law or its job. The example job has `contents: read`, no secret and `persist-credentials: false`. It uses `pull_request`, so code from a fork gets no secret. Action tags can move, and the guide says that a project can pin a hash. The status trial token has write access to statuses only, is short lived and is never written to a file in the repository. The agent identity has no administrator rights. Known gaps are in the "Limits" section: code outside protected files, silent skips, `TestMain` tricks and host administrators.

## Compatibility and rollout

No Go code changes. Users roll out in this order: merge workflow and code owners file, run once, turn settings on. A merge queue needs the job for the queue (not verified).

## Open items for the owner

1. Supply the four inputs above.
2. Confirm that text checks count as integration tests for guide stories. If not, an ADR must come first.
3. If case B is mergeable, `lexlegis-spec` must say who counts as an author (PRD open item 2). That change is outside this plan.
4. Agree that the repository becomes public in unit 09.3, before 08.3, or name another way for the trial job to fetch the module.
