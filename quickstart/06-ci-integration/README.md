# Step 6 — CI Integration

Run reqmd in CI for validation gates and structured reports.

## The gate: `check --strict`

```sh
reqmd check --strict requirements/
```

By default only ERROR-level findings exit 1: a broken reference, an unknown coverage source, an untraced requirement, missing downstream coverage, and a dangling `upstream.sources` entry are WARNINGs, so a half-assembled or half-linked tree exits 0. `--strict` turns any WARNING into exit 1, which is what you want as a gate. `--json` records the mode as `"strict": true` in the summary.

Run it on the **assembled tree** — the root that contains every document directory, submodules included. A trace reference is resolved against the tree you hand to `reqmd check`, so a check on one document directory cannot validate the chains that leave it: the run either fails on references that exist elsewhere in the repo, or passes while proving nothing about the chain. Narrow what you *report* with `--filter`; never narrow the root.

## JSON validation report

```sh
reqmd check --json 02-trace-your-spec/
```

Produces a structured JSON report with per-requirement pass/fail and trace
check results:

```json
{
  "version": 1,
  "exit_code": 0,
  "summary": {
    "total": 5,
    "valid": 5,
    "invalid": 0,
    "parse_errors": 0,
    "warnings": 1
  },
  "documents": [...],
  "parse_errors": []
}
```

The `exit_code` field mirrors the process exit code: `0` (all valid), `1`
(validation errors), `2` (parse error). The example above is a non-strict run,
which is why `warnings: 1` still reports `exit_code: 0`; add `--strict` and the
same tree exits 1 with `"strict": true` in the summary.

## GitHub Actions example

```yaml
# .github/workflows/validate.yml
name: Validate requirements
on: [pull_request]
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.27'
      - run: go build -o reqmd ./cmd/reqmd
      - run: ./reqmd check --strict --json requirements/ > report.json
      - run: ./reqmd check --strict requirements/ --results ci-artifacts/
      - uses: actions/upload-artifact@v4
        if: always()
        with:
          name: reqmd-report
          path: report.json
```

## Exit codes for CI gating

| Code | Meaning | CI action |
|------|---------|-----------|
| 0 | All valid | ✅ Pass |
| 1 | Validation errors (or any WARNING with `--strict`) | ❌ Fail |
| 2 | Parse error | ❌ Fail |

ERROR-level checks always affect the exit code. WARNINGs are informational
unless you pass `--strict`, which is the recommended CI gate.

## JSON list and stats

```sh
reqmd ls --json 02-trace-your-spec/      # all requirements with attributes
reqmd stats --json 02-trace-your-spec/  # attribute-value breakdown per doc
```

## Check suppression in CI

Suppress per-requirement checks that are known/accepted:

```yaml
reqmd-suppress:
  - untraced
  - version-pin
```

## What's next

You can integrate reqmd into CI. Now pin the trace links so upstream changes
don't silently invalidate the chain — go to [Step 7](../07-version-pins/).