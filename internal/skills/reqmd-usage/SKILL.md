---
name: reqmd-usage
description: Operate an existing reqmd Markdown requirements tree. Use to validate a spec with reqmd check, interpret exit codes and JSON findings, trace a requirement, repair broken trace refs, fix missing coverage (requires-trace-from), resolve unknown-upstream, undeclared-upstream, doc-token-collision and unknown-coverage-source token findings, manage draft/approved status and disposition, detect and bulk-update stale version pins with reqmd repin (including top-level item-ref pins), scope checks with --filter, and roll up CTRF or manual verification results. Triggers include "reqmd check", "validate the spec", "trace", "coverage", "version pin", "repin", "failing-verdict", and wiring reqmd into CI.
---

# Using reqmd

Operational guide for an existing reqmd tree. For *writing* documents and
schemas, use the `reqmd-authoring` skill instead.

## When to use

- Validate a spec tree, or gate a PR/CI job on it.
- Add or repair a `trace:` link between requirements.
- Explain or fix a `requires-trace-from` coverage warning.
- Check whether a requirement is traced, approved, deferred, or verified.
- Find and update stale `~N` version pins.
- Load CTRF or manual verification results and act on verdicts.
- Slice a multi-variant spec with `--filter`.

## Ground rules

1. **`reqmd check` is the contract.** Run it after every change. Branch on the
   exit code, then read findings.
2. **Exit codes:** `0` = no ERROR, `1` = ERROR-level validation/trace failure,
   `2` = schema or file parse error. WARNING and INFO never change the exit code.
3. **Exit 0 does not mean trace-clean.** Broken references, missing coverage,
   untraced requirements, unknown-upstream tokens, unknown-coverage-source
   tokens and `missing-verdict` are WARNING-level. Always inspect them
   (grep for `⚠` or use `--json`); do not report "spec is clean" from the exit
   code alone — use `--strict` as the CI gate.
4. **Never change an existing requirement `id`.** IDs are trace targets.
   Deprecate instead: set `disposition: rejected` with a reason.
5. **`--results` is ephemeral.** Results are loaded per invocation and never
   written to the spec repo.
6. **Dry-run first.** `reqmd repin` mutates files only with `--yes`.
7. The binary is `reqmd`. The repo may be named something else.

## Command surface

| Need | Command |
|---|---|
| Validate whole tree | `reqmd check <root>` |
| CI gate (any WARNING fails) | `reqmd check --strict <root>` |
| Machine-readable findings | `reqmd check --json <root>` |
| Check with V&V results | `reqmd check <root> --results <path> [--results <path>...]` |
| Drop version-pin findings | `reqmd check <root> --ignore version-pin` |
| Scope to a subset | `reqmd check <root> --filter '<expr>'` |
| Cross-configuration trace check | `reqmd check <root> --disjoint-check <attr>` |
| List all content | `reqmd ls <root>` / `reqmd ls --json <root>` |
| Attribute breakdown | `reqmd stats <root>` / `reqmd stats --json <root>` |
| Dry-run pin updates | `reqmd repin <root>` |
| Apply pin updates | `reqmd repin <root> --yes` |
| Compare two baselines | `reqmd baseline diff <root> <refA> [<refB>] [--json]` |
| Live preview while editing | `reqmd serve <root>` (`--open` to launch a browser) |
| Export | `reqmd export csv\|html <root> -o <dir>` (`--results` for verdicts) |
| Warehouse tables | `reqmd export json <root> -o <dir>` (`--results` for verdicts) |
| Append upstream tokens to imported docs | `reqmd-code ... --upstream <token>` (packages only, never root) / `reqmd-import ... --upstream <token>` (every document); repeatable |

## Procedure: the everyday loop

1. **Orient.** `reqmd ls <root>` lists every node in document order
   (`req` / `section` kinds) with attributes. `reqmd stats <root>`
   shows the attribute-value breakdown per document and a node-kind count.
2. **Baseline.** `reqmd check <root>` — note existing warnings before you
   change anything, so you only fix what you touched.
3. **Edit** the requirement's heading or `reqmd` block (see `reqmd-authoring`).
4. **Re-check.** `reqmd check <root>`. Fix ERROR-level findings before continuing. Then scan
   warnings introduced by your edit.
