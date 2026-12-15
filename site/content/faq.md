---
title: "FAQ"
description: "Frequently asked questions about reqmd — what it's for, how it works, and how it fits into your workflow."
weight: 6
---

Short answers, grouped by topic. Jump to a group, or type to filter the questions.

{{< faq-topics >}}

{{< faq-filter >}}

## Basics

<div class="faq-grid">

{{< details summary="What does reqmd do?" open="true" card="true" >}}
reqmd is a command-line tool for writing, linking, and checking requirements in plain Markdown. A requirement is a heading, a small YAML block, and some prose. `reqmd check` validates the block against the directory's JSON Schema and checks every cross-reference — broken links, missing coverage, cycles, stale version pins, failing verdicts — then exits 0 (valid), 1 (errors), or 2 (parse error).

The spec lives in text files in git, next to your code or in its own repo. No database, no server, no lock-in. It also exports HTML, CSV, and NDJSON tables.
{{< /details >}}

{{< details summary="What can I use reqmd for?" card="true" >}}
Any project where requirements must trace to each other, to tests, and to reviews:

- **Spec-first development** — write the requirement, then the test, then the code, all in one pull request.
- **Higher-level specification** — stakeholder needs, system requirements, software design, and test specs traced across a V-model. The spec can be a standalone repo at any level.
- **Verification tracking** — load CTRF results from CI and manual reviews from Markdown, and get a verdict per measure.
- **CI-gated traceability** — every pull request that touches the spec runs `reqmd check`.
- **Live review** — `reqmd serve` gives a live-reloading HTML preview while you edit.
{{< /details >}}

{{< details summary="Does reqmd only handle requirements, or also verification measures?" card="true" >}}
Both. A verification measure — test, review, inspection, analysis — is an ordinary requirement with a `verify` attribute. Results are loaded from CTRF or manual Markdown and become `RESULT:`/`TC:` nodes that trace back to the measure.

The full chain is **stakeholder need → system requirement → software requirement → test specification → test result**, checked link by link. An approved measure with no result warns (`missing-verdict`); a rolled-up fail errors (`failing-verdict`).
{{< /details >}}

{{< details summary="Does the spec need to live next to the code?" card="true" >}}
No. reqmd works on any directory of Markdown files. Many teams keep the spec in the same repository as the code so spec and code changes land in one pull request. A standalone requirements repository works just as well, and is often better for stakeholder and system specs reviewed by people outside the codebase.
{{< /details >}}

{{< details summary="How is reqmd different from a wiki or a Google Doc?" card="true" >}}
A wiki stores text; reqmd checks it. A broken trace link is a CI failure, not something a human has to notice. You also get structured export, version pins, status and disposition, and verification-result tracking — none of which a wiki has.
{{< /details >}}

</div>

## How it works

<div class="faq-grid">

{{< details summary="How does the GitHub review workflow work?" card="true" >}}
The spec is a Git repository — next to the code or on its own. Every change is a commit, and the workflow is the one your team already uses for code:

1. **Author.** Branch, edit the `.md` files, commit, push.
2. **Check locally.** Run `reqmd check --strict spec/`. Non-zero exit means fix it before pushing.
3. **Open a pull request.** The diff shows the requirement text, the trace link, and the schema change — the same artifact reviewers read for code.
4. **CI runs the check.** A failing `reqmd check --strict --json spec/` blocks the PR; the JSON is easy to post as a comment or annotation.
5. **Review.** Read the diff; run `reqmd serve spec/` if you want the rendered spec with links resolved.
6. **Merge.** The spec is consistent: no broken links, no missing coverage, no stale pins.

The point is that there is no separate tool, login, or review state. The diff is the review artifact; the check is the gate.
{{< /details >}}

{{< details summary="How does the trace check work?" card="true" >}}
reqmd builds a trace graph from every `trace:` link and checks it in one pass:

- **Broken references** — a `trace:` to an ID that exists nowhere.
- **Missing coverage** — a `requires-trace-from` expectation (the requirement's own, or the document's `x-reqmd.requires-trace-from` default) that no approved downstream requirement satisfies.
- **Circular dependencies** — a chain of traces that loops back.
- **Version pin staleness** — a downstream pinned to `SYS-001~3` while the upstream is version 5.
- **Missing and failing verdicts** — an approved measure with no result, or a rolled-up `fail`.

