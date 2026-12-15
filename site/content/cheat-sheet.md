---
title: "Cheat sheet"
description: "Full reqmd command reference with example outputs and schema.yaml options — every command, every flag, every x-reqmd option."
weight: 4
---

A quick reference for every reqmd command and every `schema.yaml` option. Each command shows real output from the bundled `spec/` or `quickstart/` trees. Bookmark this page.

## Command overview

### `reqmd check` — validate requirements and trace links

The main command. Recursively finds all `schema.yaml` files under the given directory and validates every `.md` file with requirement `reqmd` blocks.

```sh
reqmd check spec/                          # validate everything under spec/
reqmd check spec/ --json                   # JSON output for CI parsing
reqmd check spec/ --results ci-out/        # load verification results
reqmd check spec/ --results ci-out/ --results reviews/
reqmd check spec/ --strict                 # exit 1 on any WARNING-level finding too
reqmd check spec/ --ignore version-pin     # drop findings by check code (repeatable)
reqmd check spec/ --filter 'priority == "Critical"'   # only matching requirements
reqmd check quickstart/14-variant-management/ --disjoint-check variant   # ERROR on cross-configuration trace links
```

**Exit codes:** 0 = all valid, 1 = validation errors, 2 = a parse error — a `.md` file that cannot be read or parsed (broken `reqmd` YAML, unclosed frontmatter, a non-regular file) or a document's `schema.yaml` that does not compile (not valid JSON Schema, a wrong `$schema`, a `$ref` that resolves to nothing). A parse error is a `PARSE ERROR` row in the report, not an abort: the command still prints its normal output and exits 2, and `--json` always emits the report with `parse_errors` filled and `"exit_code": 2`. A command that cannot run also exits 1, and that is not a verdict on the requirements: an unusable flag value (a `--schema-dir` that does not exist), an unreadable root, or a tree with no `schema.yaml`. **A schema *directory* that cannot be indexed — invalid YAML, or one `$id` declared by two files — is in that exit-1 class, not the exit-2 one**: the registry every document compiles against is built once per invocation, so the failure is a broken input to the run rather than a finding about a document, and the message names the offending file. Nothing was validated, so read the message — it names the directory, root or missing schema — instead of treating the 1 as "your requirements are invalid".

**Accounting:** `summary.total` counts distinct requirement IDs (a duplicated ID is one requirement), `valid + invalid == total`, and a requirement carrying any ERROR is invalid once. A document whose schema failed to compile is reported as unvalidated — the text says `not validated: schema did not compile`, the JSON omits that requirement's `valid` field, and its requirements are left out of `total`/`valid`/`invalid`.

**Checks run:** schema validation; token checks (`duplicate-document-id`, `doc-token-collision`, `unknown-upstream`, `undeclared-upstream`, `missing-coverage`, `unknown-coverage-source`); broken references (`broken-ref` WARNING for traces, ERROR naming the field for `format: item-ref`); circular dependencies; version-pin staleness (ERROR for traces, WARNING naming the field for item-ref pins); disjoint attributes (`--disjoint-check`); missing verdict; failing verdict; unbound-result.

**Verification results:** CTRF `extra.x-reqmd` supports `id` (bind directly to a measure), `case` (stable case identity), `verifies` (requirements a synthesized test case exercises) and `description` (case body). Verdicts roll up strictly over a measure's own results plus its approved downstream test cases (any `fail` → fail, else inconclusive → inconclusive, else skipped → skipped, else pass); deferred/rejected measures are skipped. A manual-results `schema.yaml` compiles against the invocation's single registry — the `.reqmd/schemas/` directories discovered from the spec root plus `--schema-dir`/`REQMD_SCHEMA_DIR` — so it may compose a vendored base by `$id` or by a relative `$ref` confined to the repository boundary; a results directory never gets an auto-discovered `.reqmd/schemas/` of its own. Uninstrumented tests are skipped silently; a test that declares `x-reqmd` but binds nothing warns as `unbound-result` (silence it with `--ignore unbound-result`). Result-attributed findings appear in the `Verification results` section / JSON `results` array.

