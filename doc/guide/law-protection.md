# Protect laws from unapproved changes

A law is useful only while it still states the rule and still runs. This guide sets up your project so that no change to a protected file merges without the approval of a person who is not its author. The [specification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#protection-of-laws) sets the rule.

The examples use GitHub. No statement about GitHub behavior in this guide was tried on a host. Each one is marked "(not verified)". This guide does not claim that the GitHub example meets the specification, because the trial of that case did not run.

## What the host must do, on any host

- Require the approval of a person for each change to a protected file.
- The person who approves is not the author. A person who added a commit to the change is also an author.
- A new change after an approval removes the approval.
- CI runs the laws, and a failed or missing result blocks the merge.
- No one skips these rules, also not an administrator.
- A coding agent cannot approve.

A host that cannot enforce these needs does not meet the specification. A local git hook does not meet the requirement, because the author of a change can skip it.

## Files to protect

| Path | Why a change matters |
| --- | --- |
| `/laws/` | The laws and their support code |
| `/go.mod`, `/go.sum` | The `tool` line, the version of lexlegis and of each dependency, and `replace` lines |
| `/go.work`, `/go.work.sum` | A workspace can replace the library or a package under test. Protect them also while they do not exist |
| `/.github/` | The law job, other workflows that can report a check with the same name, and the code owners file |
| Each script, Makefile or test configuration file that the law job uses | It changes what runs |
| A committed `/vendor/` | It holds the code that the build uses |

Add each other file that the law job or a law reads. The paths assume one module at the repository root. Change them for another layout.

## Setup

1. Add the command: `go get -tool github.com/quodlex/lexlegis-go/cmd/lexlegis`.
2. Copy [`protection/laws.yml`](protection/laws.yml) to `.github/workflows/laws.yml`.
3. Add the lines of [`protection/CODEOWNERS`](protection/CODEOWNERS) to `.github/CODEOWNERS`.
4. Replace `@your-org/law-approvers` and the branch names.
5. Merge, and let the job run once.
6. A person turns on the host settings below.

To roll back, a person turns the settings off.

## Host settings

1. Add the example lines at the **end** of `.github/CODEOWNERS`, because a later matching line replaces an earlier one (not verified). Name approvers who have write access. If the file is in another place, move it to `.github/`.
2. Protect each branch that receives merges. Require a pull request, review from code owners and a passed law job. Keep force pushes off. The required check is `laws`. In the required check setting, select GitHub Actions as the expected source of `laws` (not verified). Without this, another app or a token can possibly report a status with the same name. On another host, accept the law job result only from the CI system that runs it.
3. When new commits arrive, dismiss earlier approvals. Require approval of the most recent push (not verified).
4. Apply the rules to administrators and allow no bypass (not verified).
5. Give each coding agent an identity that is not an approver, has no administrator rights and does not use the token of a person.
6. The approver is not the author. A person who pushed a commit to a change is also its author. A change that an approver writes needs a second person. A project with one person cannot meet this requirement. It is not verified that GitHub can enforce this for a person who pushed an earlier commit.

A project with a merge queue must also run the job for the queue (not verified).

## The law job

CI uses the command `go tool lexlegis`, not plain `go test`. Plain `go test` does not detect duplicate law names and gives other exit codes. Exit code 1 can also mean that `go tool` could not build the command. The job still blocks the merge (not verified).

Keep the command in the workflow file, not in a script. Add the services that the laws need, such as a disposable database.

The job log holds the text report, which can hold secrets or personal data. Use test data only. [`report.md`](report.md) describes the report, the exit codes and the limits of the command.

## Limits

- An approval only shows that a person accepted the change. It does not show that the law is still strong.
- Code outside the protected files can change what a law tests. Examples are a law base type or a fake outside `laws/`, or an error type that now matches a rejection. A base type outside `laws/` can also lower the limits or replace a hook.
- The code under test runs in the same process as the law. It can behave in another way under test.
- A removed `Test` function is invisible to the command while another law remains. So is a law type that no `Test` function runs, and each file or directory that `go test` skips silently ([`laws.md`](laws.md)). The reviewer must look for these.
- A `TestMain` or `init` that prints `PASS` and exits, or that changes the test filter flags, can silence a whole package. The command does not detect it. The reviewer must look for a `TestMain` under `laws/`.
- A person who controls the host settings can remove the protection. The module does not detect this.
- The host can possibly accept an approval from a person who pushed an earlier commit (not verified). The approver must check the commit list.
- An approved change to the law job can skip it or stop it from starting. The host can possibly count a skipped job as passed (not verified).
- The protection does not exist until the host settings are on. The code owners file alone blocks nothing.
- Because `go.mod` and `go.sum` are protected, each dependency change needs an approver.
- The example workflow refers to actions by a version tag. The owner of an action can move a tag. A project can pin a commit hash.
