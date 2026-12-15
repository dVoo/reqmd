---
title: "Step 5 — Status & disposition"
description: "The status lifecycle and the disposition workflow for deferred and rejected requirements."
weight: 5
---

Two built-in attributes control how requirements behave in trace coverage and how deferred work is tracked.

## Status lifecycle

Every requirement has a `status` — either `draft` or `approved` (default when omitted). Only `approved` requirements count as upstream coverage providers.

````markdown
## REQ-001: System boot
```reqmd
status: approved
trace: [STK-001]
```
````

A `draft` requirement can be referenced by a `trace` but does **not** satisfy a `requires-trace-from:` expectation. This lets you stage work-in-progress without breaking coverage checks.

Try it: in [Step 2](/quickstart/02-trace-your-spec/), `SW-001` is `approved`, so the tree is green. Change `SW-001` to `status: draft` and re-run `reqmd check`: `SYS-001` then shows

```
⚠  SYS-001  no upstream trace: no approved requirement from "software" traces to this item (1 draft downstreams ignored)
```

The `(1 draft downstreams ignored)` message means `SW-001` traces to `SYS-001` but is still `draft`, so the coverage chain is incomplete. Setting `SW-001` back to `status: approved` clears it. Coverage tokens are document-ids or document types (see [Step 2](/quickstart/02-trace-your-spec/)).

## Disposition workflow

When a requirement can't be immediately implemented, use `disposition` + `disposition-reason` instead of leaving silent gaps:

| Disposition | What it signals | Rationale needed? |
|---|---|---|
| `implemented` | Actively developed | No |
| `deferred` | Accepted, postponed | **Yes** |
| `rejected` | Not accepted | **Yes** |

````markdown
## STAKE-007
```reqmd
status: approved
disposition: deferred
disposition-reason: "Deferred to Phase 2 per steering committee 2025-03-14"
```
The system shall support over-the-air firmware updates for all ECUs.
````

Disposition is orthogonal to trace coverage. Use `requires-trace-from: []` to explicitly state that no downstream coverage is expected. When an entire layer expects no downstream coverage, declare it once per document instead of on every requirement:

```yaml
x-reqmd:
  document-id: tests
  requires-trace-from: []
```

Every requirement in the document inherits the empty default; a requirement may still override it (or the reverse — see [Step 2](/quickstart/02-trace-your-spec/)).

## Extending the status enum

When `draft`/`approved` is too narrow, add custom values:

```yaml
x-reqmd:
  additional-status-values: [review, in-progress]
```

## Opting out of the lifecycle

For legacy imports or generated specs:

```yaml
x-reqmd:
  ignore-status: true
```

All requirements count as coverage providers; the status filter is hidden in HTML export.

## Where to look things up

- Built-in status semantics and `x-reqmd` status options: [x-reqmd options in the cheat sheet](/cheat-sheet/#x-reqmd-options)

## What's next

Now gate this spec in CI — go to [Step 6](/quickstart/06-ci-integration/).