5. **Report** using `--json` when a machine consumes the result.

For CI, run `reqmd check <root> --json` and gate on the exit code; the JSON
also carries `exit_code` and `summary.warnings`.

## Tracing

`trace:` points **downstream → upstream** (a requirement lists its parents).
The reverse direction is coverage (`requires-trace-from`).

To add or repair a trace:

1. **Confirm the target exists.** `reqmd ls <root> | grep '<TARGET-ID>'` or
   `reqmd ls --json <root> | jq -r '.documents[].rows[] | select(.id=="<TARGET-ID>")'`.
   A reference to a missing ID is a WARNING (`broken-ref`), not an error.
2. **Choose the reference form.**
   - `trace: [SYS-001]` — unqualified, fine when the ID is globally unique.
   - `trace: [system/SYS-001]` — qualified with the target document's
     `x-reqmd.document-id`. Prefer this when prefixes may collide, when
     documents move, or when assembling git submodules.
   - `trace: [SYS-001~3]` — pin the upstream version you verified against.
3. **Check the upstream declaration.** Every cross-document trace edge must
target a document matched by a token in the source document's `x-reqmd.upstream`
(`document-id` exact, or `type` group). Omitted or `[]` `upstream` is a strict top
boundary; same-document traces are always allowed; section, synthetic and
result nodes are skipped. A violation is ERROR `undeclared-upstream` blamed on the
source requirement (suppressible with `reqmd-suppress: [undeclared-upstream]`
or `--ignore undeclared-upstream`). An unresolved upstream token is WARNING
`unknown-upstream` with a fuzzy did-you-mean hint and never suppresses
`undeclared-upstream`.
4. **Edit only the `reqmd` block** of the downstream requirement.
5. **Re-check.** There is no separate ambiguity finding: an unqualified ref
resolves, and a clash surfaces as ERROR `duplicate-id` on the declaring
requirement — qualify the ref as `document-id/ID` to be explicit.

Related checks and token errors:

| Finding | Level | Fix |
|---|---|---|
| `broken-ref` (trace) | WARNING | Correct the ID, or add the missing upstream requirement. |
| `broken-ref` (item-ref) | ERROR | Correct the item-ref value; the message names the attribute field. |
| `undeclared-upstream` | ERROR | Add the target document-id or type token to the source document's `upstream`, or remove the cross-document trace. |
| `unknown-upstream` | WARNING | Fix the typo in `x-reqmd.upstream` (fuzzy hint names the closest declared token). |
| `doc-token-collision` | ERROR | Declared `document-id` equals a declared document `type`; rename one so the namespaces are disjoint. |
| `unknown-coverage-source` | WARNING | Fix the typo in `requires-trace-from` (fuzzy hint names the closest declared token). |
| `circular dependency` | ERROR | Break the cycle; the trace graph must be a DAG. |
| `no upstream reference` (generic) | WARNING | Add `trace:`, or opt out with `requires-trace-from: []`. |

## Coverage (`requires-trace-from`)

Coverage asks: *does an approved requirement at each expected downstream
type/document trace to this one?* Declare expectations on the requirement, or once per
document via `x-reqmd.requires-trace-from` in `schema.yaml`.

- Tokens are `document-id`s or document `type`s. Multiple tokens in a list are
  ANDed; documents sharing a type are ORed (any approved inbound from one of
  them satisfies that token). Declared document-id and type values are globally
  disjoint (collision = ERROR `doc-token-collision`).
- Every token must resolve to a declared document-id or type; otherwise
  `unknown-coverage-source` WARNING with a fuzzy did-you-mean hint.
- **Only `status: approved` providers count.** A `draft` inbound is reported as
  `(N draft downstreams ignored)` and does not close coverage.
- `requires-trace-from: []` opts a requirement (or an empty document default,
  the whole document) out of downstream coverage.
- The declared attribute replaces the document default entirely — no merging.
- In an `external: true` document, untraced warnings are suppressed and
  version pins are out of scope.