**Filters:** `--filter "<expr>"` scopes the check to requirements matching an expr-lang expression (see [Filter expressions](#filter-expressions)). Coverage is computed within the filtered subset, so a filtered-out requirement can neither require nor provide coverage. `--disjoint-check <attr>` verifies that every trace link has at least one overlapping value for the named array attribute (zero intersection → ERROR). With `--json`, the summary gains a `"filter"` field recording the active expression.

{{< details summary="Example output (`reqmd check quickstart/02-trace-your-spec/`)" >}}
```text
=
Schema : software-requirements — Software Requirements
File   : quickstart/02-trace-your-spec/software  (1 requirements)
=
  ✅  SW-001  all attributes valid

=
Schema : stakeholder-goals — Stakeholder Goals
File   : quickstart/02-trace-your-spec/stakeholder  (1 requirements)
=
  ✅  STK-GOAL-001  all attributes valid

=
Schema : system-requirements — System Requirements
File   : quickstart/02-trace-your-spec/system  (1 requirements)
=
  ✅  SYS-001  all attributes valid

=
Schema : test-specs — Test Specifications
File   : quickstart/02-trace-your-spec/tests  (2 requirements)
=
  ✅  TEST-001  all attributes valid
  ✅  TEST-002  all attributes valid

Summary: 5 total, 5 valid, 0 invalid, 0 parse errors
```
{{< /details >}}

{{< details summary="Example JSON output (`reqmd check --json quickstart/02-trace-your-spec/`)" >}}
```json
{
  "documents": [
    {
      "path": "quickstart/02-trace-your-spec/software",
      "schema_title": "software-requirements — Software Requirements",
      "requirements": [
        {
          "id": "SW-001",
          "valid": true
        }
      ],
      "req_count": 1
    },
    {
      "path": "quickstart/02-trace-your-spec/stakeholder",
      "schema_title": "stakeholder-goals — Stakeholder Goals",
      "requirements": [
        {
          "id": "STK-GOAL-001",
          "valid": true
        }
      ],
      "req_count": 1
    },
    {
      "path": "quickstart/02-trace-your-spec/system",
      "schema_title": "system-requirements — System Requirements",
      "requirements": [
        {
          "id": "SYS-001",
          "valid": true
        }
      ],
      "req_count": 1
    },
    {
      "path": "quickstart/02-trace-your-spec/tests",
      "schema_title": "test-specs — Test Specifications",
      "requirements": [
        {
          "id": "TEST-001",
          "valid": true
        },
        {
          "id": "TEST-002",
          "valid": true
        }
      ],
      "req_count": 2
    }
  ],
  "parse_errors": [],
  "summary": {
    "total": 5,
    "valid": 5,
    "invalid": 0,
    "parse_errors": 0,
    "warnings": 0
  },
  "version": 1,
  "exit_code": 0
}
```
{{< /details >}}

### `reqmd watch` — keep the tree resident and re-check on every save

The interactive form of `check`: the process stays in the foreground until
Ctrl-C, re-parses only the file that changed, and re-runs the **complete**
check pass over the whole tree, so cross-document trace refs resolve exactly as
in a cold run. Each cycle reports how many **documents** changed (a cycle that
re-reads several files of one document counts it once), never a raw file count. A
results-only cycle says `results changed` in text mode, while `--json` reports
`"changed": 0` and carries no `results` field — the reloaded verdicts show in the
counts, not in a flag. Once it starts it never exits
non-zero — a watch session reports
what is wrong and keeps watching. A session that cannot start at all (an
unusable `--schema-dir`, an unreadable root, a `--filter` that does not compile
against the schemas on disk) exits 1 like any other command,
because nothing was checked. Its policy flags are exactly those of `reqmd check`.

```sh
reqmd watch spec/                        # watch, human-readable cycles
reqmd watch spec/ --strict --ignore version-pin
reqmd watch spec/ --json --debounce 500ms  # one NDJSON event per cycle
```

`--debounce <dur>` (default `200ms`) sets the file-event window; `--json`
writes one NDJSON event per cycle. Everything else is a `check` policy flag:
`--strict`, `--results`, `--filter`, `--relaxed-filter`, `--disjoint-check`,
`--ignore`.

A cycle that cannot be applied — the `--filter` stopped compiling once a schema
was repaired, a schema directory that cannot be indexed — is one such event with
`"event": "error"`, the message, and `"exit_code": 1` (the code a cold run fails
the same problem with). Its `reqs`, `errors` and `warnings` are `0` by
construction — the event publishes no report — so read `exit_code` and `error`,
never the counts. The previous cycle's report and counts stay as they were
rather than being replaced by a tree the session could not check, the session
stays alive, and the next cycle re-reads the whole tree, so it converges on what
a cold `check` would report. While it has no compiled filter the session never
evaluates the tree unfiltered.

One difference from `check` is worth knowing: a document directory reachable
only through an in-tree symlink is found by `check`, because discovery follows
the link, but is **not watched** — the directory walk that installs the watches
does not descend a symlink. An edit there is not picked up by an ordinary edit
elsewhere either, because an incremental cycle re-reads only the paths its batch
names: it is observed only by a cycle that re-reads the whole tree — an edit to
or the deletion of a document's own `schema.yaml`, an event under `.reqmd` or a
schema directory, a schema directory appearing, a new document directory
appearing, a cycle recovering from a failure or from a `--filter` that no longer
compiles, a watcher overflow, or a restart.

### `reqmd ls` — list all content

Prints a table of every node in document order, with a leading `Kind`
column (`req` / `section`). Requirements show all schema attributes;
sections show their heading text.

```sh
reqmd ls spec/                # table output
reqmd ls spec/ --json         # JSON output (rows array with a kind field)
reqmd ls spec/ --filter 'priority == "Critical"'   # matching requirements plus sections still holding one
```

{{< details summary="Example output" >}}
```text
=== spec/02-system ===
Kind       | ID                       | priority     | trace        | disposition  | disposition-reason | requires-trace-from | version      | status       |
-------------------------------------------------------------------------------------------------------------------------------------------------
req        | SYS-FMT-001: Markdown requirement format | Critical     | ["STK-GOAL-001","ASP-SR-001","ASP-SR-003","ASP-SR-020"] |              |              |              |              | approved     |
req        | SYS-FMT-002: Built-in attribute system | Critical     | ["STK-GOAL-002","ASP-SR-007","ASP-SR-013"] |              |              |              |              | approved     |
req        | SYS-FMT-003: Schema.yaml document configuration | Critical     | ["STK-GOAL-003","ASP-SR-002","ASP-SR-009","ASP-SR-015"] |              |              |              |              | approved     |
... (19 requirements total)
```
{{< /details >}}

### `reqmd stats` — attribute-value breakdown per document

Shows how many requirements have each attribute value, grouped by document directory, plus item counts and a node-kind (`kind`) breakdown.

```sh
reqmd stats spec/             # table output
reqmd stats spec/ --json      # JSON output
reqmd stats spec/ --filter 'priority == "Critical"'   # scope to matching requirements
```

`--relaxed-filter` downgrades a filter that names an undeclared attribute to a warning (also on `check`, `export`, and `baseline diff`).

{{< details summary="Example output" >}}
```text
Requirements: 19
Documents:    1

=== spec/02-system (19 reqs) ===
  priority:
    Critical             6
    High                 8
    Medium               5
  status:
    approved             19
```
{{< /details >}}

### `reqmd init` — scaffold a new project

Creates a directory with `schema.yaml` and an example `.md` file.

```sh
reqmd init my-project/                              # generic template (default)
reqmd init my-project/ --preset aspice --id-prefix REQ  # ASPICE-oriented template with safety attributes
reqmd init my-project/ --preset results --id-prefix VR  # manual verification results template
reqmd init my-project/ --preset ./my-preset/        # custom preset directory
reqmd init my-project/ --force                      # overwrite existing
```

**Built-in presets:** `generic` (default), `aspice` (ASPICE-oriented with safety attributes), `results` (manual verification results).

{{< details summary="Example output" >}}
```text
Initialized generic requirements in /tmp/my-project/
  /tmp/my-project/schema.yaml
  /tmp/my-project/requirements.md
Run: reqmd check /tmp/my-project/
```

Generated `schema.yaml`:

```yaml
x-reqmd:
  type: "requirements"
  document-id: "my-project"
  id-prefix: REQ
$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "my-project"
title: "my-project Requirements"
type: object
properties:
  owner:
    type: string
    description: "Responsible person or team"
additionalProperties: false
```

Generated `requirements.md` (excerpt):

````text
## REQ-001
```reqmd
status: draft
owner: Team Alpha
```
The system shall provide a login mechanism.

*Rationale: Authentication is required for secure access.*
````
{{< /details >}}

**Flags:**

| Flag | Description |
|------|-------------|
| `--preset <name\|dir>` | Built-in preset name or path to a custom preset directory |
| `--id-prefix <prefix>` | ID prefix for requirements (e.g. `SYS-`, `REQ-`) |
| `--force` | Overwrite existing files |

### `reqmd serve` — live-reloading HTML preview

Watches the spec tree and serves a live HTML preview via HTTP. Re-parses, re-checks, and re-exports on every file change. The browser auto-reloads via Server-Sent Events.

```sh
reqmd serve spec/                           # default: localhost:8080
reqmd serve spec/ --addr :9090              # custom port
reqmd serve spec/ --open                    # open the preview in a browser
reqmd serve spec/ --debounce 500ms          # widen the file-event window
reqmd serve spec/ --results tests/ --results reviews/
reqmd serve spec/ --semantic                 # hybrid full-text + vector search
reqmd serve spec/ --semantic-model multilingual
```

`reqmd serve` always serves the whole tree — narrowing to one configuration
happens in the HTML itself, where the toolbar's attribute menus write
`f=attr:value` into the page URL.

The command palette (⌘K / Ctrl+K) searches through
`/api/search`, which returns ranked hits plus counts per document, type, status
and verdict; on document pages it offers an "All docs | This doc" scope. Item-ref
attribute values are searchable like any attribute value; the response's facets
and filters use the `type` key (document type, not node kind). **Semantic search is opt-in**: `--semantic` loads a local embedding
model in the background and fuses vector matches into the ranking. It costs a
weights download (tens to hundreds of megabytes, model-dependent) plus resident
vectors. The presets are `blink-8m` (default), `multilingual`, and `base-4m`
(16 MB, 128d, the smallest); the first load downloads weights into
`REQMD_MODEL_DIR`, an existing `GO_POTION_HOME`, or `<user cache>/reqmd/models`,
and prints the chosen preset and cache directory.
Until the index is ready the palette answers from full-text search, and every
degradation — model unavailable, tree over `--semantic-max-reqs`, vectors over a
quarter of the process memory limit — leaves full-text search working with the
state shown in the palette.

{{< details summary="Example output" >}}
```text
reqmd serve spec/
  serving http://localhost:8080
  watching spec/ ...
  initial build: <N> reqs, <M> docs
  [10:24:11] 1 document changed: ✅  <N> reqs, 0 errors, 0 warnings (48ms)
  [10:24:19] 1 document changed: ✅  <N> reqs, 0 errors, 0 warnings (52ms)
```
{{< /details >}}

| Flag | Description |
|------|-------------|
| `--addr <addr>` | HTTP server address (default: `localhost:8080`) |
| `--open` | Open the preview URL in the default browser once the server is listening |
| `--debounce <dur>` | Debounce window for file events (default: `200ms`) |
| `--results <path>` | Load verification results and render verdict badges (repeatable). Also watched for changes. |
| `--semantic` | Fuse semantic (embedding) matches into `/api/search` |
| `--semantic-model <preset>` | `blink-8m` (default), `multilingual`, or `base-4m`; implies `--semantic` |
| `--semantic-max-reqs <n>` | Disable semantic search above this requirement count (default `50000`; `0` = unlimited; negative is an error) |

Environment: `REQMD_SEMANTIC_MODEL` selects the preset for a run that is already
semantic-enabled (it never turns it on), and `REQMD_MODEL_DIR` (else an existing
`GO_POTION_HOME`, else `<user cache>/reqmd/models`) is where the weights live.

### `reqmd export csv` — export to CSV

One CSV file per document directory (`<dirname>-requirements.csv`). When two
documents' directories share a leaf name (`…/x/api` and `…/y/api`), the parent
directory is added — `x-api-requirements.csv`, `y-api-requirements.csv` — so the
second never silently overwrites the first.

```sh
reqmd export csv spec/ -o csv-out/
reqmd export csv spec/ -o csv-out/ --results ci-out/
reqmd export csv spec/ -o csv-out/ --filter 'priority == "Critical"'
```

With `--results`, adds `Verdict`, `Verdict Source`, and `Verdict Cases` columns.

> [!WARNING]
> **Cell values are passed through faithfully — reqmd does not neutralise
> spreadsheet formulas.** A value starting with `=`, `+`, `-` or `@` is written
> as-is, so Excel or Sheets will evaluate it when the file is opened. If you
> export untrusted or imported content, treat it as a formula-injection risk and
> sanitise at the source (or open the CSV with formulas disabled).

{{< details summary="Example output" >}}
```text
Wrote csv-out/00-aspice-requirements.csv
Wrote csv-out/01-stakeholder-requirements.csv
Wrote csv-out/01a-aspice-stakeholder-requirements.csv
Wrote csv-out/02-system-requirements.csv
...
Wrote csv-out/03-software-requirements.csv
Wrote csv-out/04-tests-requirements.csv

One CSV file per document of the bundled spec/ tree, a few thousand
requirements in all (including the generated code-proxy documents)
```

Each CSV has columns: `Kind, ID, Title, <schema attributes>, Body, Rationale`.
Rows are emitted in document order for every kept node — requirements and
sections alike (a `section` row carries its heading text and no attributes).
{{< /details >}}

### `reqmd export html` — export to HTML

A project home (`index.html`) plus one standalone HTML file per document, with a server-rendered Document view plus on-demand Table, Trace, and Coverage views, a compact sticky app bar, trace links, and a ⌘K command palette.

```sh
reqmd export html spec/ -o html-out/
reqmd export html spec/ -o html-out/ --results ci-out/ --results reviews/
reqmd export html spec/ -o html-out/ --filter 'priority == "Critical"'
```

With `--results`, renders color-coded verdict badges (pass/fail/skipped/inconclusive) on measure cards.

{{< details summary="Example output" >}}
```text
Wrote html-out/00-aspice-requirements.html
Wrote html-out/01-stakeholder-requirements.html
Wrote html-out/01a-aspice-stakeholder-requirements.html
Wrote html-out/02-system-requirements.html
Wrote html-out/03-software-requirements.html
... one page per imported document directory, in tree order
Wrote html-out/04-tests-requirements.html
Wrote html-out/search-index.js
Wrote html-out/index.html
```

Every page is fully standalone — the stylesheet and client controller are
embedded, so a page needs no network access — with a server-rendered
**Document** view that stays readable without JavaScript. The one exception is a
page that actually rendered a diagram: a document with a `mermaid` code block
loads the version-pinned Mermaid runtime from a CDN, the documented deviation
from the offline guarantee (requirement `SW-EXP-004`). A page without a diagram
fetches nothing.

Each document page links back to `index.html` with a **page-relative** href, so
the export keeps working from a nested output directory, over `file://`, or
behind any server path.

- **Document** — requirement cards with status/coverage/verdict chips, a
  collapsible detail block (attributes, rationale, evidence, traces),
  collapsible parent sections, and the document chain. Chain cards show real
  cross-document trace counts, planned explicit `document-id` upstream targets
  (hidden when `--filter` is active), and upstream violations; `type` tokens
  with zero traces are omitted.
- **Table** — a dense sortable grid with a column chooser, type-aware sorting,
  and expandable rows that reuse the server-rendered card content.
- **Trace** — a selected-requirement explorer with upstream and downstream
  neighbourhoods (click any node to recenter) and a size-bounded full matrix.
- **Coverage** — expected versus actual coverage, the verification rollup with
  `no verdict` in the denominator, link health, and exception lists that filter
  the other views.

`index.html` adds a document catalog (imported documents folded into per-origin
groups with a "Hide imported" toggle), project-wide health, and the command
palette for cross-document search. Every page loads the exported `search-index.js` through its own
page-relative prefix, so ⌘K / Ctrl+K finds a requirement in **any** document by
ID, title, document title or attribute tag, offline over
`file://`; every hit carries its document type, status and verdict. The offline
export's chips narrow by document, status and verdict; `reqmd serve`'s
`/api/search` also accepts and facets a document-type filter (`type`). Item-ref attribute
values are searchable too. The index holds metadata and attribute tags only (no prose — body and
rationale matching belongs to `reqmd serve`, whose index keeps stripped
plaintext), is byte-identical for an unchanged tree, and never lists a
requirement imported from source code
(`x-reqmd.imported: true`); there is no size threshold above which search
disappears. A ⌘K command palette, keyboard shortcuts (`/` search, `g d`/`g t`/`g r`/`g c`
views, `t` theme, `?` help), and URL-synced state
(`?q=&f=attr:value&view=`) make a filtered view bookmarked or shared.

The toolbar's attribute menus are built from every attribute present on a
requirement, so attributes declared in no `schema.yaml` are filterable too (and
show up in the cards and table marked as undeclared).

[**See a live HTML export →**](/export-sample/02-system-requirements.html) (from the reqmd project's own spec) · [project home →](/export-sample/index.html)
{{< /details >}}

### `reqmd export json` — export NDJSON tables for reporting platforms

Writes the whole tree as four flat NDJSON (newline-delimited JSON) files, one
JSON object per line, for warehouses and reporting platforms (Databricks,
Snowflake, BigQuery) to ingest directly. No connector, no SDK, no credentials.

The output is a pure function of the tree plus any `--results`, so two exports
of the same tree are byte-identical.

```sh
reqmd export json spec/ -o json-out/
reqmd export json spec/ -o json-out/ --results ci-out/ --results reviews/
reqmd export json spec/ -o json-out/ --filter 'priority == "Critical"'
```

| File | Row grain |
|---|---|
| `requirements.ndjson` | one authored requirement (sections are never rows — `section_path` names their headings; synthetic result/test-case nodes are skipped) |
| `traces.ndjson` | one declared `trace:` reference of the exported requirements |
| `results.ndjson` | one measure verdict (the file is always written; empty without `--results`) |
| `findings.ndjson` | one row per `check` finding (ERROR and WARNING) |

{{< details summary="Example rows" >}}
```json
{"doc_path":"spec/02-system","doc_title":"System Features","type":"system-requirements","id":"SYS-001","title":"Boot Sequence","ordinal":1,"status":"approved","version":null,"trace":["stakeholder/STK-GOAL-001"],"attrs":{"priority":"High"}}
{"from":"SYS-001","to":"STK-GOAL-001","doc_id":"stakeholder","ref":"stakeholder/STK-GOAL-001","file":"spec/02-system/features.md","pin":null,"resolved":true}
{"measure_id":"TEST-002","outcome":"pass","source":"reviews/VR-001.md","verify":"Review"}
{"level":"WARNING","req_id":"SYS-001","code":"missing-verdict","file":"spec/02-system/features.md","message":"missing verdict: ..."}
```
{{< /details >}}

Built-in attributes (`trace`, `requires-trace-from`, `status`, `disposition`,
`disposition-reason` as `disposition_reason`, `version`) plus the ordinary
property `verify` are promoted to top-level keys for direct SQL; each row's
`type` column is the document type token (there is no node-kind column; sections
are never rows), and the remaining declared attributes stay in the `attrs` envelope with their native
JSON types (arrays stay arrays). Every fixed key is present in every row:
plain strings are `""` when unset (never `null`), while `attrs`, `trace`,
`requires_trace_from`, `suppressions`, `pin`, and `version` are `null` —
`attrs` whenever a requirement has no non-promoted attributes.
`version` is a JSON string, and `ordinal` is the requirement's 1-based position
within its document, unaffected by `--filter`. In `traces.ndjson`, `to` is the
bare target ID (a `doc-id/` qualifier lives in `doc_id`) while `ref` keeps the
raw source form. A dangling trace ref is written to
`traces.ndjson` with `"resolved":false` **and** to `findings.ndjson`, so a
warehouse can count or filter it on its own terms.

| Flag | Description |
|------|-------------|
| `-o, --output <dir>` | Output directory (default: the exported tree root) |
| `--results <path>` | Load verification results for `results.ndjson` (repeatable) |
| `--filter <expr>` | Limit every table — `requirements`, `traces`, `results`, `findings` — to matching requirements |

### `reqmd baseline diff` — compare two git tags

Extracts the spec tree at each tag (no checkout), parses both, and produces a semantic diff.

```sh
reqmd baseline diff . v1.0 v2.0
reqmd baseline diff . v1.0 v2.0 --json
reqmd baseline diff . HEAD~10 HEAD
reqmd baseline diff . v1.0 v2.0 --filter '"Base" in variant'   # one configuration across two tags
```

The spec root is the first positional argument; `<refB>` defaults to `HEAD`. With `--filter`, both snapshots are scoped to matching requirements before diffing.

Reports added, removed, and modified requirements (with attribute-level detail),
schema changes, and submodule pin changes. A requirement that moved to a
different section is reported as a `parent:` change, a changed heading title as a
`title:` change on a modified requirement, and an array-element change keyed by
path (`variant[1]: "Sport" (new)`) rather than by a bare index. Schema changes are
the **compiled property projection**: a property added or removed, and per property
a change to `type`, `enum`, the `required` flag or array `items` — not "any schema
edit", so a comment or a reordered `properties` block that leaves the projection
identical reports nothing, while a change confined to a composed base schema is
reported. The filter is compiled once over both snapshots' schemas, so `--filter`
on an attribute that only the newer ref declares still works (`--relaxed-filter`
warns once for an attribute neither declares). Unchanged requirements are not
listed. The diff itself is informational — a big or empty diff never changes the
exit code — but a missing git repo, an unreadable tag, a parse error, or an
invalid filter exits non-zero.

{{< details summary="Example output (illustrative — the shapes are the ones the command prints)" >}}
```text
=== Baseline Diff: v1.0.0 → v1.1.0 ===

--- 02-system/ ---
  + SYS-FMT-004  (added)
  ~ SYS-FMT-001  (modified)
      priority: "High" → "Critical"
      trace: [STK-GOAL-001] → [STK-GOAL-001, SAFE-003]
  ~ SYS-FMT-002  (modified)
      parent: "Traceability" → "Format"

--- 04-tests/ ---
  - TEST-003  (removed)

--- Schema Changes ---
02-system/
  ~ properties.asil.enum: [A, B] → [A, B, C]
  ~ properties.asil.required: <nil> → true
  ~ properties.notes: <nil> → {}
  ~ properties.owner.type: <nil> → [string]
  ~ properties.safety_relevant.type: [boolean, string] → [string]
  ~ properties.variant.items.enum: [Base] → [Base, Premium]

--- Submodule Changes ---
  vendor/spec-a:  a1b2c3d  →  e4f5g6h  (updated)

Summary: 1 added, 1 removed, 2 modified, 1 unchanged
```

One `--- <dir>/ ---` block per document, one line per changed requirement, then
indented attribute deltas (`key: old → new`, or `key: value (new)` /
`key: value (removed)`). A schema delta is `properties.<attribute>.<field>: old →
new`, one line per leaf (`type`, `enum`, `required`, `items.enum`, …); a `type` or
`enum` list prints as a set with comma-space separators, so a reorder prints
nothing and a new member names the whole set, while an unconstrained `{}`
property prints once at its own path. The `--- Schema Changes ---` and
`--- Submodule Changes ---` sections appear only when there is something to say.
{{< /details >}}

| Flag | Description |
|------|-------------|
| `--json` | Output the structured diff as JSON |
| `--filter <expr>` | Scope both snapshots to matching requirements before diffing |
| `--relaxed-filter` | Downgrade an undeclared-attribute filter error to a warning |

### `reqmd repin` — update version pins

Updates `~N` version pins in trace references — and top-level scalar/array `format: item-ref` fields — to match the upstream's current version. Dry-run by default; pass `--yes` to apply.

```sh
reqmd repin spec/                                    # dry-run: list proposed changes
reqmd repin spec/ --yes                              # apply changes
reqmd repin spec/ --yes --promote-unpinned           # also pin refs with no ~N
reqmd repin spec/ --json                             # machine-readable output
```

Rewrites only the `reqmd` blocks; surrounding Markdown is preserved. Inside a block it rewrites **only the trace reference value** — an `~N` written in `disposition-reason`, in a custom attribute, or in body prose stays byte-identical, quoted trace items keep their quotes, and a `reqmd` fence left unclosed at EOF is still rewritten. A requirement whose `reqmd-suppress` names `version-pin` is skipped entirely. Idempotent — a second run after the first reports no changes. Predated pins (pin > upstream version) are surfaced but never auto-fixed: the dry-run summary counts them in their own bucket (`0 outdated, 0 unpinned, 1 predated`), then `repin` lists them as "skipped … fix manually", and the prompt and `applied N changes` count only the pins that will be/were actually written. Item-ref pins are reported at WARNING naming the field; nested-object item-ref repin is deferred (top-level scalar/array keys and literal dotted keys are rewritten).

{{< details summary="Example output" >}}
Dry-run (default):

```text
spec/03-software/dn.md  DN-001  UP-001 → UP-001~3
spec/03-software/dn.md  DN-002  UP-002 → UP-002~7
2 outdated, 0 unpinned, 0 predated across 1 files.
```

Apply:

```text
spec/03-software/dn.md  DN-001  UP-001 → UP-001~3
spec/03-software/dn.md  DN-002  UP-002 → UP-002~7
2 outdated, 0 unpinned, 0 predated across 1 files.
Apply 2 changes across 1 files? [y/N] y
applied 2 changes across 1 files
```

No changes needed:

```text
no version-pin changes needed
```
{{< /details >}}

| Flag | Description |
|------|-------------|
| `--yes`, `-y` | Apply changes without prompting (omit it for the default dry-run) |
| `--json` | Output as JSON |
| `--promote-unpinned` | Also pin trace refs that have no `~N` against a versioned upstream |

### `reqmd skill install` — install the bundled Agent Skills

Writes the three skills embedded in the binary (`reqmd-usage`, `reqmd-authoring`,
`reqmd-importers`) into an agent's skill root — the agent-skills.io layout
`<root>/<skill>/SKILL.md`. The default root is the vendor-neutral `.agents/skills/`,
read by Codex, Cursor and Copilot; `--target` adds the vendor-specific ones.
Re-running after a `reqmd` upgrade is the update path: a file is rewritten only
when its content changed, and a symlink at an install path is refused.

```sh
reqmd skill install                        # .agents/skills/
reqmd skill install --target agents,claude # + .claude/skills/ (Claude Code)
reqmd skill install --target all --global  # every vendor root under ~
reqmd skill install --dir ~/.pi/agent/skills
```

{{< details summary="Example output" >}}

```text
installed  .agents/skills/reqmd-authoring/SKILL.md
installed  .agents/skills/reqmd-importers/SKILL.md
installed  .agents/skills/reqmd-usage/SKILL.md
.agents/skills: 3 installed, 0 updated, 0 unchanged
```

A second run reports `unchanged` for all three and writes nothing.
{{< /details >}}

| Flag | Description |
|------|-------------|
| `--target <list>` | `agents` (default), `claude`, `copilot`, `cursor`, `gemini`, or `all`; comma-separated or repeated |
| `--global` | Install under the home directory (`~/.agents/skills`, …) instead of the working directory |
| `--dir <path>` | Explicit skill root; cannot be combined with an explicit `--target` or `--global` |

| Target | Project root | `--global` root | Who reads it |
|---|---|---|---|
| `agents` | `.agents/skills` | `~/.agents/skills` | Codex, Cursor, Copilot |
| `claude` | `.claude/skills` | `~/.claude/skills` | Claude Code |
| `copilot` | `.github/skills` | `~/.copilot/skills` | GitHub Copilot |
| `cursor` | `.cursor/skills` | `~/.cursor/skills` | Cursor |
| `gemini` | `.gemini/skills` | `~/.gemini/skills` | Gemini CLI |

## `reqmd-code` and `reqmd-import`

Two companion binaries share the [exchange format](/exchange/v1/):
`reqmd-code` extracts source symbols (and test links), `reqmd-import` is the
only writer of `.md` + `schema.yaml`.

Flags for both are in [All commands at a glance](#all-commands-at-a-glance)
below; the operand of `reqmd-import` may be omitted to read stdin. Both share
one exit-code contract: `0` ok, `1` bad data, `2` unreadable/unwritable bytes or
a bad invocation.

Link a test to the code it tests from the test's doc comment:

```go
// reqmd:trace Parse
// reqmd:trace Parser.Parse
// reqmd:trace clang/Parse
// reqmd:trace SW-PAR-001~2
// reqmd:trace none
func TestParseFromDisk(t *testing.T) {}
```

`Parse` is a same-package symbol, `Parser.Parse` (`Parser::Parse` also works) a
receiver method, `clang/Parse` a qualified package, `SW-PAR-001~2` a
requirement ID validated by `reqmd check`, and `none` an opt-out from
`--link-tests` conventions. Do not put an inline `//` comment on a directive
line: it becomes part of the target and is rejected.

- Targets are exact (case-sensitive, no prefix matching). Unknown or ambiguous
  symbols, or prose on the directive, **fail the extraction** before any bundle
  is written.
- `--link-tests` (off by default) links `TestParse`/`test_parse` to the
  production symbol by longest name; methods are `Type_Method` (or their bare
  name when unambiguous, with a function of the same name winning). Explicit
  directives win, ambiguity only warns, and lookup never leaves the package or
  its base package.
- Generated IDs look like `IMP-<package>-<Symbol>-<7charhash>` and may appear in
  `trace:` directly.

## Filter expressions

`--filter "<expr>"` is available on `check`, `watch`, `ls`, `stats`, `export csv`, `export html`, `export json`, and `baseline diff`. The expression is evaluated against each requirement's attributes (plus the built-ins `id`, `title`, `status`, `disposition`, `trace`, `version`), and the command runs only on matching requirements. It's the generic primitive behind variant management — the same flag slices by variant, platform, region, priority, or any other attribute.

| Expression | Matches |
|---|---|
| `"Premium" in variant` | Requirements tagged Premium (array membership) |
| `variant == nil` | Requirements with no `variant` attribute — "common to all" |
| `"Premium" in variant or variant == nil` | The whole Premium configuration (Premium-specific plus common) |
| `status == "approved"` | Approved requirements |
| `status == nil or status == "approved"` | Everything that counts as approved — a missing `status` means `approved` |
| `version > 3` | Requirements with `version` greater than 3 (a requirement with no `version` is skipped, not an error) |
| `id startsWith "SYS-"` | Requirements whose ID starts with `SYS-` |
| `title contains "boot"` | Requirements whose title contains "boot" |
| `"Base" in variant and "Premium" in variant` | Multi-configuration requirements |
| `not ("Sport" in variant)` | Everything except Sport-tagged (parentheses are required: `not "Sport" in variant` does not compile) |

**Rules:**

- The engine is [`expr-lang`](https://github.com/expr-lang/expr); supported operators include `==`, `!=`, `<`, `>`, `<=`, `>=`, `in`, `and`, `or`, `not`, `contains`, `startsWith`, `endsWith`.
- A filter referencing an attribute not declared in any `schema.yaml` is a compile-time ERROR (fails fast on typos, before any requirement is evaluated). Add `--relaxed-filter` to downgrade that to a warning; it also allows any attribute actually present on a requirement.
- A filter with invalid syntax is a compile-time ERROR, reported once.
- A requirement lacking a referenced attribute evaluates that variable to `nil` and is excluded unless the expression handles absence (e.g. `variant == nil`).
- The `--json` summary includes the active expression in a `"filter"` field.

**Filter-aware coverage:** with `--filter`, coverage (`requires-trace-from`) is computed within the filtered subset — a filtered-out requirement can neither require nor provide coverage, so per-configuration checks don't produce false "missing coverage" failures. The same holds in the other direction: a filtered-out requirement's findings never reach `summary.warnings`, `summary.invalid`, or the exit code. Filtering one level of a V-model out of the run therefore leaves its neighbours uncovered — filter on something both sides share (variant, owner, process area), not on the level itself. `export json --filter` scopes `requirements.ndjson`, `traces.ndjson`, `results.ndjson` and `findings.ndjson` alike to the same subset.

**Disjoint-attribute check:** `--disjoint-check <attr>` verifies that every trace link has at least one overlapping value for the named array attribute. Zero intersection → ERROR; empty/absent value = "applies to all" (exempt). Enable via CLI flag (repeatable) or `x-reqmd.disjoint-check` in `schema.yaml`.

## All commands at a glance

| Command | What it does | Key flags |
|---------|-------------|-----------|
| `check <dir>` | Validate + trace checks | `--json`, `--strict`, `--results`, `--filter`, `--relaxed-filter`, `--disjoint-check`, `--ignore` |
| `watch <root>` | Resident re-check on every save | `--debounce`, `--json`, plus every `check` policy flag |
| `ls <dir>` | List all requirements | `--json`, `--filter`, `--relaxed-filter` |
| `stats <dir>` | Stats per document | `--json`, `--filter`, `--relaxed-filter` |
| `init <dir>` | Scaffold a new project | `--preset`, `--id-prefix`, `--force` |
| `skill install` | Install the bundled Agent Skills into an agent skill root | `--target`, `--global`, `--dir` |
| `serve <dir>` | Live HTML preview | `--addr`, `--open`, `--debounce`, `--results`, `--semantic`, `--semantic-model`, `--semantic-max-reqs` |
| `export csv <dir>` | CSV export | `-o`, `--results`, `--filter`, `--relaxed-filter` |
| `export html <dir>` | HTML export | `-o`, `--results`, `--filter`, `--relaxed-filter` |
| `export json <dir>` | NDJSON tables for reporting platforms | `-o`, `--results`, `--filter`, `--relaxed-filter` |
| `baseline diff <root> <refA> [<refB>]` | Compare two git refs | `--json`, `--filter`, `--relaxed-filter` |
| `repin <root>` | Update version pins to upstream's current version | `--yes`, `--json`, `--promote-unpinned` |
| `reqmd-code <src>` | Extract source symbols into an exchange bundle | `-o`, `--lang`, `--id-prefix`, `--heuristic-traces`, `--link-tests` |
| `reqmd-import [<bundle>]` | Render an exchange bundle into reqmd documents | `-o`, `--validate-only`, `--status-map` |

`--schema-dir <dir>` is a persistent flag every command that compiles a schema
inherits (`check`, `ls`, `stats`, `export`, `baseline`, `repin`, `watch`,
`serve`): repeatable, merged with `REQMD_SCHEMA_DIR` (an OS path list), and it
indexes a vendored schema directory by `$id` without ever treating it as a
document directory — however the root is spelled (relative, `.` or absolute).
`watch` and `serve` also watch those directories and every file a compiled schema
loaded, so a vendored base edit re-checks live, again whatever spelling of the
root the session was started with. A listed directory that does not exist is an
error (exit 1) on a working-tree command, and a listed directory that exists but
lies **outside** the compared repository stays indexed as configured for both
snapshots of `baseline diff`, because a snapshot can only read what its own tree
contains. `baseline diff` is the exception that
proves the rule: a directory missing from the working tree *and* from both
compared snapshots is that same error, while a directory that exists in the
working tree but not at an older tag is skipped for that snapshot, because the
tag predates it rather than misconfiguring the run. A directory that is in
neither compared snapshot — never committed, or committed only after the ref —
is skipped for **both** snapshots, because each snapshot reads its own tree and
never the working tree.

## The `schema.yaml` file

Every document directory has a `schema.yaml` that defines what attributes a requirement must have. It's a standard JSON Schema 2020-12 file in YAML, plus a `x-reqmd` extension block for reqmd-specific options.

### Full example

```yaml
$schema: "https://json-schema.org/draft/2020-12/schema"
$id: "my-system-requirements"
title: "System Requirements"
type: object
required:
  - priority
  - verify
properties:
  priority:
    type: string
    enum: [Critical, High, Medium, Low]
  verify:
    type: string
    enum: [Test, Review, Inspection, Analysis, Demonstration]
additionalProperties: false

x-reqmd:
  type: system-requirements
  document-id: system
  id-prefix: SYS-
  upstream: [stakeholder-needs]        # flat document-id or type tokens (no paths)
  requires-trace-from: [software-requirements]
  mandatory-disposition: true
  external: false
```

### `x-reqmd` options

| Option | Type | Description |
|--------|------|-------------|
| `type` | string | Document type token (`^[a-z0-9_-]+$`). Used as a selector in `upstream` and `requires-trace-from`: matches every document declaring that type. Must be globally disjoint from every declared `document-id`; a collision is ERROR `doc-token-collision`. See [Give each document a unique ID and a shared role](/structure/#give-each-document-a-unique-id-and-a-shared-role). |
| `document-id` | string | Exact document identifier (`^[a-z0-9_-]+$`) for this document (e.g. `system`, `stakeholder`, `tests`). Used in qualified references (`document-id/ID`) and as an exact upstream/coverage selector. Only explicitly declared values participate (never folder-name derived) and must not collide with any declared `type`. |
| `id-prefix` | string | The ID prefix for requirements in this directory (e.g. `SYS-`, `STK-GOAL-`, `TST-`). Requirements get IDs like `SYS-001`, `SYS-002`. |
| `upstream` | array | Flat list of `document-id` or `type` tokens naming the documents this document's cross-document traces may target. Omitted or `[]` is a strict top boundary (`undeclared-upstream` on cross-document traces; same-document traces always allowed). An unresolved token warns `unknown-upstream` with a fuzzy did-you-mean hint and never suppresses `undeclared-upstream`; path-like/duplicate tokens and a map/object shape are schema compile errors. Drives boundary inference and the hybrid HTML chain cards. |
| `mandatory-disposition` | boolean | If `true`, every requirement in this directory must carry a `disposition` attribute (`implemented`, `deferred`, or `rejected`). Used for test specs and verification measures. |
| `external` | boolean | If `true`, requirements in this directory are external reference requirements (imported, not authored). They can be traced *to* but don't need upstream traces. |
| `imported-from` | string | Import origin for the document. Imported documents group by this value in the HTML catalog (one folded group per origin, with a "Hide imported" toggle). `reqmd-import` defaults it from the output directory's base name. |
| `additional-status-values` | array | Extend the built-in `status` enum (`[draft, approved]`) with custom values (e.g. `[review, withdrawn]`). Lowercase only, no built-in collision, no duplicates. |
| `ignore-status` | boolean | If `true`, all requirements in this directory are treated as coverage providers regardless of status. The status filter is hidden in HTML export. |
| `requires-trace-from` | array | Document-wide default coverage expectation (same `document-id`/`type` tokens as the built-in attribute; multiple tokens ANDed, documents sharing a type ORed). Requirements that don't declare their own `requires-trace-from` inherit it; an explicit `requires-trace-from: []` on a requirement overrides it; an empty default opts every requirement in the document out. Unknown tokens warn `unknown-coverage-source` with a fuzzy hint. |
| `disjoint-check` | string \| array | Enables the disjoint-attribute check for the named array-typed attribute(s) (e.g. `variant`) on every `reqmd check`. Same effect as the `--disjoint-check <attr>` CLI flag. |

{{< callout type="warning" >}}
**Unknown `x-reqmd` keys are a hard error.** A misspelled key is a parse error for that document and exit 2, e.g. `compiling schema: doc/schema.yaml: x-reqmd: unknown key "bogus-key"`; the removed `level` key gets the explicit rename message `unknown x-reqmd key "level" (renamed to "type")` — the rest of the tree is still reported, the document's requirements show as unvalidated, and the block is never silently ignored, because dropping it would also lose its `document-id`, `type`, `id-prefix`, and `ignore-status` settings. Wrong-typed fields, path-like tokens (`../system`, `a/b`), duplicate tokens, and a map/object `upstream` (the removed path-based upstream map) are rejected the same way.
{{< /callout >}}

### Horizontal links (`format: item-ref`)

Declare a JSON Schema property with `format: item-ref` for horizontal links such as `depends-on` or `superseded-by` (scalar or array; nested object properties and literal dotted keys resolve to the same field segments). Values use the same grammar as `trace`: `ID`, `document-id/ID`, `ID~N`, `document-id/ID~N`.

```yaml
properties:
  depends-on:
    type: array
    items: { type: string, format: item-ref }
  superseded-by:
    type: string
    format: item-ref
```

```yaml
depends-on: [system/REQ-004~2]
superseded-by: legacy/OLD-007
```

Item-refs are **not** trace edges: excluded from outbound upstream enforcement, `requires-trace-from` coverage, cycle/`circular`, `--disjoint-check`, vertical HTML document chains and verdict rollup. An unresolved value is ERROR `broken-ref` naming the field; an outdated or predated pin is WARNING `version-pin` naming the field. `reqmd repin` rewrites top-level scalar/array item-ref pins (nested-object repin is deferred). HTML renders each value as a clickable forward link with pin/stale/broken state, and the target card shows reverse backlinks grouped by field (`Referenced by (depends-on): ...`). Values remain searchable attribute values.

### Composing a shared base schema

A `schema.yaml` may compose a shared base with `allOf` + `$ref` instead of
repeating the same attributes in every document:

```yaml
$schema: "https://json-schema.org/draft/2020-12/schema"
allOf:
  - $ref: ../.reqmd/schemas/org/base.yaml   # or a canonical $id the vendored dir carries
properties:
  owner:
    type: string
unevaluatedProperties: false                # the leaf closes the object
```

A relative `$ref` resolves against the file that declares it; a canonical
`https://` `$id` resolves offline through `.reqmd/schemas/` (found walking up to
the VCS root) or `--schema-dir`. The base may not carry `x-reqmd`, must not set
`additionalProperties: false` (it would reject the leaf's own attributes), must
be Draft 2020-12, and must not be named `schema.yaml` outside a schema
directory: there the name marks a *document* directory, so a base called
`schema.yaml` would turn its own directory into a document with no requirements,
and any `.md` beside it would be parsed against the base. Inside `.reqmd/schemas/`
or a `--schema-dir` the name means nothing — discovery skips the directory
entirely, and the file is reachable only by the `$id` it declares or by a
relative `$ref` — so `schema.yaml` is a fine name there. A
reference to a
missing file, an absolute path, a `file:` URL or an unvendored remote `$id` is a
parse error (exit 2), never a silently unvalidated document. Composed
properties are first-class in `ls`, `stats`, CSV/HTML export and a strict
`--filter`.

### Standard JSON Schema fields

These are the JSON Schema 2020-12 fields you'll use most:

| Field | Description |
|-------|-------------|
| `$schema` | Always `"https://json-schema.org/draft/2020-12/schema"`. |
| `$id` | Identifies this schema. A relative URI resolves against the file's base URI and leaves a relative `$ref` a path; a canonical `https://` URL is what another schema can `$ref` by and what a vendored schema directory indexes, resolved offline. |
| `title` | Human-readable title. Shown in HTML export and `stats` output. |
| `type` | Always `object` (each requirement is an object of attributes). |
| `required` | Array of attribute names that must be present on every requirement. |
| `properties` | Defines each attribute: its `type`, `enum`, `description`, etc. |
| `additionalProperties` | Set to `false` to reject attributes not listed in `properties`. Recommended — but only on a leaf, never in a schema another one composes (it would reject the composing document's own attributes; the leaf closes with `unevaluatedProperties: false`). |

A custom classification attribute (the basis for variant management) is a plain JSON Schema property — an array with an `enum`:

```yaml
properties:
  variant:
    type: array
    items:
      type: string
      enum: [Base, Premium, Sport]
additionalProperties: false
```

The `enum` gives free validation (a typo like `variant: [Premuim]` fails `reqmd check`), and `"Premium" in variant` works as a `--filter` expression without any reqmd-specific declaration. To also reject trace links between incompatible variants, add `x-reqmd.disjoint-check: variant`. See [Step 14 — Variant management](/quickstart/14-variant-management/).

### Built-in attributes

reqmd injects exactly these six attribute names into every schema, so they are
valid on any requirement and must **not** be declared in a `schema.yaml`
`properties` block (doing so is a schema compile error):

| Attribute | Description |
|-----------|-------------|
| `trace` | Array of upstream IDs this requirement traces to. Supports `~N` version pins (e.g. `SYS-001~3`). |
| `disposition` | `implemented`, `deferred`, or `rejected`. Required when `mandatory-disposition: true`. |
| `disposition-reason` | Free text required when `disposition` is `deferred` or `rejected`. |
| `requires-trace-from` | Declares that this requirement expects downstream coverage. Tokens are document-ids or document types (multiple tokens ANDed; documents sharing a type ORed). Omitted on a requirement → inherits the document's `x-reqmd.requires-trace-from` default when one is set; `[]` opts out. Unknown tokens warn `unknown-coverage-source` with a fuzzy hint. |
| `version` | Integer version of the requirement. Used by version-pin staleness checks. |
| `status` | `draft` or `approved`. Only `approved` counts as coverage. |

Everything else is an ordinary property you declare yourself — including
`verify` (verification method: `Test`, `Review`, `Inspection`, `Analysis`, or
`Demonstration`). `external` is not an attribute at all: it is the document-level
`x-reqmd.external` setting.

### Check codes

| Check | Code | Level | Meaning |
|-------|------|-------|---------|
| Broken reference (trace) | `broken-ref` | WARNING | `trace` target does not resolve |
| Broken reference (item-ref) | `broken-ref` | ERROR | `format: item-ref` value does not resolve; message names the field |
| Duplicate ID | `duplicate-id` | ERROR | Two requirements declare the same ID |
| Duplicate document-id | `duplicate-document-id` | ERROR | Two documents declare the same `document-id` |
| Document-id/type collision | `doc-token-collision` | ERROR | A declared `document-id` equals a declared document `type` (namespaces must be disjoint) |
| Circular dependency | `circular` | ERROR | Cycle along trace edges |
| Unknown upstream token | `unknown-upstream` | WARNING | `x-reqmd.upstream` token resolves to no document-id/type; fuzzy did-you-mean hint, per document |
| Undeclared upstream | `undeclared-upstream` | ERROR | Cross-document trace targets a document not matched by source `upstream`; suppressible |
| Missing coverage | `missing-coverage` | WARNING | Declared/inherited `requires-trace-from` expectation unmet |
| Unknown coverage source | `unknown-coverage-source` | WARNING | `requires-trace-from` token resolves to no document-id/type; fuzzy hint |
| Untraced (generic) | `untraced` | WARNING | No inbound trace, outside boundary/sub-req and no expectation |
| No upstream reference (generic) | `no-downstream` | WARNING | No outbound trace on a non-root document with no expectation |
| Disposition without reason | `disposition-reason` | WARNING | `deferred`/`rejected` without a reason |
| Mandatory disposition | `mandatory-disposition` | ERROR | `mandatory-disposition: true` and no `disposition` |
| ID prefix | `id-prefix` | ERROR | ID does not start with prefix, or two documents share a prefix |
| Version pin (trace) | `version-pin` | ERROR | Trace `~N` pin differs from upstream `version` |
| Version pin (item-ref) | `version-pin` | WARNING | Item-ref `~N` pin differs from upstream `version`; message names the field |
| Disjoint attribute | `disjoint-attribute` | ERROR | Trace link has no overlapping value for a disjoint-checked attribute |
| Missing verdict | `missing-verdict` | WARNING | Approved measure has no verification result (`--results` only) |
| Failing verdict | `failing-verdict` | ERROR | Measure's rolled-up verdict is `fail` (`--results` only) |
| Verdict | `verdict` | INFO | Rolled-up outcome (`--results` only) |
| Unbound result | `unbound-result` | WARNING | Verification entry declares `x-reqmd` but binds nothing |
| Attribute validation | `schema` | ERROR | `reqmd` block fails JSON Schema validation |

### Suppressing checks

An `reqmd` block may carry `reqmd-suppress: [code, ...]`. The parser strips it
before schema validation (it is not a schema property) and the named checks
report nothing for that requirement. The complete list of codes:

`broken-ref`, `circular`, `untraced`, `no-downstream`, `undeclared-upstream`,
`disposition-reason`, `mandatory-disposition`, `id-prefix`, `version-pin`,
`requires-trace-from-coverage`, `missing-verdict`, `failing-verdict`,
`disjoint-attribute`.

Document-level findings (`duplicate-document-id`, `doc-token-collision`,
`unknown-upstream`) are not per-requirement suppressible: silence them with
`reqmd check --ignore <code>`.

`unbound-result` is not in that list — it is a result-loading warning, not a
graph check, so silence it with `reqmd check --ignore unbound-result`.

### Content model — nothing is dropped

Every heading in a document is a node in a content tree, and there are exactly
two kinds:

| Kind | Definition | Shown in |
|------|-----------|----------|
| `req` | heading followed by a `reqmd` block | cards, `ls`/CSV rows, all checks |
| `section` | every other node: a heading without a `reqmd` block, or the headingless prose before the first heading | plain blocks in HTML, `section` rows in `ls`/CSV, TOC folders |

The `section` kind covers both a folder (it has children) and a leaf prose
block; which one it renders as is derived from its children and never stored,
so adding a subsection cannot change a node's kind.

Sections carry no attributes and skip validation, trace checks, and coverage —
they exist so exported documents stay faithful to the source. `--filter` keeps a
section only while at least one matching requirement is beneath it (a
prose-only leaf section survives on its own); a folder whose content was all
filtered out is dropped. `check` is requirement-scoped.

## The requirement format

Each requirement is a heading, a fenced `reqmd` block of YAML, and free-form prose. Any heading level works — the first requirement heading anchors the hierarchy, and deeper requirement headings nest under the nearest shallower requirement as sub-requirements:

````text
## SYS-001  Temperature warning

```reqmd
priority: High
status: approved
trace:
  - STK-003~2
verify: Test
version: 1
```

The system shall display a warning when cabin temperature
exceeds 80°C for more than 5 seconds of continuous operation.

*Rationale:* Driver distraction from sudden thermal events
is a safety concern.
````

The heading text is the requirement ID plus a title. The `reqmd` block holds the structured attributes. The prose is the requirement body. The `Rationale:` paragraph is optional but shown in the HTML export.

## See also

- [Quickstart](/quickstart/) — a hands-on tour of every command.
- [Step 14 — Variant management](/quickstart/14-variant-management/) — the `--filter` workflow end to end.
- [FAQ](/faq/) — answers to common questions.
- [Use cases](/use-cases/) — what reqmd is for, and what it's not.