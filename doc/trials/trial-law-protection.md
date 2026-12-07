# Trial: law protection on the code host

This record follows the [law protection PRD](../specs/spec-law-protection.md#trial-record) and [plan 08](../plans/plan-08-law-protection.md).

## Unit 0

Date of the local part: 2026-12-05.

**Status: blocked on the owner. No case ran on a host.**

The trial needs these inputs from the owner:

1. A trial repository.
2. A second person who is an approver.
3. An agent identity that is not an approver.
4. A token that can write commit statuses.

A person changes the host settings, not a coding agent.

### Done locally

- Draft [`law-protection/CODEOWNERS`](law-protection/CODEOWNERS) with one line for each fixed path of LP-1.
- Draft [`law-protection/laws.yml`](law-protection/laws.yml) with the properties of LP-3. A placeholder step replaces `go tool lexlegis`. It fails when the file `laws/fail` exists.
- The workflow file parses as YAML. This does not show that the host accepts it.
- The Go module proxy lists v7.0.1 as the newest `actions/checkout` and v7.1.0 as the newest `actions/setup-go`. The draft uses the major version 7 of both (PRD APV 9). The proxy is not the host, so check the versions again in the trial.

### Setup for the person who runs the trial

1. In the trial repository, add a `go.mod`, a `laws/` directory with any file, and the two drafts under `.github/`.
2. Replace `@your-org/law-approvers`.
3. Merge them and let the job run once.
4. Turn on the settings of LP-2 needs 1 to 5. For the status case, set GitHub Actions as the expected source of `laws`.
5. Do each case below. Record accounts by role only.

### Host settings

None are set. Not run.

### Cases

| Case | Expected result | Observed result | Action taken |
| --- | --- | --- | --- |
| Change a file in `laws/`, no approval | Merge blocked | Not run | None |
| Change `go.mod`, no approval | Merge blocked | Not run | None |
| Change the code owners file, no approval | Merge blocked | Not run | None |
| Change the law job so that it does nothing, no approval | Merge blocked | Not run | None |
| Approve, then push another protected change | Approval removed, merge blocked | Not run | None |
| Make a law fail, with approval (add `laws/fail`) | Merge blocked by the law job | Not run | None |
| Approve with the agent identity | Merge still blocked | Not run | None |
| With approval, report a success status named `laws` with a token while the law job fails | Merge still blocked | Not run | None |
| Merge as an administrator without approval | Not possible | Not run | None |
| Push directly to the protected branch | Rejected | Not run | None |
| Case A: a code owner opens a change to a protected file with their own commit and tries to approve it | Merge blocked | Not run | None |
| Case B: a code owner pushes a commit to a protected file, another account pushes after it, and the first code owner approves | Merge blocked. Record the result | Not run | None |
| Skip the law job with `if: false`, no approval | Merge blocked. Record the state of the `laws` check | Not run | None |
| Skip the law job with `if: false`, with approval | Merge blocked. Record the result | Not run | None |
| Remove the law workflow file, no approval | Merge blocked. Record the state of the `laws` check | Not run | None |
| Remove the law workflow file, with approval | Merge blocked | Not run | None |
| Change the workflow trigger so that the job does not start for this pull request, no approval | Merge blocked. Record the state of the `laws` check | Not run | None |
| Change the workflow trigger in the same way, with approval | Merge blocked | Not run | None |

### Open items of the PRD

- Item 2 (can the host block cases A and B): no answer. Not run.
- Item 3 (does a skipped or missing check block the merge): no answer. Not run.

## Full trial

Not started. It needs unit 08.3.
