---
title: "Step 9 — Baseline diff"
description: "Compare requirement baselines between two git tags — no checkout needed."
weight: 9
---

Compare requirement baselines between two git tags — no checkout needed.

## How it works

`reqmd baseline diff <root> <refA> [<refB>]` extracts the repository at `<root>` (usually `.`) at each ref — `<refB>` defaults to `HEAD` — via `git archive | tar`, parses both versions through the standard pipeline, and produces a semantic diff:

- **Requirements**: added (`+`), removed (`-`), modified (`~`) with attribute-level detail. A requirement that moved to another section is a modification as well: it is reported as a `parent:` delta, because the section it sits under is part of what the requirement says. A rewritten body or rationale is a modification too — see [Body and rationale diffs](#body-and-rationale-diffs) below. Unchanged requirements are not listed.
- **Schemas**: the compiled property projection — a property added or removed, and per property a change to its `type`, `enum`, `required` flag or array `items`. A property that appears or vanishes is reported leaf by leaf, and a `type` or `enum` list is compared as a set, so a reorder is not a change.
- **Submodules**: added/removed/updated submodule pins, when the tree has submodules (read with `git ls-tree` at each tag)

The diff result itself is informational, not validation: an empty diff, a huge one, or newly added requirements never changes the exit code. Real failures do exit non-zero — a missing git repository, an unreadable tag, a parse error, or an invalid `--filter` expression.

## Try it

For a Git-backed spec repo (like the one holding your traced tree):

```sh
# Compare two release tags
reqmd baseline diff . v1.0.0 v1.1.0
```

Example output (illustrative — there is no tag pair with a usable diff in the reqmd repo; the shapes are the ones the command prints):

```
=== Baseline Diff: v1.0.0 → v1.1.0 ===

--- 02-system/ ---
  + SYS-FMT-004  (added)
  ~ SYS-FMT-001  (modified)
      priority: "High" → "Critical"
      trace: [STK-GOAL-001] → [STK-GOAL-001, SAFE-003]
      body:
         The system shall format the storage on first boot
        -and report the result.
        +and report the result to the diagnostics log.
  ~ SYS-FMT-002  (modified)
      parent: "Traceability" → "Format"

--- 04-tests/ ---
  - TEST-003  (removed)

--- Schema Changes ---
02-system/
  ~ properties.priority.required: <nil> → true
  ~ properties.risk.type: <nil> → [string]

Summary: 1 added, 1 removed, 2 modified, 1 unchanged
```

One block per document directory (`--- <dir>/ ---`), one line per changed requirement, then indented lines for each attribute delta: `key: old → new`, or `key: value (new)` / `key: value (removed)` when the attribute appeared or vanished. A `parent:` delta means the requirement now lives under a different section even though its attributes did not change. A changed heading title is a `title:` delta on a modified requirement, and an array-element change is keyed by path — `variant[1]: "Sport" (new)` — so you can tell which element moved. A schema delta is `properties.<attribute>.<field>: old → new`, and a `type` or `enum` list prints as a set (`[A, B] → [A, B, C]`).

With `--filter`, the expression is compiled **once** over both snapshots' schemas, so filtering on an attribute that only the newer ref declares works; `--relaxed-filter` warns a single time when no snapshot declares it.

## Body and rationale diffs

Prose is content: a requirement whose body or rationale was rewritten is `modified` even when every attribute is identical. Both texts are normalized before comparing — CRLF and lone CR become LF, trailing spaces and tabs are dropped from each line, and leading/trailing blank lines are trimmed — so a change that only reformats the file (a different editor, a re-saved CRLF copy) reports nothing, while blank lines and indentation *inside* the prose are content and do show up.

The changed text is printed under a `body:` or `rationale:` label as a unified diff:

- `-` lines are removed (red), `+` lines are added (green), unchanged context lines are plain — two context lines around each change.
- A `@@ -a,b +c,d @@` header appears only for a hunk that elides lines, so a short diff that starts at line 1 has no header at all.
- Two changes separated by four or fewer unchanged lines share one hunk; a bigger gap starts a new one.
- The rendering keeps at most 40 lines, both the start and the end, and names the rest as `... (N more lines omitted)`. The `added`/`removed` counts always cover the whole diff, not the part that fits, so a large rewrite is not under-counted.
- A text that is empty on one side diffs from/to zero lines, so clearing a rationale is reported as a removal.

An added, removed or unchanged requirement carries no prose diff — which is also what keeps a report for a tree whose prose did not move identical to one without prose diffs.

## JSON output for CI

```sh
reqmd baseline diff . v1.0.0 v1.1.0 --json
```

Produces a structured report suitable for release-note generation or CI gating. Each modified requirement carries `bodyDiff` and/or `rationaleDiff`, and both are absent when that text did not change:

```json
{
  "id": "SYS-FMT-001",
  "category": "modified",
  "docPath": "02-system",
  "source": "02-system/features.md",
  "line": 17,
  "attrChanges": [{"key": "priority", "oldVal": "High", "newVal": "Critical"}],
  "bodyDiff": {
    "lines": ["@@ -12,2 +12,2 @@", " The system shall format the storage", "-and report the result.", "+and report the result to the log."],
    "added": 1,
    "removed": 1,
    "omitted": 12
  }
}
```

`lines` holds the rendered diff (`-`, `+`, a leading space for context, `@@` for a hunk header), `added` and `removed` count the full diff, and `omitted` appears only when the rendered lines were capped. A stable report is what lets a release-note generator or a review comment diff the diff: the shape does not depend on how much of the prose changed.

## Submodule changes

When the repo has git submodules, the diff also reports submodule pin changes:

```
--- Submodule Changes ---
  vendor/spec-a:  a1b2c3d  →  e4f5g6h  (updated)
  vendor/spec-b:  f7g8h9i  →  (removed)
  vendor/spec-c:  (added)   →  j0k1l2m
```

Short hashes are 7 characters. This section is hidden when no submodules exist, and it appears before the `Summary:` line.

## Where to look things up

- All `baseline diff` flags and output shapes: [`reqmd baseline diff` in the cheat sheet](/cheat-sheet/#reqmd-baseline-diff--compare-two-git-tags)

## What's next

Now close the right side of the V-model — load verification results for the boot tests. Go to [Step 11](/quickstart/11-verification-results-ctrf/).
