# Documentation index

| File | Read it when |
| --- | --- |
| [`../CONTRIBUTING.md`](../CONTRIBUTING.md) | You prepare a change or a pull request |
| [`../CHANGELOG.md`](../CHANGELOG.md) | You make a change that a user can see |
| [`../SECURITY.md`](../SECURITY.md) | You handle a security report |
| [`../CODE_OF_CONDUCT.md`](../CODE_OF_CONDUCT.md) | You handle a conduct report |
| [`../SUPPORT.md`](../SUPPORT.md) | You answer a question about where to get help |
| [`rules/architecture.md`](rules/architecture.md) | Before you write or change code |
| [`rules/testing.md`](rules/testing.md) | Before you write code, a PRD or a plan |
| [`guide/install.md`](guide/install.md) | You change installation steps or the first example |
| [`guide/laws.md`](guide/laws.md) | You declare laws or change what users read about declarations |
| [`guide/execution.md`](guide/execution.md) | You change how laws run, or what users read about it |
| [`guide/replay.md`](guide/replay.md) | You change seeds, replay or shrinking, or what users read about them |
| [`guide/report.md`](guide/report.md) | You change the command, reports or exit codes, or what users read about them |
| [`guide/reset.md`](guide/reset.md) | You change hooks, or what users read about the limits of a reset |
| [`guide/database.md`](guide/database.md) | You change `sqlreset`, or what users read about it |
| [`guide/law-protection.md`](guide/law-protection.md) | You change the protection of `laws/` or its example files |
| [`adr/0001-database-reset-in-layers.md`](adr/0001-database-reset-in-layers.md) | You work on reset hooks or a database adapter |
| [`adr/0002-public-api.md`](adr/0002-public-api.md) | You work on the public API, law names or declarations |
| [`adr/0003-own-generation-and-shrinking.md`](adr/0003-own-generation-and-shrinking.md) | You work on generators, runs, seeds or shrinking |
| [`adr/0004-verification.md`](adr/0004-verification.md) | You work on checks, failures, panics or vacuous laws |
| [`adr/0005-command-and-discovery.md`](adr/0005-command-and-discovery.md) | You work on the command, discovery or exit codes |
| [`adr/0006-database-sql-adapter-api.md`](adr/0006-database-sql-adapter-api.md) | You work on the database adapter |
| [`specs/spec-law-authoring.md`](specs/spec-law-authoring.md) | You work on law declarations, names or discovery |
| [`specs/spec-execution.md`](specs/spec-execution.md) | You work on generators, the run loop, rejections, verification or vacuity |
| [`specs/spec-reset.md`](specs/spec-reset.md) | You work on hooks or hook failures |
| [`specs/spec-replay-shrinking.md`](specs/spec-replay-shrinking.md) | You work on seeds, replay or shrinking |
| [`specs/spec-reporting.md`](specs/spec-reporting.md) | You work on records, reports, the command, exit codes or CI |
| [`specs/spec-database-adapter.md`](specs/spec-database-adapter.md) | You work on the `sqlreset` package |
| [`specs/spec-law-protection.md`](specs/spec-law-protection.md) | You work on the protection of `laws/` |
| [`plans/plan-01-foundation.md`](plans/plan-01-foundation.md) | You set up the module or CI, or need the build order of all plans |
| [`plans/plan-02-write-discover-laws.md`](plans/plan-02-write-discover-laws.md) | You build law declarations and discovery |
| [`plans/plan-03-run-laws.md`](plans/plan-03-run-laws.md) | You build generators and the run loop |
| [`plans/plan-04-reset.md`](plans/plan-04-reset.md) | You build the reset hooks |
| [`plans/plan-05-replay-shrink.md`](plans/plan-05-replay-shrink.md) | You build seeds, replay and shrinking |
| [`plans/plan-06-command-reports.md`](plans/plan-06-command-reports.md) | You build records, the command and reports |
| [`plans/plan-07-database-adapter.md`](plans/plan-07-database-adapter.md) | You build the `sqlreset` package |
| [`plans/plan-08-law-protection.md`](plans/plan-08-law-protection.md) | You build the protection guide and trials |
| [`plans/plan-09-conformance-release.md`](plans/plan-09-conformance-release.md) | You check conformance or release |
| [`trials/trial-sqlreset.md`](trials/trial-sqlreset.md) | You build `sqlreset` or ask why it does not use go-txdb |
| [`trials/trial-law-protection.md`](trials/trial-law-protection.md) | You run or read the trials of law protection |

Guides for users go in `guide/`, PRDs go in `specs/`, plans go in `plans/` and trial records go in `trials/`.
