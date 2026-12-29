# GitHealthCheck

[![CI](https://github.com/Git-Hospital/githealthcheck/actions/workflows/ci.yml/badge.svg)](https://github.com/Git-Hospital/githealthcheck/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Git-Hospital/githealthcheck)](https://github.com/Git-Hospital/githealthcheck/releases)
[![License](https://img.shields.io/github/license/Git-Hospital/githealthcheck)](LICENSE)

A code health analyzer for Git repositories. It looks at tests and coverage, git history, complexity and duplication, and architecture and dependencies. Every number it prints is a measurement or `null` with a reason.

```console
$ go test -coverprofile=coverage.out ./...
$ githealthcheck scan --coverage coverage.out .
Languages
  go              117 files    14726 lines  analysed
  python           62 files     1561 lines  analysed
  shell             4 files      229 lines  not analysed

Families
  tests        score 7.0/10
    statement_coverage       89.4%  (from 28)  scores 8.9
    test_code_line_ratio     0.70  (from 126)  scores 2.1
    untested_package_share   0.0%  (from 12)  scores 10.0
  history      score null (history_too_short)
  complexity   score 5.4/10
    complex_function_share   0.5%  (from 409)  scores 10.0
    duplicated_line_share    2.6%  (from 76)  scores 1.7
    ...
  architecture score null (not_implemented)

Findings (13)
  GHC-CPLX-001  internal/lang/python/helper.py:368: File.tokens has cognitive complexity 16
  ...

Overall  6.2/10  (2 of 4 families measured)
  scored as go against 15 corpus repositories, 99% of the code analysed
```

That is this repository scanning itself at commit `3029e9b`, shortened. History is `null` because the repository has 43 commits and the family needs 50, and 12 of the 13 findings are the defect fixtures under `testdata/`, which are there on purpose.

**Status: v0.3.1. Go and Python are analysed and scored; JS/TS is counted.** The code rules are in maintenance mode, see [ADR 0006](docs/decisions/0006-code-rules-in-maintenance.md). The decisions and their reasons are in these records:

- [0001-go-rewrite.md](docs/decisions/0001-go-rewrite.md), the rewrite in Go;
- [0002-evidence.md](docs/decisions/0002-evidence.md), evidence, not scheduled;
- [0003-evidence-layer.md](docs/decisions/0003-evidence-layer.md), impact and the agent layer, not pursued for now;
- [0004-trust-ledger.md](docs/decisions/0004-trust-ledger.md), sealed predictions and protected tests, not pursued for now;
- [0005-checker-beside-agents.md](docs/decisions/0005-checker-beside-agents.md), a checker beside coding agents, not pursued except its precision method (C3);
- [0006-code-rules-in-maintenance.md](docs/decisions/0006-code-rules-in-maintenance.md), the code rules in maintenance mode.

The design is in [docs/architecture.md](docs/architecture.md), and the changes are in [CHANGELOG.md](CHANGELOG.md).

## Install

```sh
go install github.com/Git-Hospital/githealthcheck/cmd/githealthcheck@latest
```

or download an archive for Linux, macOS or Windows from the [releases](https://github.com/Git-Hospital/githealthcheck/releases) and check it with `gh attestation verify <archive> --repo Git-Hospital/githealthcheck`. It needs git 2.44 or later on `PATH`.

The earlier Python version is at tag [`v0.1.0`](https://github.com/Git-Hospital/githealthcheck/tree/v0.1.0). It is not maintained. On Go and Rust repositories it reads no files but still prints scores, so do not rely on its numbers.

## What works today

`githealthcheck scan [--format text|json|sarif|markdown] [--coverage <file>] [-o <file>] [--timeout <d>] [--fail-under <0-10>] <path>` scans the commit at HEAD. Go is analysed by every family, and Python by tests and complexity; other languages are counted. Python needs python3 3.10 or later on `PATH`, whose `ast` module parses the code (it is never run); without one, Python is reported as not analysed, with the reason. See the [exit-code paragraph](#exit-codes). Of the four families, three are implemented:

- **tests**: the test-to-code line ratio, the share of Go packages without a test file, and statement coverage read from an existing Go coverage profile or coverage.py XML or JSON report (`coverage.xml` or `coverage.json`) (the tool never runs your tests).
- **history**: the truck factor of Avelino et al. (ICPC 2016), checked against the authors' own tool, the share of files with a single author, and the share of files whose authors have all stopped committing. It works on every recognised language and needs the full history (not a shallow clone) and at least 50 commits.
- **complexity**: per function, cognitive complexity (SonarSource's count, checked against gocognit for Go and SonarSource's own test file for Python), cyclomatic complexity, length and nesting depth; and the patterns generated code leaves behind: errors checked and then dropped, imports of packages the module does not provide, functions nothing references, commented-out code and placeholder bodies; and duplication: blocks of 100 tokens or more repeated with renamed locals, and functions with the body of another.

Their rules are documented in [docs/rules](docs/rules), and `githealthcheck explain GHC-CPLX-001` prints a rule's page from the binary; `githealthcheck explain` alone lists the rules. Architecture is `null` with the reason `not_implemented`.

**Scores.** Each metric scores 0 to 10 by its percentile among 15 well-known repositories of the language ([docs/calibration.md](docs/calibration.md)): 7 means about the 70th percentile. Statement coverage scores X% as X/10. A family scores the mean of its metrics, and the overall score the mean of the scored families. Go and Python are calibrated; JS/TS gets `not_calibrated`. A metric below its minimum input (20 functions, 1000 code lines, 5 Go packages or 50 commits) is `null` and not scored.

`githealthcheck calibrate [--check]` measures the corpus at its pinned commits and writes, or checks, `calibration/corpus.lock`.

<a id="exit-codes"></a>

Exit codes: 0 clean, 1 findings, 2 error, 3 incomplete.

`--json`, `--sarif` and `--markdown <file>` also write those renderings of the same scan. SARIF 2.1.0 is for code scanning: findings that are not on one file (a repository's truck factor, a Go package without tests) are counted there but listed only in the JSON and Markdown reports.

The JSON report is the source of truth, and [`schema/report.v1.json`](schema/report.v1.json) describes it (JSON Schema 2020-12). Check `schemaVersion` first: it changes whenever a field changes meaning or disappears. Every score and metric is a number or `null` with a `reason`, never both.

### Suppressing a finding

A finding you have decided to keep is suppressed in `.githealthcheck.yml` at the root of the repository, with a reason (ADR 0001, D21):

```yaml
version: 1
suppress:
  - rule: GHC-TEST-001
    path: cmd/tool          # a file or a directory; leave it out for every finding of the rule
    reason: main only wires the other packages together
```

A suppressed finding stays in the JSON, SARIF and Markdown reports with its reason, is listed apart in the text output, and does not count in the exit code. Suppression never changes a metric or a score. The file is read as untrusted input: a strict subset of YAML (the keys above, comments, plain or quoted values, an entry's keys two spaces in from its `-`), at most 64 KiB and 1,000 suppressions. A file that does not parse, an unknown key or rule, a missing reason or an empty `path` stops the scan with exit 2 and the line number. A suppression that matches no finding, most often a mistyped path, is named in a warning on stderr.

## GitHub Action

```yaml
jobs:
  health:
    runs-on: ubuntu-24.04
    permissions:
      contents: read
      security-events: write # to upload the SARIF
      attestations: read # to check the release's provenance
    steps:
      - uses: actions/checkout@v7
        with:
          fetch-depth: 0 # history needs the full history
          persist-credentials: false
      - uses: Git-Hospital/githealthcheck@v0.3.1
        with:
          fail-under: "5"
```

The Action downloads the release it is pinned to, checks it against the release's checksums and build provenance, scans the checkout, uploads the findings to code scanning and writes the Markdown report to the job summary. Pinned to a commit SHA, it needs `version: v0.3.1` as well. It fails on errors and incomplete runs; `fail-on: findings` also fails on findings or a score under `fail-under`, and `fail-on: never` leaves the decision to the `exit-code`, `verdict` and `score` outputs. A pull request from a fork gets no `security-events: write`; set `upload-sarif: "false"` there. On a pull request, `.githealthcheck.yml` is read from the pull request's own tree, so a change can suppress its own findings: they stay in the reports with their reasons, but no longer count in the exit code, so `fail-on: findings` does not fail on them. The inputs are in [action.yml](action.yml). Linux and macOS runners.

## License

Apache-2.0. See [LICENSE](LICENSE).