Cycles, version-pin mismatches, and failing verdicts are errors (exit 1). Broken references, missing coverage, and missing verdicts are warnings: shown, but not fatal unless you pass `--strict`.
{{< /details >}}

{{< details summary="How does the status lifecycle work?" card="true" >}}
Every requirement has a `status`: `draft` or `approved`. Only `approved` requirements count as coverage providers — a `draft` requirement can be referenced, but does not satisfy a `requires-trace-from` expectation. Extend the enum with `x-reqmd.additional-status-values`, or opt a document out of the gate with `x-reqmd.ignore-status: true`.

Requirements can also carry a `disposition`: `implemented`, `deferred`, or `rejected`. With `x-reqmd.mandatory-disposition: true`, every requirement in that document must declare one, and a non-`implemented` disposition needs a reason.
{{< /details >}}

{{< details summary="How do I load verification results?" card="true" >}}
Two formats, both via the repeatable `--results` flag:

- **CTRF JSON** from automated test runs. `extra.x-reqmd.id` attaches a result to a measure; `extra.x-reqmd.case` + `verifies` (or `verifies` alone, keyed by suite and name) synthesizes a `TC:<case>` that traces to the requirements it exercises.
- **Manual Markdown** for reviews, inspections, and analyses, using `x-reqmd.outcome`, `x-reqmd.verifier`, `x-reqmd.evidence`, `x-reqmd.verified-at`, and a `trace` to the measure.

Results merge latest-wins per (measure, case), and each measure's verdict rolls up over its own results plus its approved downstream test cases (any fail → fail, else inconclusive, else skipped, else pass). Draft and deferred/rejected measures are skipped. Tests that declare `x-reqmd` but bind nothing warn as `unbound-result`; `--ignore unbound-result` silences them.
{{< /details >}}

{{< details summary="Is there a web UI?" card="true" >}}
There is no separate web UI; the HTML export *is* the web UI. Run `reqmd serve spec/` for a live-reloading preview, or `reqmd export html spec/ -o docs/` and host the result as a static site.

The export has requirement cards, collapsible sections, a sidebar outline, upstream/downstream document-chain navigation, trace links, status filters, a theme toggle, and — with `--results` — verdict badges and expandable evidence.
{{< /details >}}

{{< details summary="What happens to headings without a `reqmd` block?" card="true" >}}
Nothing is dropped. Every heading becomes a node in the document's content tree:

- **Requirements** — headings followed by a `reqmd` block. The only nodes that validate, trace, filter, and count toward coverage.
- **Sections** — everything else: a heading without a block, plus prose before the first heading. Sections never validate, trace, or count toward coverage; whether one behaves as a folder or a leaf prose block is derived from its children.

Sections exist so `ls`, `stats`, CSV, and the HTML export stay faithful to the document as authored. `--filter` prunes requirements and then drops sections left empty, keeping a folder section while a matching requirement remains beneath it and keeping prose-only leaf sections.
{{< /details >}}

{{< details summary="Does reqmd work without Git?" card="true" >}}
Yes, for everything except `baseline diff`. The spec is plain files; Git is not required to validate, list, or export. `baseline diff` is the only command that calls `git archive` to read a tagged snapshot.
{{< /details >}}

{{< details summary="How do I use git submodules for configuration management?" card="true" >}}
Each team owns its requirements repo as a git submodule; a top-level repo assembles them into one tree that `reqmd check` validates as a whole.

```text
spec-assembly/
  stakeholder/        ← submodule: git@github.com:team/stakeholder-spec.git
  system/             ← submodule: git@github.com:team/system-spec.git
  software/           ← submodule: git@github.com:team/software-spec.git
  tests/              ← submodule: git@github.com:team/test-spec.git
```

Each submodule is a normal reqmd document directory with its own `schema.yaml`; the top-level repo holds only the references.

- **Cross-repo traces** resolve because every submodule is on disk under the checked root. Qualify with `document-id/ID` when two submodules share ID prefixes.
- **The baseline is the submodule pins.** `reqmd baseline diff v1.0 v2.0` reports requirement changes across all submodules plus which pins moved.
- **Review is a normal PR.** Bumping a pin shows the spec diff, CI checks the assembled tree, and the merge updates the baseline.
{{< /details >}}

