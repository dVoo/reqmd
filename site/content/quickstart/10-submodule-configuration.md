---
title: "Step 10 — Submodule-friendly configuration"
description: "Keep independently maintained requirement documents portable with stable document-id references instead of hard-coded parent paths."
weight: 10
---

Keep independently maintained requirement documents portable when their final integration paths are not known yet. Use stable `x-reqmd.document-id` and `type` tokens instead of hard-coded parent paths.

This is an optional step. It applies whenever your spec is assembled from git submodules or other configuration-managed sources where the mounted path isn't fixed.

## Example layout

The documents may live in separate git repositories or submodules and be mounted anywhere by the integrating repository:

```text
product-spec/
├── stakeholder-spec/    # stakeholder submodule
├── system-spec/         # system submodule
└── software-spec/       # software submodule
```

The three schemas in `10-submodule-configuration/` declare explicit `type` and `document-id` tokens and flat `upstream` token lists (no path-based upstream entries). Their `document-id` values remain stable regardless of where the submodules are checked out.

## How references work

The system requirement traces to `stakeholder/STK-001`, and the software requirement traces to `system/SYS-001`. These are document IDs, not directory paths:

```yaml
trace:
  - system/SYS-001
```

Coverage expectations use the same token vocabulary, declared once per document in `x-reqmd.requires-trace-from`, and `upstream` lists the allowed cross-document trace targets — so every requirement inherits both regardless of where the submodule is mounted:

```yaml
# system/schema.yaml
x-reqmd:
  type: system-requirements
  document-id: system
  upstream: [stakeholder]
  requires-trace-from: [software]
```

`type` selects every document of that type; `document-id` selects one exact document; declared document-id and type values must be globally disjoint (`doc-token-collision` otherwise). A requirement may override the coverage default with its own `requires-trace-from` attribute, or opt out with `requires-trace-from: []`.

## Validate the assembled example

From the `quickstart/` directory, run:

```sh
reqmd check 10-submodule-configuration/
```

The command discovers all three schemas below one root and resolves their qualified trace references. If a submodule is validated by itself, references to documents outside that checkout cannot resolve; validate the assembled tree for cross-document checks.

## Boundary, enforcement, and HTML navigation

Removing the old path-based upstream map does not weaken submodule configurations: `x-reqmd.upstream` token lists still enforce outbound traceability (`undeclared-upstream` on any cross-document trace outside the declared tokens, strict top boundary when omitted or `[]`) and still drive boundary inference and the HTML document chains without hardcoded relative paths. The overview chain cards show real cross-document trace pairs with counts, explicit `document-id` upstream targets with zero real traces as muted/planned cards (hidden under `--filter`), omit type tokens with zero real traces, and highlight traces that violate `upstream` as violations. An unresolved `upstream` token warns as `unknown-upstream` with a fuzzy did-you-mean hint.

## Where to look things up

- The `document-id`, `type`, and flat `upstream` schema fields: [x-reqmd options in the cheat sheet](/cheat-sheet/#x-reqmd-options)

## What's next

Continue the V-model tour — load verification results for the boot tests. Go to [Step 11](/quickstart/11-verification-results-ctrf/).

For branches, variants, forks, submodules, and subtrees side by side, see [Structure](/structure/).