When a coverage warning is legitimate, prefer adding the downstream
requirement. `requires-trace-from: []` is a contract, not a silencer — use it
only when no downstream coverage is genuinely expected.

## Status and disposition

- `status: draft | approved`; omitted means `approved`. Only `approved` counts
  as coverage.
- `disposition: implemented | deferred | rejected`; `deferred`/`rejected`
  require `disposition-reason` (missing = WARNING).
- When `x-reqmd.mandatory-disposition: true`, a missing `disposition` is an
  ERROR.
- Documents may extend status via `x-reqmd.additional-status-values` or opt
  out via `x-reqmd.ignore-status: true`.

## Version pins

A pin (`UP-001~2`) records the upstream version a downstream was verified
against. When `UP-001` bumps to `version: 3`, the pin is stale.

| Condition | Level | Action |
|---|---|---|
| `pin < upstream.version` (outdated) | ERROR (WARNING on item-ref) | `reqmd repin <root> --yes`, or `--ignore version-pin` to drop the finding |
| `pin > upstream.version` (predated) | ERROR (WARNING on item-ref) | Never auto-fixed — fix the pin or the version by hand |
| No pin, or upstream `version` unset/`0` | — | No check |
| Upstream `external: true` | — | Out of scope |

Workflow:

```sh
reqmd repin <root>                 # dry-run: list proposed changes
reqmd repin <root> --yes           # apply
reqmd repin <root> --json          # machine-readable change list
```

`repin` rewrites pins to the upstream's current version, touching only `attr`
blocks, including top-level scalar and array `format: item-ref` pins (nested
item-ref repin is deferred). It is idempotent. `--promote-unpinned` additionally pins refs that have
no `~N` at all — opt-in, because it converts "no claim" into a claim.
Per-requirement suppression: `reqmd-suppress: [version-pin]`.

## Verification results

`--results` loads CTRF reports (automated tests) and/or manual-results
directories (review/inspection/analysis) and runs outcome-gated checks.
Repeatable; each path is auto-detected.

```sh
reqmd check <root> --results ci-out/ctrf.json --results reviews/
reqmd check <root> --results ci-out/ --ignore unbound-result
```

| Finding | Level | Meaning |
|---|---|---|
| `missing-verdict` | WARNING | An approved measure (has `verify:`) has no result, and none of its approved downstream cases do either. |
| `failing-verdict` | ERROR | The measure's rolled-up verdict is `fail`. |
| `unbound-result` | WARNING | A result declares `x-reqmd` metadata but binds to nothing. |

Verdicts roll up strictly: any `fail` → fail, else `inconclusive`, else
`skipped`, else `pass`. Draft measures and deferred/rejected measures are
skipped. Version pins also apply to result→measure traces, so a stale result
shows up as an ordinary `version-pin` finding. Result-attributed findings are
reported under `results` in JSON.

## Filtering and variants

`--filter '<expr>'` (expr-lang) is available on `check`, `ls`, `stats`,
`export csv|html`, `serve`, and `baseline diff`.

```sh
reqmd check <root> --filter '"Premium" in variant'
reqmd check <root> --filter 'variant == nil or "Premium" in variant'
reqmd check <root> --filter 'status == "approved"'
```

- A filter naming an attribute that exists in no `schema.yaml` is a compile-time
  ERROR — this is a typo guard, not a silent no-match.
- **Coverage is filter-aware:** a filtered-out requirement can neither require
  nor provide coverage, so per-variant checks don't produce false failures.
- Filter expressions can read built-ins `id`, `title`, `status`, `disposition`,
  `trace`, `version` in addition to schema attributes.
- To reject trace links between incompatible configurations, use
  `--disjoint-check <attr>` (or `x-reqmd.disjoint-check`): every trace link must
  share at least one value for the array attribute; empty/absent means "applies
  to all". Zero intersection is an ERROR.

## Reading `--json`

Top level: `documents[]`, `parse_errors[]`, `results[]`, `summary`, `version`,
`exit_code`. Each document has `path`, `requirements[]` (`id`, `valid`,
`checks[]`), and `req_count`. Each check has `level`, `message`, and often
`code`, `direction`, `source`.

