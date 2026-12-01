# Manual Verification Results

This document holds ephemeral verification results — review, inspection,
analysis, or demonstration outcomes. It is loaded via `reqmd check --results`
and is not part of the persistent spec tree.

The built-in `status` and `trace` attributes are injected automatically; `x-reqmd.outcome`, `x-reqmd.verifier`, `x-reqmd.evidence`,
and `x-reqmd.verified-at` are tool-owned attributes declared in the schema.

## {{ id .IDPrefix 1 }}: Example Review Result
```reqmd
status: approved
x-reqmd.outcome: pass
x-reqmd.verifier: "A. Reviewer"
x-reqmd.evidence: minutes/example-review.md
x-reqmd.verified-at: "2026-07-21T00:00:00Z"
```
The review confirmed the requirement is satisfied.

*Rationale: Manual verification methods (review, inspection, analysis, demonstration) record their results as markdown with a user-supplied schema. The `x-reqmd.evidence` field links to the artifact carrying the full verification record.*