{{< details summary="How do I avoid hard-coded parent paths in submodule schemas?" card="true" >}}
Give every independently maintained document a stable `x-reqmd.document-id` and a `x-reqmd.type`, and declare its upstream targets as flat token lists — paths are never part of upstream configuration. The tokens stay stable even when the submodule is mounted elsewhere.

```yaml
# system/schema.yaml
x-reqmd:
  type: system-requirements
  document-id: system
  upstream: [stakeholder-needs]   # type token: any document declaring this type is allowed
```

```yaml
# stakeholder/schema.yaml
x-reqmd:
  type: stakeholder-needs
  document-id: stakeholder
  requires-trace-from: [system]   # exact document-id: this specific document must trace up
```

Then reference by document ID in Markdown attributes:

```yaml
trace:
  - stakeholder/STK-001

requires-trace-from: [software-requirements]   # type token: any software-requirements document
```

Run `reqmd check --strict` from the assembled root: it discovers every schema below and resolves `document-id/requirement-id` references. A submodule validated alone cannot resolve references outside its checkout — an `unknown-upstream` warning (fuzzy hint included) or `unknown-coverage-source` is how an unresolved token shows up, while a cross-document trace outside the declared `upstream` tokens is ERROR `undeclared-upstream`. Omitted or empty `upstream` is a strict top boundary, and same-document traces are always allowed. `x-reqmd.upstream` token lists also drive boundary inference and the HTML document-chain cards without any hardcoded relative paths: real trace pairs are shown with counts, explicit document-id upstream targets with zero real traces appear muted/planned (hidden under `--filter`), type tokens with zero real traces are omitted, and traces that violate `upstream` are highlighted as violations. Declared `document-id` and `type` namespaces must be disjoint (`doc-token-collision`). See the [submodule quickstart](/quickstart/10-submodule-configuration/) and [Best practices](/best-practices/).
{{< /details >}}

{{< details summary="How do I link requirements down to the actual code?" card="true" >}}
Use the companion [`reqmd-code`](/import/reqmd-code/) tool. It walks C, C++, Go, Python, or Rust source with a tree-sitter grammar and emits every function, type, and method as a proxy requirement; [`reqmd-import`](/import/reqmd-import/) renders them into per-package `.md` requirements marked as generated.

Those proxies get requirement IDs in the same namespace as your spec, so the same `reqmd check` that catches a broken spec reference also catches a renamed or deleted implementation. The chain becomes **stakeholder need → system requirement → software requirement → test specification → test result → code implementation**.

`reqmd-code` is a separate Go module with its own release cadence. It supports Go, Python, C, C++, and Rust today.
{{< /details >}}

</div>

## Compared with other tools

<div class="faq-grid">

{{< details summary="How is reqmd different from OpenFastTrace?" card="true" >}}
OpenFastTrace (OFT) is the closest tool to reqmd: both keep specs as Markdown in git and check coverage in CI. The differences are in the model:

- **Typing.** reqmd validates each block against a JSON Schema 2020-12; OFT uses free-form artifact types, tags, and the `Needs:` / `Covers:` / `Depends:` keywords.
- **Versioning.** reqmd keeps `version` separate from the ID and checks `~N` pins on links (`reqmd repin` fixes them); OFT's revision is part of the item ID (`req~login~1`), and raising it voids existing links.
- **Verification.** reqmd ingests runtime pass/fail results (CTRF or manual Markdown) and gates on the outcome; OFT tracks test coverage statically, through tags in test source and Gherkin scenarios.
- **Runtime.** reqmd is a single Go binary; OFT is Java.

