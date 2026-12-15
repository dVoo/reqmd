---
title: "Step 2 — Trace your spec"
description: "Build the four-level V-model boot-sequence example with trace links between levels."
weight: 2
---

Build a multi-level spec tree with trace links between levels.

This is the heart of reqmd — and it's the **example that runs through the rest of the quickstart**. The spec tree in this step is a car's *boot sequence* traced through the V-model:

```
02-trace-your-spec/
  stakeholder/          # Stakeholder needs (top of V)
    schema.yaml          # type: stakeholder-needs, document-id: stakeholder, requires-trace-from: [system]
    goals.md             # STK-GOAL-001: Fast Boot
  system/               # System requirements
    schema.yaml          # type: system-requirements, document-id: system, upstream: [stakeholder], requires-trace-from: [software, tests]
    features.md          # SYS-001 traces to STK-GOAL-001
  software/             # Software requirements
    schema.yaml          # type: software-requirements, document-id: software, upstream: [system], requires-trace-from: [tests]
    components.md        # SW-001 traces to SYS-001
  tests/                 # Test specifications (bottom of V)
    schema.yaml          # type: test-specs, document-id: tests, upstream: [software, system], requires-trace-from: []
    boot-test.md         # TEST-001/002 trace to SW-001 and SYS-001
```

Later steps keep working on this same tree: exporting it, serving it, pinning its versions, and finally verifying its tests.

## How trace links work

Each requirement has a `trace` attribute listing its upstream IDs. reqmd validates that every trace target exists.

Downstream coverage expectations are declared **once per document** in the `x-reqmd.requires-trace-from` key of `schema.yaml`, and every requirement in that document that does not declare its own `requires-trace-from` attribute inherits it. Each document also declares the **two-line contract**: an `upstream` token list of allowed cross-document trace targets, and a `requires-trace-from` token list of expected downstream coverage:

```yaml
# system/schema.yaml
x-reqmd:
  type: system-requirements
  document-id: system
  upstream: [stakeholder]               # cross-document traces must target this token
  requires-trace-from: [software, tests]  # SYS-001 inherits this
```

Declared `document-id` and `type` values must be globally disjoint (`doc-token-collision` otherwise). A requirement may override the coverage default by declaring the attribute itself, and `requires-trace-from: []` opts a single requirement out. Here the `tests/` layer sets an empty document default — a bottom-of-V layer expects no further downstream coverage. reqmd checks coverage both ways, and enforces that every cross-document trace targets a document matched by the source's `upstream` tokens (omitted or `[]` `upstream` is a strict top boundary; same-document traces are always allowed).

> **Hint:** The tokens above (`stakeholder`, `software`, `tests`) are `document-id`s; `upstream`/`requires-trace-from` can also name a document `type` (e.g. `software-requirements`) to match every document declaring that type. Multiple tokens in a list are ANDed, while documents sharing a type are ORed. An unknown token is WARNING `unknown-upstream`/`unknown-coverage-source` with a fuzzy did-you-mean hint — see the [x-reqmd options](/cheat-sheet/#x-reqmd-options) and [Give each document a unique ID and a shared role](/structure/#give-each-document-a-unique-id-and-a-shared-role).

## Validate the full tree

```sh
reqmd check 02-trace-your-spec/
```

Expected output:

```
Summary: 5 total, 5 valid, 0 invalid, 0 parse errors
```

The tree is green: `SW-001` is `approved`, so the `software` and `tests` coverage expectations of `SYS-001` close, and every cross-document trace matches the source document's `upstream` tokens. If you change `SW-001` to `status: draft`, `SYS-001` reports `missing-coverage` with `(1 draft downstreams ignored)` — see [Step 5](/quickstart/05-status-disposition/).

## List all requirements

```sh
reqmd ls 02-trace-your-spec/
```

## Stats per document

```sh
reqmd stats 02-trace-your-spec/
```

## Where to look things up

- The `trace` / `requires-trace-from` semantics: [x-reqmd options in the cheat sheet](/cheat-sheet/#x-reqmd-options)
- The `check`, `ls`, and `stats` flags: [`reqmd check`](/cheat-sheet/#reqmd-check--validate-requirements-and-trace-links), [`reqmd ls`](/cheat-sheet/#reqmd-ls--list-all-requirements), [`reqmd stats`](/cheat-sheet/#reqmd-stats--attribute-value-breakdown-per-document)

## What's next

The spec tree validates. Now export it for stakeholders — go to [Step 3](/quickstart/03-export/).
