# Changelog

All notable changes are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/). Until 1.0.0 the report schema and the rule set may change between minor versions; the report carries `schemaVersion`.

## [Unreleased]

### Added

- Read coverage.py JSON reports from `coverage.json` at the repository root or a file named by `--coverage` (#57).

## [0.3.1] - 2026-11-24

Maintenance release ([ADR 0006](docs/decisions/0006-code-rules-in-maintenance.md)): what has landed since 0.3.0, no new rules. The report is still `schemaVersion` 1, and every change to it is a field or text that was not there before.

### Added

- **Suppressions**: `.githealthcheck.yml` at the root of the repository (`version: 1`, then `suppress:` entries with `rule`, optional `path` and a required `reason`) marks matching findings as suppressed. A suppressed finding stays in the JSON, SARIF and Markdown reports with its reason, is listed apart in the text output, and no longer counts in the exit code; no metric or score changes. The file is read as untrusted input, as a strict subset of YAML with no dependency: a file that does not parse, an unknown key or rule, a missing reason or an empty `path` stops the scan with exit 2 and the line number, and a suppression that matches no finding is named in a warning on stderr. The Markdown findings heading says how many are suppressed (#59).
- The report's JSON Schema is published as [`schema/report.v1.json`](schema/report.v1.json) (JSON Schema 2020-12), and every report the tests produce is checked against it (#75).
- `githealthcheck explain <rule-id>` prints the rule's page, which is now built into the binary, and `githealthcheck explain` lists every rule ID with its title (ADR 0001, D25). The ID's case does not matter; an unknown ID exits 2 and lists the known ones (#55, #86).
- Generated-input benchmarks for clone finding, Git history parsing and Go fact extraction report time and allocations without network access (#70).

### Changed

- The GitHub Action uploads the SARIF with `github/codeql-action/upload-sarif` v4.39.3 (was v4.38.3) (#72, #82).

### Fixed

- GHC-CPLX-004 takes an `if err != nil { return nil }` block with a comment in it as meant, as it already did for an empty block and as its page advised: `return nil //nolint:nilerr // best effort` is no longer a finding. At the current tips of cli/cli and caddy this removes all 12 of the rule's findings, each of them commented so. A comment that marks unfinished work (`// TODO: handle the error`, `// FIXME`) is not taken as meant, in either block.
- Markdown job summaries identify the coverage report, its tracked status, format and commit-file counts, and the tool versions code was read with. Input text is escaped as literal Markdown.
- Python cognitive complexity counts a parenthesised `and`/`or` chain on its own when its opening parenthesis ends the line before, as it does when the parenthesis is on the same line.
- A repository without commits is described as such ("no commits yet") in the text and Markdown reports, instead of printing an empty commit.
- A tree record with an empty path is rejected when the commit's files are read.
- `--version` and `-version` print the version like `version`, and `scan -h` and `calibrate -h` exit 0 instead of 2 (#52).
- A suppression in `.githealthcheck.yml` is no longer called unused when its rule did not run: history stopped at `history_too_short` (a shallow clone) or `too_large`, the language it is about was not analysed (Python with no python3 on PATH), a file it covers did not parse or was skipped, or the rule's own metric is null (GHC-TEST-002 and 003 without a usable coverage report, GHC-CPLX-009 and 010 when the token streams were dropped). A user told that a valid entry is unused may delete it, and the finding comes back on the next full run (#83, #87).
- The go.mod readers drop a module path that is empty, a token of the go.mod syntax, or holds white space or control characters, so a broken go.mod gives fewer paths, not junk ones (#50, #84).

## [0.3.0] - 2026-10-25

Python is analysed next to Go, and the scores are no longer `null`: each metric scores its percentile among 15 well-known repositories of the language. The report comes as SARIF and Markdown too, and a GitHub Action runs the scan in CI. githealthcheck's own functions now stay under its complexity limits (GHC-CPLX-001 to 003); on its own repository it scores 5.2/10. JS/TS is still counted and not analysed, and architecture stays `null` (`not_implemented`).

### Added

- **Python** is analysed by the complexity family: GHC-CPLX-001 to 004 and 007 to 010, with Python's forms of each rule (an `except` that catches everything and does nothing for 004). The code is parsed with the `ast` and `tokenize` modules of the python3 on `PATH` (3.10 or later), never run; without one, Python is counted and reported as not analysed with the reason `tool_not_found` or `tool_too_old`. Cognitive complexity equals SonarSource's expected values on its own test file (25 functions), and cyclomatic complexity equals radon's on six repositories (37,993 functions, one difference). `scripts/py-oracle.sh` reruns both checks.
- **Python coverage**: the tests family reads coverage.py's Cobertura XML (`coverage.xml` at the root, or `--coverage`), with GHC-TEST-002 and 003 and `statement_coverage` equal to coverage.py's `line-rate`; `test_code_line_ratio` counts Python's test files (pytest's names, and `tests/` directories). Neither needs python3. GHC-TEST-001 stays Go-only.
- The report lists the tools code was read with (`inputs.tools`) and, for a language that was not analysed, why (`languages[].reason`).
- **Scores** for Go and Python (D35, [docs/calibration.md](docs/calibration.md)): each metric scores its percentile, 0 to 10, among 15 well-known repositories of the language (the corpus, `calibration/corpus.txt`, measured into `calibration/corpus.lock`, which is built into the binary); statement coverage scores X% as X/10. A family scores the mean of its metrics' scores (`metricScores`), and the overall score the mean of the scored families. `overall.calibration` names the language a repository was scored as. JS/TS stays `not_calibrated`, and a repository with less than half its code analysed is `low_analysed_share`. `--fail-under` now has a score to compare.
- `githealthcheck calibrate [--check]` measures the corpus at its pinned commits and writes or checks the lock; the Calibration workflow runs the check.
- **SARIF 2.1.0 and Markdown** (D36): `--format sarif|markdown`, and `--json`, `--sarif` and `--markdown <file>` to write more renderings of the same scan. SARIF has one result per finding on a file, `warning` for complexity and tests and `note` for history, with each rule's page as its help; findings on a directory or the whole repository, and those past 5,000 results, are counted in a notification. Markdown lists up to 200 findings and escapes every path and message.
- **GitHub Action** (`action.yml`): downloads the release it is pinned to, checks its checksum and build provenance, scans, uploads the SARIF to code scanning and writes the Markdown report to the job summary. Outputs `exit-code`, `verdict` and `score`; `fail-on` chooses when the step fails.

### Changed

- Minimum inputs: `smells_per_kloc`, `duplicated_line_share` and `test_code_line_ratio` need 1000 code lines, and `untested_package_share` 5 Go packages that declare functions; below that they are `null` (`insufficient_input`). A family that measures nothing keeps its findings and no longer makes the run incomplete (exit 3).
- Duplication (GHC-CPLX-009, 010) runs for each language on its own; the exception for Go files written once per platform applies to Go only.
- githealthcheck's own code was refactored to pass its own complexity rules: the share of its functions over GHC-CPLX-001's limit fell from 17% to under 1%, with every report on eight Go and Python repositories, the Sonar and radon checks and `calibrate --check` unchanged.

## [0.2.0] - 2026-10-24

The first release of the Go rewrite (ADR 0001). Go is analysed; other languages are counted. Three of the four families are implemented; architecture is `null` with the reason `not_implemented`, and scores stay `null` (`not_calibrated`) until the calibration corpus exists.

### Added

- `githealthcheck scan [--format text|json] [--coverage <file>] [-o <file>] [--timeout <d>] [--fail-under <0-10>] <path>` scans the commit at HEAD, offline, without running the repository's code. Exit codes: 0 clean, 1 findings, 2 error, 3 incomplete.
- **tests**: test-to-code line ratio, packages without tests (GHC-TEST-001), package coverage under 60% (GHC-TEST-002) and files no test runs (GHC-TEST-003), from an existing Go coverage profile.
- **history**: the truck factor of Avelino et al. (ICPC 2016), equal to the authors' tool, with one fix to it (`scripts/tf-oracle.patch`), on six repositories (GHC-HIST-001), and files whose authors have all stopped committing (GHC-HIST-002).
- **complexity**:
  - cognitive complexity over 15 (GHC-CPLX-001), functions over 90 lines of code (GHC-CPLX-002) and nesting over 4 (GHC-CPLX-003); cognitive complexity equals gocognit's on eight repositories (2,563 functions);
  - the smells of generated code: errors checked and then dropped (GHC-CPLX-004), imports the module does not provide (GHC-CPLX-005), functions nothing references (GHC-CPLX-006), commented-out code (GHC-CPLX-007) and placeholder bodies (GHC-CPLX-008);
  - duplication: blocks of 100 tokens or more repeated with renamed locals (GHC-CPLX-009) and functions with the signature and body of another (GHC-CPLX-010), with the metric `duplicated_line_share`.
- Every rule has a page under `docs/rules/` with its threshold and source, and a defect/clean fixture pair.
- The scan treats the repository as hostile: git runs with its configuration neutralised and an allowlist of commands, files are read through `os.Root` without following symlinks, and every input has a size bound.

### Changed

- The license is Apache-2.0, no longer MIT.

### Removed

- The Python version (0.1.0). It read no Go or Rust files yet printed scores.

[Unreleased]: https://github.com/Git-Hospital/githealthcheck/compare/v0.3.1...HEAD
[0.3.1]: https://github.com/Git-Hospital/githealthcheck/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/Git-Hospital/githealthcheck/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/Git-Hospital/githealthcheck/compare/v0.1.0...v0.2.0
