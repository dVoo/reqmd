---
title: "Best practices"
description: "Five practices for sound multi-team reqmd specs: disjoint document-id/type namespaces, asymmetric two-line linking, V-model test-level separation, explicit derived items, and horizontal item-ref links."
weight: 32
---

Five practices that keep a real multi-team V-model spec tree sound. They build
on the token model described in the [cheat sheet](/cheat-sheet/#x-reqmd-options)
and the [FAQ](/faq/#what-is-the-type-directive-in-x-reqmd-for).

## 1. Keep `document-id` and `type` globally distinct

Every document may declare two tokens in `schema.yaml`:

- `type` — the document's role (`system-requirements`,
  `software-requirements`, `test-specs`, ...). A type token selects **every**
  document declaring it.
- `document-id` — the document's exact identity (`system-brake`,
  `software-brake`, ...). Only explicitly declared values participate — reqmd
  never derives a document-id from a directory name.

The two declared namespaces must be strictly disjoint across the loaded tree. A
`document-id` equal to a declared `type` is ERROR `doc-token-collision`:

```text
document-id "system-requirements" collides with document type "system-requirements" (document-id and type namespaces must be disjoint)
```

```yaml
# system/schema.yaml
x-reqmd:
  type: system-requirements     # shared role token
  document-id: system-brake     # unique document identity
```

## 2. Link asymmetrically: pin the parent, decouple the upstream

In a multi-subsystem tree, downstream documents usually pin the exact parent
they implement, while the upstream document stays decoupled from how many
downstream documents exist.

- **Downstream** names the exact parent document in `upstream` with an explicit
  `document-id` token:
  ```yaml
  # software/schema.yaml
  x-reqmd:
    type: software-requirements
    document-id: software-brake
    upstream: [system-brake]        # exact document-id: only this system doc is allowed
    requires-trace-from: [test-specs]
  ```
- **Upstream** stays decoupled with a `type` token in `requires-trace-from`:
  ```yaml
  # system/schema.yaml
  x-reqmd:
    type: system-requirements
    document-id: system-brake
    upstream: [stakeholder-needs]
    requires-trace-from: [software-requirements]  # any software-requirements doc may cover this
  ```

`upstream` and `requires-trace-from` together form the two-line contract:
`upstream` enforces which cross-document trace targets the source may use
(omitted or `[]` is a strict top boundary; same-document traces are always
allowed; violations are ERROR `undeclared-upstream`), while `requires-trace-from`
declares the inbound coverage expectation.

**AND vs OR.** Multiple tokens in one `requires-trace-from` list are ANDed —
each token must be satisfied. Documents sharing a type are ORed — an approved
inbound from any one of them satisfies that type token. Use an explicit
`document-id` token when one specific document is mandatory, and a `type` token
when any document of that role is acceptable:

```yaml
x-reqmd:
  requires-trace-from: [system-brake, safety-analysis]  # BOTH must cover
```

An unresolved token is WARNING `unknown-upstream` or
`unknown-coverage-source` with a fuzzy did-you-mean hint; it never silences
`undeclared-upstream`.

## 3. Separate test levels the way the V-model does

Follow ASPICE 4.0 and ISO/IEC/IEEE 29119-2 test-level separation: each test
level verifies the requirements of one level on the left side of the V, and lives
in its own test specification document with a clear `type`.

| Test level | Verifies | Typical `type` |
|---|---|---|
| Unit / component test | Software requirements | `unit-test-specs` |
| Integration / interface test | System requirements and interfaces | `integration-test-specs` |
| Qualification / system test | Stakeholder needs and system-level goals | `qualification-test-specs` |

```yaml
# tests/unit/schema.yaml
x-reqmd:
  type: unit-test-specs
  document-id: tests-unit
  upstream: [software-brake, software-cluster]
  requires-trace-from: []
```

````markdown
## TC-UNIT-001: Brake pressure calculation
```reqmd
status: approved
verify: Test
test-type: unit
trace: [software-brake/SW-014]
```
````

Do not mix test levels in one document: each level traces to its own upstream
targets, has its own coverage expectation (`requires-trace-from: []` at the
bottom of the V), and carries its own verification measures and results.

## 4. Make derived items explicit

A derived requirement can exist without an upper-level parent — for example a
requirement introduced by a safety analysis, an architecture decision, or a
platform constraint. Do not leave it unexplained; pick one of two explicit
patterns:

1. **Name the originating document in `upstream`** and trace to the analysis or
   architecture requirement it comes from:
   ```yaml
   # system/schema.yaml
   x-reqmd:
     type: system-requirements
     document-id: system
     upstream: [stakeholder-needs, safety-analysis]
   ```
   ```yaml
   # features.md
   trace: [safety-analysis/AN-007]
   ```
2. **Suppress `untraced` with a mandatory Rationale** when no suitable
   originating requirement exists:
   ````markdown
   ## SYS-042: Diagnostic heartbeat
   ```reqmd
   status: approved
   reqmd-suppress: [untraced]
   ```
   The system shall emit a diagnostic heartbeat every 500 ms.

   *Rationale:* Derived from the platform diagnostic specification (EXT-DIAG-3),
   which is not modelled as a reqmd document. Reviewed in CCB 2026-05-04.*
   ````

`reqmd-suppress: [untraced]` silences only the generic coverage if the
requirement has no inbound trace; use it sparingly and always with a
`*Rationale:*` paragraph so a reviewer can audit the derivation.

## 5. Keep vertical trace and horizontal links separate

Use `trace` for **vertical** V-model fulfillment — this is the graph that
`upstream`, `requires-trace-from` coverage, cycle checks, version pins, and
verdict rollup all enforce.

Use JSON Schema `format: item-ref` properties for **horizontal** relationships
such as `depends-on`, `superseded-by`, or peer-interface links (sometimes called
oblique traceability). They are deliberately not trace edges:

```yaml
# schema.yaml properties
properties:
  depends-on:
    type: array
    items:
      type: string
      format: item-ref
  superseded-by:
    type: string
    format: item-ref
```

```yaml
# requirement block
depends-on: [system/REQ-004~2]
superseded-by: legacy/OLD-007
```

Item-ref values use the same reference grammar as `trace` (`ID`,
`document-id/ID`, `ID~N`, `document-id/ID~N`), may be scalar, array, or nested
object fields (segments), and are checked only for:

- `broken-ref` at **ERROR** naming the attribute field when the target does not
  resolve;
- `version-pin` at **WARNING** naming the field when a `~N` pin is outdated or
  predated.

They are excluded from outbound upstream enforcement, `requires-trace-from`
coverage, cycle/`circular`, `--disjoint-check`, vertical HTML document chains,
and verdict rollup. `reqmd repin` rewrites top-level scalar and array item-ref
pins (nested-object repin is deferred). In HTML the value renders as a clickable
forward link with pin/stale/broken state, the target card shows subtle reverse
backlinks grouped by field (`Referenced by (depends-on): ...`), and the values
remain searchable attribute values.
