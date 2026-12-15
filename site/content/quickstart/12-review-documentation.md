---
title: "Step 12 — Review documentation"
description: "Load manual verification results (review, inspection, analysis, demonstration) recorded as markdown with a user-supplied schema."
weight: 12
---

Load manual verification results (review, inspection, analysis, demonstration) recorded as markdown with a user-supplied schema.

## What's in this folder

```
12-review-documentation/
  schema.yaml                    # schema for manual results
  design-review-results.md       # VR-001: design review for TEST-002 (pass)
```

This is a **results directory**, not a standalone spec tree: pass it via `--results` together with the Step 2 tree. The fixture carries `reqmd-suppress: [broken-ref]` so a standalone `reqmd check --strict` of the directory also exits 0, while the combined invocation below resolves `TEST-002` for real; a manual result covering only one measure still leaves the other reporting `missing-verdict` until Step 11's CTRF report is also loaded.

## Manual results format

Manual results are markdown files with `reqmd` blocks, just like requirements — but the schema declares result-specific attributes:

```yaml
# schema.yaml
x-reqmd:
  type: verify-results
  document-id: reviews
required: [x-reqmd.outcome, x-reqmd.verifier, x-reqmd.verified-at]
properties:
  x-reqmd.outcome:
    type: string
    enum: [pass, fail, skipped, inconclusive]
  x-reqmd.verifier:
    type: string
  x-reqmd.evidence:
    type: string
  x-reqmd.verified-at:
    type: string
```

Each result is a heading with a `reqmd` block. Result attributes are
tool-owned and namespaced under `x-reqmd.*`:

````markdown
## VR-001: Boot Sequence Design Review Result
```reqmd
status: approved
x-reqmd.outcome: pass
x-reqmd.verifier: "A. Reviewer"
x-reqmd.evidence: minutes/2026-07-15-boot-review.md
x-reqmd.verified-at: "2026-07-15"
trace: [TEST-002]
```
````

The `x-reqmd.verified-at` timestamp accepts an RFC 3339 date-time (matching CTRF's `stop`, e.g. `2026-07-15T09:30:00Z`) or a bare `YYYY-MM-DD` date, which means midnight UTC. It is what orders the latest-wins merge when several results cover the same measure and case.

The `trace` attribute links the result to the measure it verifies. A result
with no `trace:` binds to its own requirement ID — a self-edge that satisfies
no coverage and warns about nothing, so always declare `trace:`. It may also
target a synthesized test case (`trace: [TC:<case>]`) from a CTRF report loaded
in the same run (see [Step 11](/quickstart/11-verification-results-ctrf/)), so
a manual review result joins that case's evidence.

## Scaffold a results directory

Use the built-in `results` preset:

```sh
reqmd init my-reviews/ --preset results --id-prefix VR
```

This creates `schema.yaml` + `results.md` with one example result.

## Run checks with manual results

`12-review-documentation/` is a results source, not a spec root: run it with the Step 2 tree. It resolves `TEST-002`; `TEST-001` reports `missing-verdict` until the CTRF report from Step 11 is also loaded (shown below).

```sh
reqmd check 02-trace-your-spec/ --results 12-review-documentation/
```

## Combine automated + manual results

```sh
reqmd check 02-trace-your-spec/ \
  --results 11-verification-results-ctrf/ \
  --results 12-review-documentation/
```

Both result sources are merged — if a measure has results from both CTRF and manual sources, the latest `x-reqmd.verified-at` wins per (measure, case).

## Export with manual verdicts

```sh
reqmd export html 02-trace-your-spec/ \
  --results 12-review-documentation/ -o html-out/
```

## That's it

You've worked through the full reqmd workflow:

1. Scaffold a project
2. Build a traced V-model spec tree
3. Export, preview, and diff it
4. Run it in CI with version pins
5. Load automated test results (CTRF)
6. Load manual review results

For the full spec, see the [README](https://github.com/dVoo/reqmd) and [AGENTS.md](https://github.com/dVoo/reqmd).

## Where to look things up

- The `results` preset and `--results` flag: [`reqmd init`](/cheat-sheet/#reqmd-init--scaffold-a-new-project) and [`reqmd check`](/cheat-sheet/#reqmd-check--validate-requirements-and-trace-links) in the cheat sheet

## What's next

The V-model is fully verified. Now extend reqmd to your own document types — go to [Step 13](/quickstart/13-custom-templates/).
