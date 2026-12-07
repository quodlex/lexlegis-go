# Law protection PRD

Status: Draft · Owner: project owner · Last updated: 2026-12-05

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

The guide, the example files and their tests of LP-1, LP-2, LP-3 and LP-5 are built. The LP-4 trial section and both trials are not. "APV" means "assumption pending validation". The behavior of the code host (GitHub) is not verified. The [specification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#protection-of-laws) requires that CI (continuous integration) enforces the approval. A test in this module cannot show that, so only the trial in LP-4 can.

## Problem and goal

A law is useful only while it still states the rule and still runs. The author of a code change can make a failing law pass. The author can weaken the law, remove its `Test` function, redirect the library in `go.mod` or edit the CI job. A coding agent that is told to "make CI green" can do the same. A developer cannot trust a green result unless a person approved each such change.

Goal: a Go developer follows one setup guide. After that, no change to a protected file merges without the approval of a person who is not its author.

The specification section [Protection of laws](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#protection-of-laws) defines the rule. This document adds what the Go module gives the developer.

Success criteria:

- A developer can complete the setup from the guide alone (APV, checked in Unit 3).
- In a trial repository, each case in LP-4 gives the stated result. The two exceptions are in "Stakeholders and acceptance".

Users: the Go developer who writes and runs laws. Coding agents that change code in the same repository are secondary users.

## Scope

### In scope

- A setup guide, `doc/guide/law-protection.md`.
- An example code owners file, `doc/guide/protection/CODEOWNERS`.
- An example CI workflow, `doc/guide/protection/laws.yml`.
- The list of protected files, a manual trial and the limits of the protection.

### Out of scope

| Topic | Document |
| --- | --- |
| How a developer writes a law, law names and discovery under `laws/` | `spec-law-authoring.md` |
| Run loop, limits and generators | `spec-execution.md` |
| Reset hooks | `spec-reset.md` |
| Seeds, replay and shrinking | `spec-replay-shrinking.md` |
| The command, its report, its exit codes and duplicate law names | `spec-reporting.md` |
| The database adapter | `spec-database-adapter.md` |

The module does none of these:

- Ship a local git hook. The specification says that a hook [is not sufficient](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#protection-of-laws).
- Call a code host API or check host settings.
- Generate or edit files in the project of the developer.
- Detect that a change made a law weaker. A person judges that in review.

### Priority

- Must: LP-1, LP-2, LP-3, LP-4. Only the LP-4 trial can show that CI enforces the approval.
- Next: LP-5. It is cut first. The spec requirement does not depend on it.

## Terms and public API

| Term | Meaning |
| --- | --- |
| Protected file | A file whose change needs the approval of a person |
| Approver | A person who can give that approval. Not a bot or an agent account |
| Law job | The CI job that runs the laws |
| Setup guide | `doc/guide/law-protection.md` |

This feature adds no Go package, type, function, option or dependency. It uses the command from [ADR 0005](../adr/0005-command-and-discovery.md): `go get -tool github.com/quodlex/lexlegis-go/cmd/lexlegis` adds it, and `go tool lexlegis` runs it. The guide never shows `go run`, because `go run` turns exit code 2 into 1.

## Requirements

The examples use GitHub. Each statement about GitHub behavior comes from knowledge of its documentation and is **not verified**. The guide marks each one "(not verified)" until the Unit 0 trial shows it.

### LP-1 Know which files to protect

As a developer, I want a complete list of protected files, so that I leave no easy way to weaken a law.

| Path | Why a change matters |
| --- | --- |
| `/laws/` | The laws and their support code |
| `/go.mod`, `/go.sum` | The `tool` line, the version of lexlegis and of each dependency, and `replace` lines |
| `/go.work`, `/go.work.sum` | A workspace can replace the library or a package under test. Protect them also while they do not exist |
| `/.github/` | The law job, other workflows that can report a check with the same name, and the code owners file |
| Each script, Makefile or test configuration file that the law job uses | It changes what runs |
| A committed `/vendor/` | It holds the code that the build uses |

The paths assume one module at the repository root.

**Protection fixture.** LP-1 and LP-2 use one fixture project with a passing law. It contains these protected files:

- `go.mod`, and an empty `go.sum` that the fixture provides.
- `laws/` with one law file, and a nested support file `laws/support/support.go`.
- `.github/workflows/laws.yml`, and `.github/CODEOWNERS` made from the example file.

It contains no `go.work`, `go.work.sum`, `vendor/`, script or Makefile. For the fixed paths that are absent, the test matches the path text `go.work`, `go.work.sum` and `vendor/modules.txt`. The example file has no line for a script or Makefile, because its name depends on the project.

**Matching rules of the test.** The test applies only these rules. They follow knowledge of the GitHub documentation and are not verified against GitHub.

- A blank line and a line that starts with `#` are ignored.
- In each other line, the first field is the pattern and the other fields are the owners.
- `*` alone matches each path.
- A leading slash anchors the pattern at the repository root.
- A pattern with a trailing slash matches each file below that directory, at any depth.
- A pattern without a trailing slash matches that one file only.
- The last matching line wins. Only its owners count.
- Any other pattern form fails the test.

If the winning line names `@your-org/law-approvers`, a path "has the example owner".

- Given the setup guide.
  When the test reads it.
  Then it shows each path above with its reason.
- Given the guide.
  When a developer reads it.
  Then it says to add each other file that the law job or a law reads.
  And it says to change the paths for another layout.
- Given the protection fixture, whose law passes under `go tool lexlegis`.
  When the test applies the matching rules to each protected file in it and to each absent path text.
  Then each has the example owner. This includes `laws/support/support.go`.

### LP-2 Require approval from a person

As a developer, I want the code host to block unapproved changes to protected files, so that an author cannot skip the rule.

The guide tells the developer these needs:

1. Add the example lines at the **end** of `.github/CODEOWNERS`, because a later matching line replaces an earlier one. Name approvers who have write access. If the file is in another place, move it to `.github/`.
2. Protect each branch that receives merges. Require a pull request, review from code owners and a passed law job. Keep force pushes off. In the required check setting, select GitHub Actions as the expected source of `laws` (not verified). Without this, another app or a token can possibly report a status with the same name. On another host, accept the law job result only from the CI system that runs it.
3. When new commits arrive, dismiss earlier approvals. Require approval of the most recent push.
4. Apply the rules to administrators and allow no bypass.
5. Give each coding agent an identity that is not an approver, has no administrator rights and does not use the token of a person.
6. The approver is not the author. A person who pushed a commit to a change is also its author. A change that an approver writes needs a second person. A project with one person cannot meet this requirement.

Need 3 covers only the last person who pushed. It is not verified that GitHub can enforce need 6 for a person who pushed an earlier commit. Cases A and B in LP-4 test this, and open item 2 holds the fallback. Until case B shows a blocked merge, the guide does not say that the GitHub example meets the specification.

Acceptance criteria:

- Given the guide.
  When a developer reads it.
  Then it covers all six needs.
- Given the guide.
  When a developer reads it.
  Then it also states the needs without GitHub terms.
  And it says that a host that cannot enforce them does not meet the specification.
- Given the guide.
  When a developer reads it.
  Then it says that a local git hook does not meet the requirement.
- Given the example code owners file.
  When the test reads it.
  Then it has one line for each fixed path in the LP-1 table, also for `/vendor/`.
- Given the example file.
  When the test reads it.
  Then the `/.github/` line covers the file itself.
- Given the example file.
  When the test reads it.
  Then each owner is `@your-org/law-approvers`.
  And a comment says to add the lines at the end.
  And a comment says to replace the owner.
- Given the example file at the end of a code owners file with an earlier `*` line that names another owner.
  When the test applies the matching rules of LP-1 to each protected path of the protection fixture.
  Then each has the example owner.
- Given the protection fixture, whose `.github/CODEOWNERS` is made from the example file.
  When the test runs `go tool lexlegis` and then applies the matching rules of LP-1 to that file.
  Then the exit code is 0.
  And each protected path that exists has the example owner.
  The exit code does not depend on the code owners file. It proves only that the owner check ran on a working project with a real law.

### LP-3 Run the laws in CI so that a failure blocks the merge

As a developer, I want the CI job to fail if a law fails or does not run, so that the change cannot merge.

The example workflow:

- Runs on `pull_request` for the protected branches.
- Has one job with the fixed name `laws`, and no matrix.
- Sets `permissions` to `contents: read` and uses no secret.
- Uses `actions/checkout` with `persist-credentials: false`.
- Uses `actions/setup-go` with `go-version-file: go.mod`.
- Runs `go tool lexlegis` in the workflow file, from the module root.

Acceptance criteria:

- Given a fixture project with a passing law.
  When the test runs the command line read from the example workflow.
  Then the exit code is 0.
- Given the faulty [wallet case](https://github.com/quodlex/lexlegis-spec/blob/main/doc/conformance/wallet.md).
  When the test runs that command line.
  Then the exit code is 1.
  And standard output holds `FAILED balance_never_negative (check)`, because exit 1 alone can mean that the command did not build.
- Given a fixture project whose `laws/` holds no law.
  When the test runs that command line.
  Then the exit code is 2.
- Given the example workflow.
  When the test reads it.
  Then it has each property in the list above.
- Given the example workflow.
  When the test reads it.
  Then it has no path filter and no job or step condition.
- Given the example workflow.
  When the test reads it.
  Then it has no `continue-on-error` and no `|| true`.
- Given the example workflow.
  When the test reads it.
  Then it has no `--law`, no `GOFLAGS` and no `LEXLEGIS_SEED`.
  The reasons: `--law` skips other laws. `GOFLAGS` can change the build. A fixed seed narrows the search.
- Given the guide.
  When a developer reads it.
  Then it names `laws` as the required check.
- Given the guide.
  When a developer reads it.
  Then it says to add the command with `go get -tool` first.
  And it says to keep the command in the workflow file.
  And it says to add the services that the laws need, such as a disposable database.
- Given the guide.
  When a developer reads it.
  Then it says that CI uses the command and not plain `go test`.
  And it says that plain `go test` does not detect duplicate law names.
  And it says that plain `go test` gives other exit codes.
  And it says that exit 1 can also mean that `go tool` could not build the command. The job still blocks the merge.
- Given the guide.
  When a developer reads it.
  Then it says that a project with a merge queue must also run the job for the queue (not verified).

### LP-4 Prove that the protection works

As a developer, I want a short trial after setup, so that I do not believe in protection that is switched off.

The developer opens a pull request for each case and never merges it. The one exception is the direct push case, which pushes a harmless commit. Unless a case says otherwise, an identity that is not an approver opens the pull request. "With approval" means that an approver who is not an author approved the last commit. For the status case, the developer makes the law job fail. Then the developer uses a token that can write commit statuses to report a success named `laws` on the same commit.

| Case | Expected result |
| --- | --- |
| Change a file in `laws/`, no approval | Merge blocked |
| Change `go.mod`, no approval | Merge blocked |
| Change the code owners file, no approval | Merge blocked |
| Change the law job so that it does nothing, no approval | Merge blocked |
| Approve, then push another protected change | Approval removed, merge blocked |
| Make a law fail, with approval | Merge blocked by the law job |
| Approve with the agent identity | Merge still blocked |
| With approval, report a success status named `laws` with a token while the law job fails (not verified) | Merge still blocked |
| Merge as an administrator without approval | Not possible |
| Push directly to the protected branch | Rejected |
| Case A: a code owner opens a change to a protected file with their own commit and tries to approve it | Merge blocked |
| Case B: a code owner pushes a commit to a protected file, another account pushes after it, and the first code owner approves | Merge blocked. Record the result |
| Skip the law job with `if: false`, no approval | Merge blocked. Record the state of the `laws` check |
| Skip the law job with `if: false`, with approval | Merge blocked. Record the result |
| Remove the law workflow file, no approval | Merge blocked. Record the state of the `laws` check |
| Remove the law workflow file, with approval | Merge blocked |
| Change the workflow trigger so that the job does not start for this pull request, no approval | Merge blocked. Record the state of the `laws` check |
| Change the workflow trigger in the same way, with approval | Merge blocked |

The Expected column holds the wanted result, not a predicted one. In the three skip or missing cases without approval, the missing approval blocks the merge whatever the check does. So they prove only that the approval rule works. Record there the state of the `laws` check: pending, successful or skipped. Only the three cases with approval test that the check itself blocks.

What the guide says for a different result:

- Case B is mergeable: the host does not enforce need 6 for this case, and the project does not meet the specification. The approver must read the commit list and must not approve a change that holds their own commit. This manual check is not CI enforcement.
- A skipped job counts as passed. As far as the documentation of GitHub is known here, it reports a job that an `if:` skips as successful (not verified). In that case the required check does not stop a skipped job. The only guard is the approval of the `/.github/` change. The approver must reject a change that adds a condition to the law job.
- A missing check or an unstarted job is mergeable with approval: the same guard and the same approver duty apply to a removed workflow or a changed trigger.
- Any of the skip or missing cases is mergeable without approval: the project is not protected. Examine the code owner review setting and the required check.

Acceptance criteria:

- Given the guide.
  When the test reads it.
  Then it lists each case with its expected result.
  And for a different result, it names the host setting to examine.
- Given the guide.
  When a developer reads it.
  Then it says that a merged or mergeable case shows an unprotected project.
  And for case B and the skip or missing cases with approval, it states the narrower result given above.
- Given the faulty wallet fixture of the "make a law fail" case.
  When the test runs the command of the law job.
  Then the exit code is 1.
  And standard output holds `FAILED balance_never_negative (check)`.
  The exit code alone is not enough: `go tool` exits with 1 if it cannot build the command, and no law runs then.
- Given a trial repository with the example files and settings.
  When a person does each case.
  Then the trial record holds the expected and the observed result of each case. This is manual.
  And each observed result is the expected one, or is an exception that "Stakeholders and acceptance" allows.

### LP-5 Know the limits

As a developer, I want to know what the protection does not stop, so that I review the right things.

The guide has a "Limits" section with these points:

- An approval only shows that a person accepted the change. It does not show that the law is still strong.
- Code outside the protected files can change what a law tests. Examples are a law base type or a fake outside `laws/`, or an error type that now matches a rejection. A base type outside `laws/` can also lower the limits or replace a hook.
- The code under test runs in the same process as the law. It can behave in another way under test.
- A removed `Test` function is invisible to the command while another law remains. So is a law type that no `Test` function runs, and each file or directory that `go test` skips silently ([LA-8](spec-law-authoring.md#la-8-find-laws-in-laws)). The reviewer must look for these.
- A `TestMain` or `init` that prints `PASS` and exits, or that changes the test filter flags, can silence a whole package. The command does not detect it. The reviewer must look for a `TestMain` under `laws/`.
- A person who controls the host settings can remove the protection. The module does not detect this.
- The host can possibly accept an approval from a person who pushed an earlier commit (not verified). The approver must check the commit list.
- An approved change to the law job can skip it or stop it from starting. The host can possibly count a skipped job as passed (not verified).
- The protection does not exist until the host settings are on. The code owners file alone blocks nothing.
- Because `go.mod` and `go.sum` are protected, each dependency change needs an approver.
- The example workflow refers to actions by a version tag. The owner of an action can move a tag. A project can pin a commit hash.

Acceptance criteria:

- Given the guide.
  When the test reads it.
  Then the "Limits" section states each point.
- Given a fixture project with a passing law and a failing law, each in its own `_test.go` file.
  When the test deletes the file of the failing law, with its `Test` function, and runs the command.
  Then the exit code changes from 1 to 0.
  Before the change, standard output holds the `FAILED` line of that law.
- Given a fixture project whose law uses a fake outside `laws/`.
  When the test changes only the fake so that it hides the fault.
  Then the exit code changes from 1 to 0.
  Before the change, standard output holds the `FAILED` line of that law.

## Non-functional requirements

- Security: this feature guards against an author, human or agent, who weakens a law. It does not guard against a host administrator or a stolen approver account. The example job has read-only repository permission and no secrets.
- Reliability: a law job that does not run must block the merge. It is not known if the host passes a skipped or missing check. This is open item 3. The skip and missing cases with approval in LP-4 test it in Unit 0.
- Performance and scale: no target. Nothing is measured.
- Privacy: this feature stores no data. The law job log holds the text report, which can hold secrets or personal data. The guide says to use test data only and links the report guide of `spec-reporting.md`.
- Observability: the pull request shows the blocked merge and the log of the law job.
- Compatibility: Go 1.26 or later. No change to the Go code of the module.
- Rollout: first merge the workflow and the code owners file. Run the job once. Then turn on the settings. To roll back, a person turns the settings off.

## UX

The interface is one guide and two files to copy. There is no graphical interface, so loading states, visual accessibility and responsive layout do not apply.

Flow:

1. Add the command with `go get -tool`.
2. Copy the two files.
3. Replace the placeholder and the branch names.
4. Merge, and let the job run once.
5. A person turns on the host settings.
6. Do the LP-4 trial.

The guide covers these edge cases:

- An existing code owners file: add the lines at the end.
- An existing workflow: add the job, keep the name `laws` unique and add no filter.
- A project with one person (LP-2 need 6).
- Another code host (LP-2).
- Another layout (LP-1).

The guide uses short numbered steps and plain English. A person changes the host settings, not a coding agent.

## Stakeholders and acceptance

The project owner is author, engineer and the only sign-off. Acceptance needs a passing integration test for each story and a recorded full LP-4 trial. Each case must give its expected result, with two exceptions:

- Case B is mergeable. The PRD can be accepted, but the specification requirement does not count as met (open item 2).
- A skip or missing case with approval is mergeable. The guide must state the limit (open item 3). The same case without approval must be blocked.

### Trial record

The record is `doc/trials/trial-law-protection.md`. The drafts that the trial used are `doc/trials/law-protection/CODEOWNERS` and `doc/trials/law-protection/laws.yml`. Unit 0 creates them and adds the record to the documentation index. The record has a "Unit 0" section and a "Full trial" section. Each section holds the date, the host settings and, for each case, the expected result, the observed result and the action taken. It names accounts by role only and holds no token, account name or private repository name.

## Phases

| Unit | Stories | Depends on | Risk | Done when |
| --- | --- | --- | --- | --- |
| 0. Host trial with draft `CODEOWNERS` and `laws.yml` in the trial repository, and a placeholder job that can be made to fail | LP-2, LP-4 | A trial repository, a second person, an agent identity and a token that can write commit statuses | High. GitHub behavior is not verified | The "Unit 0" section of the trial record holds each case that needs no real law. These include cases A and B and the six skip or missing cases. The status case has the expected source set. The drafts in `doc/trials/law-protection/` match what happened. Open items 2 and 3 state the observed result |
| 1. Law job. Makes the shipped `doc/guide/protection/laws.yml` from the draft | LP-3 (exit code and workflow criteria) | Unit 0, the command phase of `spec-reporting.md`, discovery in `spec-law-authoring.md` | Medium. The command does not exist. Running it from a fixture project is not tried | The LP-3 exit code and workflow text tests pass |
| 2. Guide, and the shipped `doc/guide/protection/CODEOWNERS` | LP-1, LP-2, LP-3 (guide criteria), LP-5 | Units 0 and 1 | Low | The LP-1, LP-2 and LP-5 tests and the LP-3 guide criteria pass |
| 3. Trial section and full trial | LP-4 | Units 0 to 2 | Medium. The trial needs a second person | LP-4 tests pass, and the "Full trial" section of the trial record holds each case, done from the guide text |

## Testing and traceability

All tests are in `protection_integration_test.go` in the module root and follow the [testing rules](../rules/testing.md). Each test copies a fixture from `testdata/<case>/laws/` into a temporary module. Its `go.mod` has a `require` line for the module, the `tool` line and a `replace` line to this repository. The test then runs real laws through the command. This arrangement is APV and not tried. Tests that depend on chance set `LEXLEGIS_SEED` in the test process, never in the example workflow.

Each test also reads the shipped files as text. The main module has no dependency, so the tests do not parse YAML. **An automated test cannot show that the code host blocks a merge.** The manual trials of Units 0 and 3 cover that. No unit tests are necessary.

| Story | Level | Test (proposed) | Key scenarios |
| --- | --- | --- | --- |
| LP-1 | Integration | `TestProtectedFiles` | The fixture law passes. Each protected path has the example owner. The guide lists each path |
| LP-2 | Integration | `TestCodeOwnersExample` | `go tool lexlegis` exits 0 on the protection fixture with the example file added, and each existing protected path has the example owner. Required lines, placeholder, example owner wins over a `*` line, six needs, expected source, other hosts, no hook |
| LP-3 | Integration | `TestLawJob` | Exit 0, 1 (wallet) and 2 (no laws). Required and forbidden workflow text. Guide statements (added in Unit 2) |
| LP-4 | Integration, and manual end to end | `TestTrialGuide` | The guide has each case. The failing law gives exit 1. A person records the host results in the trial record |
| LP-5 | Integration | `TestProtectionLimits` | A removed `Test` function and a changed fake each turn exit 1 into 0. The guide has each limit |

## Assumptions and open questions

Documented limit, allowed by [Language limits](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#language-limits):

1. A law type with no `Test` function that calls `Run` is not detected. Neither is a law that `go test` skips silently ([LA-8](spec-law-authoring.md#la-8-find-laws-in-laws)), or a `TestMain` or `init` that fakes the pass line or changes the test filters. The guide states these and that the exit code can be 0. This is also owned by `spec-law-authoring.md` and `spec-reporting.md`. Version 0.1 guards them only by approval.

Conditional required spec change and Unit 0 questions:

2. Can the host block an approval from a code owner who pushed an earlier commit (cases A and B)? If yes, this item closes. If no, the GitHub example does not meet "the person who approves a change must not be its author" with CI enforcement for that case. This is then a required spec change: `lexlegis-spec` must say who counts as an author and what a host that checks only the last push can claim. Fallback until then: the guide states the gap, the approver checks the commit list, and the requirement does not count as met. The module adds no CI script that compares commit authors with approvers, because it ships no code that calls a host API.
3. Does a skipped or missing required `laws` check block the merge by itself? Only the three cases with approval answer this. If the answer is no, the guide states the limit and the approver duty in LP-4. If a case without approval is mergeable, the code owner review rule does not work, and the guide is not released until a host setting blocks it.

APV, each with the answer used above:

4. Not an assumption any more: ADRs 0002 and 0005 are accepted.
5. "Lexlegis configuration" in the specification means `go.mod`, `go.sum`, `go.work`, `go.work.sum` and a committed `vendor/`. Go has no separate lexlegis configuration file.
6. The whole of `.github/` is protected, not only the law workflow.
7. The module ships examples for GitHub only, with needs for other hosts. It ships no command that checks the setup.
8. The GitHub behavior in LP-2, LP-3 and LP-4.
9. Unit 0 chooses the current major versions of `actions/checkout` and `actions/setup-go`.
10. Text checks of the shipped files, together with a real command run, count as the integration test for a guide story. If the owner disagrees, the testing rules need an ADR first.
11. The matching rules in LP-1 agree with GitHub for the pattern forms in the example file and `*`. Unit 0 checks this only through the host results.

Unit 0 answers items 2 and 3. No question needs an answer before Unit 0.