```sh
# all ERROR findings, per requirement
reqmd check --json <root> \
  | jq -r '.documents[].requirements[] | .id as $id
      | .checks[]? | select(.level=="ERROR") | "\($id): \(.message)"'

# any findings at all (warnings included)
reqmd check --json <root> \
  | jq -r '[.documents[].requirements[].checks[]?] | length'

# verification-result findings
reqmd check --json <root> --results ci-out/ | jq -r '.results[]? | "\(.id): \(.message)"'
```

## Exports and preview

- `reqmd export html <root> -o out/` — standalone per-document HTML with trace
  links, doc chain, sidebar TOC, search, theme toggle.
- `reqmd export csv <root> -o out/` — one CSV per document, document order.
- Add `--results` to either for verdict badges/columns.
- `reqmd export json <root> -o out/` — four flat NDJSON tables for reporting
  platforms (Databricks, Snowflake, BigQuery): `requirements.ndjson` (one row
  per requirement; `type` is the document type token, there is no node-kind
  column; built-ins promoted to top-level keys, other attributes in `attrs`),
  `traces.ndjson` (one row per declared trace ref, with `pin` and
  `resolved`), `results.ndjson` (one row per verdict; needs `--results`), and
  `findings.ndjson` (one row per check finding). Output is a pure function of
  tree + results, so repeated exports are byte-identical; a dangling ref appears
  in `traces` with `resolved:false` and in `findings`. CSV and `ls` label node
  kind as `Kind` (`req`/`section`).
- `reqmd serve <root>` — watch + live-reload preview; `--open` to launch a
  browser. It always serves the whole tree: the viewer filters in the browser.
- `reqmd watch <root>` — the same resident re-check loop with no HTTP server and
  NDJSON output (`--json`).
- `reqmd baseline diff <root> <refA> [<refB>]` — semantic diff of requirements,
  schemas, and submodule pins. It always exits 0; it is informational.

## Suppression

Per-requirement `reqmd-suppress: [<check>]` accepts:
`broken-ref`, `circular`, `untraced`, `no-downstream`, `undeclared-upstream`,
`disposition-reason`, `mandatory-disposition`, `id-prefix`, `version-pin`,
`requires-trace-from-coverage`, `missing-verdict`, `failing-verdict`,
`disjoint-attribute`.

Document-level findings (`duplicate-document-id`, `doc-token-collision`,
`unknown-upstream`) cannot be silenced with `reqmd-suppress`; only
`reqmd check --ignore <code>` drops them.

Suppress sparingly and locally. Prefer fixing the data or declaring an explicit
`requires-trace-from: []` over silencing a check the whole tree needs.

## Pitfalls

- **Exit 0 with warnings.** The single most common mistake. Broken refs and
  missing coverage pass CI. Check warnings explicitly.
- **Draft upstreams.** A `draft` inbound does not satisfy coverage even though
  the `trace:` is valid.
- **Predated pins** are data-integrity errors and are never auto-fixed.
- **Unqualified refs across submodules** can collide; prefer
  `document-id/ID`. A duplicate ID is reported as `duplicate-id` on the
  declaring requirement; there is no separate ambiguity finding.
- **Path-based upstream or the old document layer key** — both were removed. `upstream`
  is a flat list of document-id/type tokens; document type is `type`.
- **`document-id` is only what you declare** — reqmd never derives it from the
  folder name, and it must not collide with any declared `type`.
- **Item-ref links are horizontal** — they are checked for broken refs and stale
  pins, never enforced by `upstream`/coverage/cycle/disjoint/verdict checks.
- **`h1` is the document title**, never a requirement — don't look for it in
  `reqmd ls` requirements or trace to it.
- **`--filter` scopes coverage too** — not just reporting.
- Editing `external: true` or generated/imported documents by hand is usually
  wrong; regenerate them.

## Verification

- `reqmd check <root>` exits 0 and `--json` has `exit_code: 0` with zero
  ERROR-level checks.
- No new WARNING was introduced by the change (compare against the baseline).
- Any trace you added resolves: `reqmd ls <root> | grep '<TARGET-ID>'`.
- If you ran `repin`, a second `reqmd repin <root>` reports "no version-pin
  changes needed".