Both detect broken links, missing coverage, outdated revisions, and cycles. See the [full comparison](/compare/#reqmd-vs-openfasttrace).
{{< /details >}}

{{< details summary="How is reqmd different from Jama / Polarion / DOORS?" card="true" >}}
They are database-backed suites; reqmd is files in git. What files buy you: offline single-binary validation in CI, branch/merge/pull-request review, git submodules for multi-team composition, and editing in any editor.

What the suites still do better: named approvers with electronic signatures, per-object access control, and an audit trail the auditor reads in the tool. They also have their own configuration management — DOORS Next streams and change sets, Jama branch/compare/merge — which reqmd replaces with git rather than matches.

Many regulated teams use both: reqmd for the engineering spec developers read and review, the suite as the compliance record. See the [full comparison](/compare/#reqmd-vs-database-backed-rm-suites).
{{< /details >}}

</div>

## Schema & data

<div class="faq-grid">

{{< details summary="What is the schema.yaml for?" card="true" >}}
Each document directory has a `schema.yaml` declaring the attributes a requirement there carries — names, types, and which are required. It is standard [JSON Schema 2020-12](https://json-schema.org/draft/2020-12/schema) in YAML, so validation, enums, and type checking come for free. The `x-reqmd` block adds reqmd-specific options: the document's `type`, `document-id`, `id-prefix`, flat `upstream` token list, coverage defaults, and check toggles.

The `x-reqmd` block is validated strictly when the schema compiles: an unknown key (a typo such as `id_prefix`, or the removed `level` key which reports that it was renamed to `type`), a wrong-typed field, a path-like or duplicate token, or a map/object `upstream` is a parse error for that document — it appears as a `PARSE ERROR` row, the rest of the tree is still checked, the document's requirements are reported as unvalidated, and the run exits 2. It is never silently dropped, because dropping it would also lose the document-id, type, id-prefix, and status settings in the same block.

One schema per directory lets each team or V-model layer define its own attributes independently. See the [cheat sheet](/cheat-sheet/) for the full `x-reqmd` reference.
{{< /details >}}

{{< details summary="What is the `type` directive in `x-reqmd` for?" card="true" >}}
`x-reqmd.type` names a document's role in the V-model (`stakeholder-needs`, `system-requirements`, `software-requirements`, `test-specs`). It is a token (`^[a-z0-9_-]+$`).

It has **one selector use**: an `upstream` or `requires-trace-from` token can name a document `type` instead of a `document-id`. reqmd then resolves it to *every* document declaring that type, so a system requirement can write `upstream: [stakeholder-needs]` or a stakeholder document `requires-trace-from: [system-requirements]` and cover every document of that type at once. Multiple tokens in one list are ANDed; documents sharing a type are ORed. Use an explicit `document-id` token when one specific document is mandatory.

```yaml
# system/schema.yaml
x-reqmd:
  type: system-requirements
  document-id: system
  upstream: [stakeholder-needs]        # matches by type
  requires-trace-from: [software-requirements]
```

Tokens may mix `document-id` and `type`, but the two declared namespaces must be globally disjoint (`doc-token-collision`). `document-id` is empty unless explicitly declared — reqmd never derives it from a folder name. An unknown token warns as `unknown-upstream` or `unknown-coverage-source` with a fuzzy did-you-mean hint. Path-based upstream entries (a path map or `../` tokens) were removed; `upstream` is a flat token list. Both token lists drive boundary inference and the hybrid HTML document-chain cards. See the [cheat sheet `x-reqmd` options](/cheat-sheet/#x-reqmd-options) and [Best practices](/best-practices/).
{{< /details >}}

{{< details summary="Can reqmd import or export Excel, Word, or ReqIF?" card="true" >}}
Not built in. The data model — Markdown plus a YAML `reqmd` block — is simple enough for a one-time script: imports can emit the [exchange format v1](/exchange/) and let `reqmd-import` render it (a DOORS/codeBeamer CSV reader ships in `python/examples/csv_import.py`), and exports can start from `reqmd ls --json`.

The companion [`reqmd-code`](/import/reqmd-code/) handles C, C++, Go, Python, and Rust via tree-sitter. A ReqIF reader that produces the same exchange format is the most likely path to native ReqIF support.
{{< /details >}}

{{< details summary="Does reqmd work with my issue tracker (Jira, GitHub Issues, Linear)?" card="true" >}}
No native integration. Put the issue key in a custom attribute (e.g. `jira: PROJ-123`) and search it via `reqmd ls --json` or `reqmd stats --json`. The issue tracker is a downstream consumer of the spec, not a source.
{{< /details >}}

{{< details summary="How do I get my spec into Databricks, Snowflake, or BigQuery?" card="true" >}}
Use `reqmd export json`, which writes the tree as four flat [NDJSON](https://ndjson.org/) files — one JSON object per line, the format warehouses ingest natively. No connector, SDK, or credentials: the command writes files, your pipeline loads them.

```sh
reqmd export json requirements/ -o json-out/ --results ci-artifacts/
```

| File | One row per | Join on |
| --- | --- | --- |
| `requirements.ndjson` | authored requirement (sections are never rows) | `id` |
| `traces.ndjson` | declared `trace:` reference of an exported requirement | `from`, `to` |
| `results.ndjson` | measure verdict (always written; empty without `--results`) | `measure_id` |
| `findings.ndjson` | `check` finding (ERROR and WARNING) | `req_id` |

The seven built-ins — `trace`, `requires_trace_from`, `status`, `disposition`, `disposition_reason`, `version`, `verify` — are promoted to snake_case columns; your own schema attributes stay in `attrs` with their native JSON types. Unset strings are `""`; unset collections, `version`, `pin`, and `attrs` are `null`. A `traces.ndjson` row's `to` is the bare target ID (the `doc-id/` qualifier lives in `doc_id`), and `ref` keeps the raw source form. So a dashboard is ordinary SQL:

```sql
-- coverage holes: requirements nothing downstream traces to
SELECT r.id, r.title
FROM   requirements r
LEFT   JOIN traces t ON t.to = r.id
WHERE  r.requires_trace_from IS NOT NULL AND t.from IS NULL;

-- current verdict per measure
SELECT measure_id, outcome, source FROM results;
```

Two properties make it safe to run on every build:

- **Pure function of (tree + results).** No cursor, no `--since`, no state: re-running on the same tree produces byte-identical files.
- **No history in reqmd.** Add a `run_at` or `git_tag` column when loading, and keep each build's snapshot as a partition. Spec history stays in Git (`reqmd baseline diff` compares it).

A dangling trace appears twice on purpose: once in `traces.ndjson` with `"resolved": false`, once in `findings.ndjson` — count broken links or filter them out, your choice. Full flags: [cheat sheet](/cheat-sheet/#reqmd-export-json--export-ndjson-tables-for-reporting-platforms).
{{< /details >}}

</div>

## Variants & configuration

<div class="faq-grid">

{{< details summary="Can I manage multiple product variants in one spec tree?" card="true" >}}
Yes. reqmd deliberately has no built-in "variants" feature — you declare a `variant` array attribute in `schema.yaml` like any other, tag each requirement, and scope reporting with `--filter "<expr>"` (the live preview filters in the browser instead). One tree serves any number of configurations — Base, Premium, Sport, or platforms, regions, owners — with no extra files, branches, or vocabulary.
{{< /details >}}

{{< details summary="How do I include requirements that apply to all variants?" card="true" >}}
A requirement with no `variant` attribute is common to all, but the bare filter `"X" in variant` matches only requirements explicitly tagged X. Add the absence case when you want the whole configuration view:

```sh
reqmd check spec/ --filter '"Premium" in variant or variant == nil'
```

Use the bare form when you want only that configuration's specific requirements.
{{< /details >}}

{{< details summary="Is coverage checking variant-aware?" card="true" >}}
Yes. With `--filter` active, coverage is evaluated within the filtered subset only, in both directions: a filtered-out requirement can neither require nor provide coverage. A Base-only requirement therefore needs a Base implementation or test — if its only provider is a Premium-only requirement, that provider is filtered out of the Base view and the Base requirement is reported uncovered, which is the check telling you the configuration has no implementation of its own. Note the bare `"Base" in variant` view keeps only Base-specific requirements; add `or variant == nil` to keep the common-to-all ones too. Without `--filter`, coverage is computed across the whole tree.
{{< /details >}}

{{< details summary="How do I catch a trace link between incompatible variants?" card="true" >}}
Use `--disjoint-check <attr>` — generalized, not variant-specific:

```sh
reqmd check spec/ --disjoint-check variant
```

For every trace link it checks that both requirements share at least one value of the named array attribute. Zero intersection is an error — a `variant: [Sport]` requirement tracing to `variant: [Base]` exists in no real configuration. Empty or absent values are exempt ("applies to all"). Declare it once with `x-reqmd.disjoint-check: variant` to enforce it on every check.
{{< /details >}}

{{< details summary="How do I produce a &quot;what Premium adds over Base&quot; report?" card="true" >}}
Run the same ref pair twice, once per view — the spec root is the first
positional argument, and no branches or tags are needed:

```sh
reqmd baseline diff . HEAD~1 HEAD --filter 'variant == nil or "Base" in variant'
reqmd baseline diff . HEAD~1 HEAD --filter '"Premium" in variant or variant == nil'
```

Each output is a semantic diff (added, removed, modified, with attribute-level detail) generated from one commit — a configuration-management evidence artifact. The same flag scopes a two-tag diff: `reqmd baseline diff . v1.0.0 v1.1.0 --filter '"Premium" in variant'`.
{{< /details >}}

{{< details summary="Can I validate every variant in CI?" card="true" >}}
Yes — one `reqmd check` per configuration in a CI matrix, each with `--filter "${{ matrix.filter }}" --json`. The JSON summary records the filter in a `"filter"` field. Add a `--disjoint-check variant` job to catch cross-configuration trace mistakes. Full example: [Step 14 — Variant management](/quickstart/14-variant-management/).
{{< /details >}}

{{< details summary="What does the filter expression language support?" card="true" >}}
`--filter` uses [expr-lang](https://expr-lang.org/) against each requirement's attribute map. The common operators:

- `==`, `!=` — e.g. `status == "approved"`
- `in` — array membership, e.g. `"Premium" in variant`
- `and`, `or`, `not` — boolean composition
- `contains`, `startsWith`, `endsWith` — e.g. `id startsWith "SYS-"`
- `variant == nil` — attribute absence / "common to all"

Built-in variables: `id`, `title`, `status`, `disposition`, `trace`, `version`. A reference to an attribute declared in no `schema.yaml` is a compile-time error, so typos fail fast instead of silently matching nothing. `--relaxed-filter` downgrades that to a warning and also allows attributes present on requirements but declared in no schema.

`--filter` is available on `check`, `watch`, `ls`, `stats`, `export csv`, `export html`, `export json`, and `baseline diff`. `serve` has no filter flag — the viewer filters in the browser.
{{< /details >}}

{{< details summary="Do I need separate branches for each variant?" card="true" >}}
No — that is the point. Variant differences live in the `variant` attribute of individual requirements, not in forked trees. The filter creates the views, `baseline diff --filter` creates the "A vs B" evidence, and the CI matrix validates each view. One tree, one review process, no divergent branches to reconcile.

A branch is for change-in-progress that reconciles: it merges back or is discarded. It is the wrong tool when the difference is permanent — long-lived variant branches lose single-tree validation, and long-lived branches that are really a separate product rot and cannot release independently (that is a fork). **If your branch will never merge and never die, it is not a branch.** See [Branches](/structure/#branches).
{{< /details >}}

{{< details summary="How do I choose between branches, variant attributes, forks, submodules, and subtrees?" card="true" >}}
Three axes of divergence, one decision flow:

```mermaid
flowchart TD
  Q1{"Reconcile?<br/>merge or die"}:::decision
  BR["Branch<br/>same repo · temporary"]:::branch
  Q2{"Release &amp; review<br/>independently?"}:::decision
  FK["Fork<br/>separate repo · own check"]:::fork
  VR["Variant attribute<br/>one tree · one check"]:::variant

  Q1 -->|yes| BR
  Q1 -->|no| Q2
  Q2 -->|yes| FK
  Q2 -->|no| VR

  classDef decision fill:#fffbeb,stroke:#b45309,stroke-width:1.5px,color:#18181b
  classDef branch fill:#fce8e6,stroke:#ea4335,stroke-width:2px,color:#18181b
  classDef fork fill:#f3e8fd,stroke:#9c27b0,stroke-width:2px,color:#18181b
  classDef variant fill:#fef3e8,stroke:#fbbc04,stroke-width:2px,color:#18181b
```

The primary test is **independence**: if the two things release and review independently, they are a fork; if they must ship together from one commit and share one review, they are variants. The reqmd corollary is the **validation test**: if they must pass `check` against each other in one tree, they are variants. **Submodules and subtrees** are orthogonal — ownership and assembly mechanisms that compose with all three, not a fourth axis.

Full guide: [Structure](/structure/).
{{< /details >}}

{{< details summary="When should I fork vs depend on a library at a pinned version?" card="true" >}}
Discriminate by intent. **Fork** if you own and evolve a copy of the library's requirements: they are your starting point, you change them, track upstream, and pay the merge-conflict tax on local edits. **Submodule** if you consume them at a pinned commit and never modify them: your requirements `trace:` up with pins (`LIB-001~2`) and `reqmd repin` updates them on a bump. **Subtree** if you modify the files but want them tracked in your own repo without hosting a fork — vendor with `git subtree add` and re-merge with `git subtree pull`.

Full comparison: [Forks](/structure/#forks).
{{< /details >}}

{{< details summary="What's the difference between a raw-git fork and a GitHub/GitLab fork?" card="true" >}}
Same axis — a separate repo that releases independently. A host fork records parent metadata and adds a sync UI plus the contribute-back-via-PR flow; a raw clone with an upstream remote gives the same git capability without the host record. Under the hood both are `git fetch upstream && git merge`, and reqmd sees both as a repo to validate independently. See [Forks](/structure/#forks).
{{< /details >}}

</div>

## CI & performance

<div class="faq-grid">

{{< details summary="Can I run reqmd in CI without a database?" card="true" >}}
Yes — no database, daemon, or state. Each check is self-contained; pin the version in CI:

```yaml
- run: go install github.com/dVoo/reqmd/cmd/reqmd@<pinned-version>
- run: reqmd check --strict --json requirements/ > report.json
- run: reqmd check --strict requirements/ --results ci-artifacts/
```

Use `--json` for programmatic parsing, plain output for humans, and `--strict` on the gate — see [CI & performance](#ci--performance) for why warnings should fail the build and why the whole tree must be checked.
{{< /details >}}

{{< details summary="Does reqmd scale to my 50,000-requirement spec?" card="true" >}}
Yes. On a connected 100,000-requirement V-model, `reqmd check` takes 1.6 s and 434 MB; at 200,000 it takes 3.0 s and 825 MB — roughly 15 µs and 4 KB of peak memory per requirement. A 50,000-requirement spec lands under a second. Reading and schema-validating the Markdown is two thirds of that; the trace graph is a fifth and the checks under a tenth. Numbers and hardware: [benchmarks page](/benchmarks/).
{{< /details >}}

{{< details summary="Do warnings fail the build?" card="true" >}}
By default, no: only ERROR-level findings exit 1, so broken references, unknown coverage sources, unknown upstream tokens, untraced requirements and missing downstream coverage exit 0. `reqmd check --strict` makes any WARNING fail too, and `--json` records it as `"strict": true` in the summary. Use `--strict` as the CI gate; without it a partially assembled or half-linked tree goes green.
{{< /details >}}

{{< details summary="Why can't I check just the directory that changed?" card="true" >}}
Because a `trace:` reference is resolved against the tree you hand to `reqmd check`, and trace chains cross document directories. Check one document in isolation and its outgoing references resolve nowhere: the run either fails on references that exist elsewhere in the repo, or passes without ever proving the chain is intact. The graph is built from the whole tree in a fraction of a second for a normal spec, so check the assembled root (submodules included) and narrow the *reporting* with `--filter`, which still resolves refs against the full tree. While editing, `reqmd watch <root>` keeps the tree resident and re-runs the complete check after each save.
{{< /details >}}

{{< details summary="What do the check / warning / error symbols mean?" card="true" >}}
Three levels:

- `✅` — passes schema validation and all required trace checks.
- `⚠` — valid, but with a warning (broken reference, untraced, missing verdict). Warnings do not affect the exit code unless `--strict` is set, in which case any warning exits 1.
- `❌` — fails validation or has an error (cycle, missing required attribute, failing verdict). Errors exit non-zero.

Only errors change the exit code by default; `--strict` is the CI gate that also fails on warnings.
{{< /details >}}

{{< details summary="Can I query the trace graph with a database language?" card="true" >}}
Yes — with SQL, not Cypher. `reqmd export json <root> -o out/` writes
`traces.ndjson`, one row per declared trace ref with `from`, `to`, `resolved`,
`pin` and `doc_id`, alongside `requirements.ndjson`. Load both into any
warehouse (Databricks, Snowflake, BigQuery) or `jq`/DuckDB locally and the
graph is a join. There is no bundled graph database, no build tag, and no Cgo:
the binaries are pure Go.
{{< /details >}}

</div>

## Still have questions?

- [Quickstart](/quickstart/) — most "how do I…" questions are answered step by step.
- [Cheat sheet](/cheat-sheet/) — every command and the full schema reference.
- [Use cases](/use-cases/) — what reqmd is for, and what it is not.
- [Compare](/compare/) — how reqmd stacks up against other tools.
- [GitHub issues](https://github.com/dVoo/reqmd) — ask or report.
