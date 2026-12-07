# Plan 01: Foundation (repository, module, CI)

**Status: Proposed.** Sequences the shared base for the seven PRDs in `../specs/`. It implements no PRD story.

Rules read: testing `LUXLDA`, architecture `OIXSHQ`.

This plan also holds the build order of the whole set. The other eight plans refer to it.

## Scope

**In scope:** the git repository, the Go module, a way to run Go in Docker, CI, and the package layout rules.

**Out of scope:** every PRD story. The nested modules `compattest/` ([plan 03](plan-03-run-laws.md)) and `dbtest/` ([plan 07](plan-07-database-adapter.md)). The README and the release ([plan 09](plan-09-conformance-release.md)).

## Build order of the set

The plan numbers name the topics. They are not a strict build order. The PRD phase tables need the order below. A unit name such as `06.1` means unit 1 of plan 06.

| Step | Units | Why here |
| --- | --- | --- |
| 1 | 01.1, 01.2 | Everything needs the module and CI |
| 2 | Early trials, in any order: 06.0, 07.0, 08.0 | They need no library code. 08.0 needs people and accounts from the owner. Their results can change a design |
| 3 | 02.1, then 03.0, then 02.2 | The trial of the call adapter needs the declaration types. The adapter needs the trial |
| 4 | 03.1, 03.2 | Generators, then the run loop with a minimum seed read and record write |
| 5 | 02.3, 03.3 | Declaration cases need the run loop |
| 6 | 06.1 | Records and `go test` output. Reset and replay need them |
| 7 | 04.1, 04.2 | Hooks and hook failures in the search |
| 8 | 07.1, 07.2, 07.3, then 04.5 (can also run after step 9 or 10) | The adapter needs no repeat, shrinking or command here. 04.5 needs the `dbtest/` module of 07.1 |
| 9 | 05.1, 05.2, 05.3, 05.4, then 04.3 | Replay and shrinking, then the hook rules in them |
| 10 | 06.2, 06.3, 06.4 | The command needs 05 |
| 11 | 02.4, 04.4, 04.6, 07.4, 08.1, 08.2 | All need the command |
| 12 | 09.1, 09.2, 09.3, then 08.3, then 09.4 | The full host trial needs the report guide of 09.2 and the public repository of 09.3 |

### Where the nine-phase order cannot be built as listed

1. Plan 02 cannot finish before plan 03. Its integration tests run real laws, so they need the run loop (unit C of the law authoring PRD).
2. The first part of plan 06 (records) must come before plans 04 and 05. The reset PRD unit 1 and the replay PRD phase 1 need reporting phase 1.
3. Plan 04 cannot finish before plans 05, 06 and 07. Reset units 3 to 6 need them.
4. Plans 02, 03 and 05 each hold assertions that wait for later plans. Each plan lists them.
5. Plan 07 does not depend on plan 05, or on plan 06 except unit 06.1, for units 07.0 to 07.3. One assertion of DB-1 needs plan 05. Unit 07.4 needs plan 06. So plan 07 can move before plan 05.
6. Plan 08 unit 0 can run at any time. Units 08.1 and 08.2 need plan 06. Unit 08.3 also needs units 09.2 and 09.3.
7. Plan 09 needs plans 01 to 07. Its release unit 09.4 also needs plan 08.

## Assumptions this plan makes (flagged, not decided)

1. CI is GitHub Actions in `.github/workflows/ci.yml` (the path is APV in the reporting PRD).
2. One script, `scripts/go.sh`, runs Go in a `golang:<version>` container as the current user. Local work and CI both use it.
3. CI sets `permissions: contents: read`, uses no secret and pins each action to a commit hash.
4. The default branch is `main`.

## Unit 01.1: Repository and module

**Why first:** no file can be built or tested without it.

- The owner or the builder runs `git init`. Nothing is initialized yet.
- `go.mod` with module `github.com/quodlex/lexlegis-go`, `go 1.26` and no `require` line (ADR 0002, ADR 0003).
- `doc.go` with the package comment of package `lexlegis`, so that `go test ./...` has a package.
- `.gitignore`.
- `scripts/go.sh <version> <module dir> <go arguments>`: sets `GOTOOLCHAIN=local`, `HOME` and `GOCACHE` to writable paths, mounts the repository and runs as a user that is not root. The reporting PRD needs a user that is not root for RP-8. A first argument of `gofmt` runs `gofmt`, so that CI can check the format. `GO_CPUS`, if set, limits the CPUs. The script refuses to run as root.

**Layout** (create each directory only in the plan that first needs it): root package `lexlegis`, `gen/`, `internal/draw/`, `internal/report/`, `cmd/lexlegis/`, `sqlreset/`, `compattest/`, `dbtest/`.

**Tests:** none beyond the build. There is no logic.

**Observability and rollback:** no runtime behavior. Revert the commit.

**Acceptance:** `scripts/go.sh 1.26 . test ./...` and the same with `1.27` pass.

## Unit 01.2: CI

**Why second:** every later unit is complete only when its tests pass on both Go versions.

- A matrix over Go 1.26 and 1.27 that calls `scripts/go.sh`.
- Steps: `gofmt -l` gives no file, `go vet ./...`, `go test ./...`, `go test -race ./...`. The race run needs cgo (APV: the `golang` image has it).
- Each later plan that adds a nested module adds its test step here.

**Tests:** a deliberately failing test on a branch makes the job fail. Check this once by hand, then remove it. The text check of the workflow is `cmd/lexlegis/ci_test.go` in plan 09.

**Observability and rollback:** the CI log. Revert the workflow file.

**Acceptance:** the job is green on both versions, and it ran as a user that is not root.

## Story and test file table

This plan owns no PRD story and no conformance case.

## Security review

CI runs the code of pull requests, also from strangers once the repository is public. The job has read-only permission and no secret, and does not use `pull_request_target`. Actions are pinned by commit hash. The script mounts only the repository. The repository must hold no private name, token or path. Unit 09.3 checks this before publication.

## Compatibility and rollout

No existing contract. If a Go image is not available, the job fails and nothing merges.

## Open items for the owner

1. Create the repository `quodlex/lexlegis-go`, private at first. Unit 01.2 needs it for CI. It becomes public in unit 09.3.
2. Licence: decided. The MIT licence is in `LICENSE`, with the same holder as `lexlegis-php`.
3. `lexlegis-spec` is the specification for every language, at `https://github.com/quodlex/lexlegis-spec`. Documents link to it there. Publish it before this repository becomes public, or the links break.
