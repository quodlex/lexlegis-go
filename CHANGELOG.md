# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.0.0] - 2026-12-29

### Added

- Laws, actions, conditions and generators (`Int`, `Bool`, `String`, `Choice`)
- Search for a failing sequence, shrinking, and replay by seed with `LEXLEGIS_SEED`
- Reset hooks `BeforeRun` and `AfterRun`
- The `lexlegis` command, with text and JSON reports and exit codes 0, 1 and 2
- The `sqlreset` adapter for `database/sql`
- Guides for installation, laws, reset, replay, reports, the database adapter and law protection

[Unreleased]: https://github.com/quodlex/lexlegis-go/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/quodlex/lexlegis-go/releases/tag/v1.0.0
