---
title: "Step 6 — CI integration"
description: "Run reqmd in CI for validation gates and structured reports."
weight: 6
---

Run reqmd in CI for validation gates and structured reports.

## JSON validation report

```sh
reqmd check --json 02-trace-your-spec/
```

Produces a structured JSON report with per-requirement pass/fail and trace check
results (trimmed here to one document's entries):

```json
{
  "documents": [
    {
      "path": "02-trace-your-spec/system",
      "schema_title": "system-requirements — System Requirements",
      "requirements": [
        {
          "id": "SYS-001",
          "checks": [
            {
              "level": "WARNING",
              "code": "missing-coverage",
              "source": "02-trace-your-spec/system/features.md",
              "message": "no upstream trace: no approved requirement from \"software\" traces to this item (1 draft downstreams ignored)"
            }
          ],
          "valid": true
        }
      ],
      "req_count": 1
    }
  ],
  "parse_errors": [],
  "summary": {
    "total": 5,
    "valid": 5,
    "invalid": 0,
    "parse_errors": 0,
    "warnings": 1
  },
  "version": 1,
  "exit_code": 0
}
```

The `exit_code` field mirrors the process exit code: `0` (all valid), `1` (validation errors), `2` (parse error). Things worth knowing before you parse it:

- `documents[].path` is a **directory**, not a file; the file a finding came from is `checks[].source`.
- `results` (verification-result findings, carrying an `id`) and `document_findings` (document-scoped findings such as a duplicate ID, carrying a `source` but no `id`) appear only when they are non-empty. Only `parse_errors[]` uses a `file` field.
- `documents[].requirements[].valid` is absent when the document's schema did not compile: nothing was claimed either way. Absent `checks` means no findings.
- `summary.filter` is present with `--filter` (read the filter from there, not from the report root) and `summary.strict` with `--strict`.
- `exit_code` is the only trustworthy verdict. A run can exit `1` with `summary.invalid` and `summary.parse_errors` both `0` when a `document_findings` or `results` entry is an ERROR, so read the code and render those two arrays alongside the per-requirement checks.
- When reqmd fails before producing a report (missing directory, bad `--filter`, unusable `--schema-dir`), stdout is empty and the reason is on stderr — guard your parser with a non-empty check instead of assuming JSON.

## GitHub Actions

Do not build reqmd in your pipeline: the CLI source lives in its own repository,
so `go build ./cmd/reqmd` cannot work in a consumer checkout. Call the released
binary through the reusable workflow instead.

```yaml
# .github/workflows/requirements.yml — in YOUR repository
name: Requirements
on: [pull_request]

jobs:
  requirements:
    # Pin a release tag, never a branch: a reusable workflow is fetched at the
    # ref you name, so @main would change under you.
    uses: dVoo/reqmd/.github/workflows/check.yml@v0.5-alpha
    with:
      dir: requirements/      # tree to validate
      strict: true            # any WARNING fails the gate
      upload-report: true     # keep the raw JSON report as a build artifact
```

That job needs no steps of its own — no checkout, no Go toolchain. The reusable
workflow clones the tree, verifies and installs the release binaries, runs
`reqmd check --json`, renders the findings on the job's run page, and then fails
with reqmd's own exit code (0 ok, 1 validation error, 2 parse error), so the job
is red exactly when your tree is. Other inputs: `filter`, `relaxed-filter`,
`ignore` (repeatable codes, comma- or whitespace-separated), `results` and
`schema-dir` (repeatable paths, newline- or comma-separated so spaces survive),
and `artifact-name`. Pass `version: v0.5-alpha` explicitly when you call the
workflow by branch or commit SHA: no release tag can be inferred from a branch
ref. The outputs (`exit-code`, `total`, `valid`, `invalid`, `warnings`,
`parse-errors`) are written before the job fails, so a consuming job needs
`if: always()` to read them.

If you already own the job — a self-hosted runner, a matrix, steps before or
after — use the composite actions for the parts you are missing instead:
`dVoo/reqmd/.github/actions/setup@v0.5-alpha` downloads, checksum-verifies and
puts `reqmd`, `reqmd-code` and `reqmd-import` on `PATH` (it does no checkout),
`dVoo/reqmd/.github/actions/code-proxies@v0.5-alpha` runs the extractor and the
renderer so a code layer does not have to be committed at all, and
`dVoo/reqmd/.github/actions/pr-report@v0.5-alpha` maintains the sticky pull
request comment.

The semantic diff between two refs (`diff.yml`), the HTML docs deploy
(`pages.yml`) and the full input/output surface of every piece are documented in
[CI integration](/ci/).

## Exit codes for CI gating

| Code | Meaning | CI action |
|------|---------|-----------|
| 0 | All valid | ✅ Pass |
| 1 | Validation errors | ❌ Fail |
| 2 | Parse error | ❌ Fail |

Only ERROR-level checks affect the exit code. WARNINGs are informational — unless
you pass `--strict`, which turns any WARNING into exit `1`; that is the mode to
gate on in CI.

## JSON list and stats

```sh
reqmd ls --json 02-trace-your-spec/      # all requirements with attributes
reqmd stats --json 02-trace-your-spec/   # attribute-value breakdown per doc
```

## Check suppression in CI

Suppress per-requirement checks that are known/accepted:

```yaml
reqmd-suppress:
  - untraced
  - version-pin
```

## Where to look things up

- Exit codes, `--json` shapes, and `--filter` scoping: [`reqmd check` in the cheat sheet](/cheat-sheet/#reqmd-check--validate-requirements-and-trace-links)
- `ls`/`stats` JSON output: [`reqmd ls`](/cheat-sheet/#reqmd-ls--list-all-requirements), [`reqmd stats`](/cheat-sheet/#reqmd-stats--attribute-value-breakdown-per-document)

## What's next

You can integrate reqmd into CI. Now pin the trace links so upstream changes don't silently invalidate the chain — go to [Step 7](/quickstart/07-version-pins/).
