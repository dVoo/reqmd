# ReqMD — AGENTS.md

## What this repo is

Spec + Go CLI for **reqmd**, a tool that validates and exports requirement specs stored in
Markdown files with embedded `reqmd` blocks (YAML) validated against JSON Schema 2020-12 (YAML).

## Layout

- `SPEC.md` — authoritative design spec (if absent, the spec tree under `spec/` is the source of truth)
- `spec/workspace.dsl` — C4 model (Structurizr DSL) for architecture visualization
- `spec/00-aspice/`, `spec/01-stakeholder/`, `spec/01a-aspice-stakeholder/`, `spec/02-system/`, `spec/03-software/`, `spec/04-tests/` — 6 hand-authored doc dirs (302 reqs; 1883 including the 1581 generated `03-software/imported/` proxies), V-model dogfood fixture
- `QUICKSTART.md` — top-level 5-minute quick start (points into `quickstart/`)
- `quickstart/` — step-by-step tutorial (01-get-started, 02-trace-your-spec, 03-export, 04-live-preview, 05-status-disposition, 06-ci-integration, 07-version-pins, 08-repin, 09-baseline-diff, 10-submodule-configuration, 11-verification-results-ctrf, 12-review-documentation, 13-custom-templates, 14-variant-management, 15-custom-importers)
- `site/` — Hugo source for <https://reqmd.dev> (site mirror of the quickstart lives in `site/content/quickstart/`)
- `bench.sh` — benchmark harness (builds `reqmd-bench-gen`/`reqmd-bench-run`, measures the real `spec/` baseline plus synthetic 71k–720k corpora)
- `discussions/` — design RFCs and review notes (not rendered documentation)
- `internal/` — Go packages (model, parser, schema, exporter, reporter, graph, diff, cli, filter, workspace)
- `cmd/reqmd/main.go` — entry point for the `reqmd` binary (cobra subcommands live in `internal/cli/`)
- `go.mod` / `go.sum` — Go module `github.com/dVoo/reqmd` (1.27)
- `go.work` / `go.work.sum` — Go workspace linking `reqmd` (root), `reqmd-code`, and `reqmd-import`, so all three modules resolve each other from the repo root (`go build ./... ./reqmd-code/... ./reqmd-import/...`, `go test ./... ./reqmd-code/... ./reqmd-import/...`). Each keeps an independent `go.mod` and dependency set. Note: `./...` alone stops at the module boundary and does not descend into the nested modules.
- `reqmd-code/` — Go module for the source-code extraction tool: it parses C, C++, Go, Python, and Rust with tree-sitter and emits an **exchange-format v1 bundle** (JSON) on stdout. Invoked as `reqmd-code <source-dir>` (extraction is the tool's only job, so there is no subcommand). It writes no Markdown — `reqmd-import` renders the bundle. Language plugins live in `reqmd-code/internal/lang/` (currently C, C++, Go, Python, Rust), each self-registering via `lang.Register` in `init()` and blank-imported from `cmd/reqmd-code/main.go`. The canonical attr property set lives in `reqmd-code/internal/schema/standard_schema.yaml` and is projected into the bundle by `internal/schema`. It also links unit tests to the symbols they test: an explicit `reqmd:trace <symbol>` in a doc comment resolves exactly (`Name`, `Type.Name`, `pkg/Name`, `pkg/Type.Name`, `::` accepted) and fails the run before writing anything when a target is unresolved, ambiguous, or malformed; `--link-tests` adds opt-in convention links (`TestParse`/`test_parse` → the longest matching production symbol, methods spelled `Type_Method` or their bare name when unambiguous) with non-fatal ambiguity warnings.
- `reqmd-import/` — Go module for the exchange-format renderer. It owns the **only** Markdown/YAML writer (`internal/writer`): schema.yaml generation, reqmd-block quoting, heading depth, the `<!-- reqmd: generated -->` marker, and idempotent write-if-changed. `reqmd-import <bundle.json|-> -o <dir> [--check]`. Its public `exchange` package defines the exchange format v1 (`Bundle`/`Document`/`Item`, nested items, batched validation, `--validate-only`, `--status-map`) and is imported by `reqmd-code` (producer) — this is the shared contract, so the format cannot drift between producer and renderer.
- `python/` — `reqmd-io` (PyPI package `reqmd-io`, import name `reqmd_io`): typed dataclasses that emit exchange-format v1 JSON. Deliberately contains **no** Markdown/YAML logic. `python/examples/csv_import.py` is a generic DOORS/codeBeamer CSV reader; `python/tests/` runs with `python -m unittest discover -s tests`. It versions **independently of the reqmd binaries** (bump only for a new feature or an exchange-format change) and is released by pushing a `py-v<version>` tag — never the bare `v*` prefix, which releases the binaries. `.github/workflows/publish-python.yml` builds, checks, and publishes it via PyPI Trusted Publishing; `python/pyproject.toml` holds the version.
- `.opencode/` — OpenCode tooling install (not part of the project)

## Key facts

- **Binary name is `reqmd`**, not `mdreq` (the repo name).
- **No `opencode.json`, no Makefile** yet. CI lives in `.github/workflows/`:
  `hugo.yml` (site deploy) and `release.yml` (tag-triggered cross-platform
  binary build + GitHub Release). Adding a Makefile is greenfield.
- The Python `validate.py` in `spec/example/` is a **legacy prototype** — the Go CLI replaces it. Now removed.

## Build and run

```sh
go build -o reqmd ./cmd/reqmd          # build reqmd CLI
go build -o reqmd-code ./reqmd-code/cmd/reqmd-code  # build extraction CLI (emits exchange JSON)
go build -o reqmd-import ./reqmd-import/cmd/reqmd-import  # build the exchange-format renderer
go run ./reqmd-code/cmd/reqmd-code <src> | go run ./reqmd-import/cmd/reqmd-import - -o <target>  # extract code proxies
python python/examples/csv_import.py <rows.csv> -o bundle.json --id-prefix DOORS-  # ALM/CSV importer example
go run ./reqmd-import/cmd/reqmd-import <bundle.json> -o <dir> --check  # render a bundle and validate it
go run ./cmd/reqmd check <root>       # check all docs under root
go run ./cmd/reqmd ls <root>          # list all requirements
go run ./cmd/reqmd stats <root>       # stats breakdown per doc
go run ./cmd/reqmd export csv <root>  # CSV export
go run ./cmd/reqmd export html <root> # HTML export
go run ./cmd/reqmd export json <root> -o json-out/  # NDJSON tables for warehouses
go run ./cmd/reqmd check --results <path> <root> # check with ephemeral V&V results
go run ./cmd/reqmd export html <root> --results <path> -o docs/ # HTML with verdict badges
go run ./cmd/reqmd init <dir> --preset results    # scaffold manual results dir
go run ./cmd/reqmd init <dir> --preset ./my-preset/ # scaffold with custom preset
go run ./cmd/reqmd check --json <root>   # JSON output
go run ./cmd/reqmd check <file> -s <schema>  # single-file mode
go run ./cmd/reqmd repin <root>           # dry-run: list version-pin changes
go run ./cmd/reqmd repin <root> --yes     # apply version-pin changes in place
go run ./cmd/reqmd repin <root> --json    # machine-readable change list
```

## Content model

reqmd parses the full document content into a **content tree** — nothing is
dropped. Every heading is a `model.Node` except the level-1 document title:
`#` (h1) is captured as `model.Document.Title` (first h1 of the first file),
is never a node, and can never be a requirement — requirement headings must
be level 2 or higher (a level-1 heading with a `reqmd` block is a parse
error):

- `KindRequirement` — heading (h2+) followed by a `reqmd` block (the zero
  value). The fence info string is `yaml reqmd`, which adds YAML highlighting;
  the bare `reqmd` is accepted too and everything else is body content. Only
  these participate in validation, trace checks, coverage, filtering.
- `KindSection` — every other node: a heading without a `reqmd` block, or
  the headingless prose that precedes the first heading (Level 0). Whether
  it behaves like a folder (children) or a leaf prose block is derived from
  `children`, never stored, so adding a subsection cannot change the kind.

`model.Document.Nodes` holds the ordered tree roots; `doc.Requirements()`
walks it depth-first to return requirement nodes (pointers into the tree,
so in-place mutation updates the document). Prose attaches to the nearest
open heading's body; `*Rationale:` extracts into the node. Thematic breaks
are kept in the body. `ParentID` is the nearest ancestor *requirement* —
sections are never requirement parents.

Requirements and sections appear in `ls`/`stats` (Type column `req`/`section`,
counts + type breakdown), CSV (Type column, document order), HTML (collapsible
sections / plain blocks, sidebar TOC folders). `--filter` prunes requirements
and drops sections left empty: a folder section keeps its place while at least
one matching requirement is beneath it, and a prose-only leaf section survives.
Filtered views shallow-copy nodes so multiple views of the same docs stay
independent. `check` remains requirement-scoped.

## Commands (implemented)

| Command | Description |
|---------|-------------|
| `reqmd check <root>` | Recursive walk for `schema.yaml`, check all `.md` |
| `reqmd check --strict <root>` | CI gate: any WARNING-level finding (`broken-ref`, `missing-coverage`, `untraced`, `no-downstream`, `dangling-upstream`, ...) exits 1. JSON summary carries `"strict": true`. |
| `reqmd check --watch <root>` (`-w`, `--debounce` 200ms) | Resident in-memory session: re-parses only the changed file, rebuilds the graph linearly from the resident per-file facts, re-runs the *complete* check pass every cycle. `--json` emits one NDJSON event per cycle. |
| `reqmd ls <root>` | Table of all content in document order: leading `Type` column (`req`/`section`), requirements with all schema attributes, sections with heading text. `--filter "<expr>"` scopes to matching requirements and drops sections left empty. |
| `reqmd stats <root>` | Attribute-value breakdown per document directory plus requirement/item counts and a type breakdown. `--filter "<expr>"` scopes to matching requirements. |
| `reqmd export csv <root> [-o <dir>] [--results <path>...] [--filter "<expr>"]` | CSV export (`<dirname>-requirements.csv`) with a `Type` column; rows emitted in document order for requirements and sections. `--results` adds `Verdict`, `Verdict Source`, and `Verdict Cases` columns from ephemeral verification results. `--filter` exports only matching requirements. |
| `reqmd export html <root> [-o <dir>] [--results <path>...] [--filter "<expr>"] [--relaxed-filter] [--single-file]` | HTML export: a project home (`index.html`: document catalog, project-wide health, actionable queues, cross-document search) plus one page per document. A document above 2,000 requirements paginates at 1,000 requirements a page (`<slug>-requirements-p2.html`, whole top-level subtrees so a section is never split; `--single-file` keeps one page per document for archival output). Document view is server-rendered and readable without JS (compact app bar, resizable outline with scroll-spy, sticky search/filter toolbar, neutral cards with status/coverage/verdict chips, collapsible attribute/rationale/evidence/trace details). Table, Trace, and Coverage views render on demand client-side from one embedded `pageModel` (no hidden analytical DOM). Coverage/verdict/link health come from graph analysis (`CoverageStates`, `VerificationStates`, `TraceRefs`), including `no verdict` in the verification denominator. CSS and client JS are embedded and exports work offline, except a page containing a ` ```mermaid ` diagram, which loads the version-pinned Mermaid runtime from a CDN (`SW-EXP-004`). URL state uses repeated `f=attr:value` params and preserves explicitly empty filter sets; `#REQ-ID` deep links open Document mode. the project home embeds its cross-document search payload up to 25,000 requirements (a live preview above that searches `/api/search`); ⌘K palette with focus trap, `g d`/`g t`/`g r`/`g c`. `--results` renders verdict chips + evidence. `--filter` exports only matching requirements; `--relaxed-filter` allows undeclared attributes. |
| `reqmd export json <root> [-o <dir>] [--results <path>...] [--filter "<expr>"] [--disjoint-check <attr>...]` | NDJSON export for reporting platforms (Databricks, Snowflake, BigQuery). Writes `requirements.ndjson` (one row per authored requirement, sections and synthetic result nodes excluded; built-ins promoted, remaining attributes in `attrs`), `traces.ndjson` (one row per declared trace ref of an exported requirement, with `pin`/`resolved`; `to` carries no `doc-id/` qualifier), `results.ndjson` (one row per verdict; always written, empty without `--results`), `findings.ndjson` (one row per check finding). Pure function of tree + results; repeated exports are byte-identical. `ordinal` is stable under `--filter`, which narrows requirements and traces together. Default output dir is the exported tree root. |
| `reqmd export graph <root> [-o <dir>] [--results <path>...]` | LadybugDB graph export (requires `-tags ladybug`). `--results` includes `RESULT:` nodes with `outcome`/`source` properties for graph traversal from requirements to verification results. |
| `reqmd check --json <root>` | JSON validation report with requirements, pass/fail, trace checks |
| `reqmd check --results <path> <root>` | Load ephemeral verification results (CTRF `.ctrf.json` or manual-results dirs with `schema.yaml`) and run outcome-gated checks (`missing-verdict`, `failing-verdict`). `--results` is repeatable; auto-detects CTRF vs manual by extension + shape. |
| `reqmd check --filter "<expr>" <root>` | Scope validation to requirements matching an expr-lang expression (e.g. `"Premium" in variant`). Coverage checking is filter-aware (RFC §3.2): filtered-out requirements don't cause false coverage failures. `--json` adds `"filter"` to the summary. |
| `reqmd check --disjoint-check <attr> <root>` | Check that trace-linked requirements have overlapping values for the named array attribute. Zero intersection → ERROR; empty/absent = exempt. Repeatable; also via `x-reqmd.disjoint-check` in `schema.yaml`. |
| `reqmd ls --json <root>` | JSON list of requirement IDs with all attributes |
| `reqmd repin <root> [-y/--yes] [--json] [--promote-unpinned]` | Update version-pin (~N) trace refs to the upstream's current version. Dry-run by default; `--yes` applies. `--promote-unpinned` also pins refs that have no ~N suffix against a versioned upstream. Predated findings (pin > upstream) are surfaced but never auto-fixed. |
| `reqmd stats --json <root>` | JSON attribute-value breakdown per document |
| `reqmd baseline diff <tag1> <tag2>` | Compare requirements between two git tags; also reports added/removed/updated submodules (flags: `--json`, `--filter "<expr>"` to scope both snapshots) |
| `reqmd baseline diff --filter-a "<expr>" --filter-b "<expr>" [<ref>]` | Compare two filtered views of the same commit (default `HEAD`). "What does Premium add over Base" from a single commit. |
| `reqmd serve <root>` | Watch for changes and serve live-reloading HTML through the shared exporter renderer. Flags: `--addr`, `--headless`, `--no-open`, `--debounce`, `--results`. Always serves the whole tree; the viewer filters. A snapshot holds the graph, document stubs, boundaries, output paths and per-file hashes (`KeepBodies:false`), and pages are rendered on request from it; a document above 2,000 requirements paginates by requirement rank (`?page=N`) and the project home searches through `/api/search` instead of an embedded index. Prose is read and hash-checked per document on demand; a mismatch waits up to 2 s for the next snapshot, retries once, then answers 503 with `Retry-After: 1`. Rendered pages live in a 256 MB byte-bounded LRU with per-key single-flight. |
| `reqmd init <dir>` | Scaffold a new requirements directory. Presets: `generic` (default), `aspice`, `results` (manual verification results), or a custom preset directory path. Flags: `--preset`, `--id-prefix`, `--id`, `--title`, `--level`, `--force` |

Exit codes: 0 (all valid), 1 (validation errors), 2 (parse error).


## Architecture

```
cmd/reqmd/main.go → internal/cli (cobra commands)
  → parser.StreamFacts(root) → []model.DocFacts        (check: no content tree)
    or parser.Discover(root) → []model.Document        (export, serve, repin)
    → fast byte scanner, else goldmark AST, parses each .md file
  → schema.Compile(schema, path) → validation against JSON Schema 2020-12
  → graph.NewFromFacts / graph.New → compact graph → check pass
  → reporter.Report → stdout output + exit code
  → exporter.{CSV,HTML} → file output
```

- **Parser**: Recursive tree walk. Every dir with `schema.yaml` is a document dir.
  Files parsed in parallel via worker pool (`runtime.NumCPU()` goroutines).
  Each file yields a flat node stream (every heading = a node, except the
  level-1 document title, which becomes `Document.Title`); `assembleTree`
  builds the content tree and derives `ParentID` (nearest ancestor requirement).
  Results are merged in file order (deterministic).
  Two goldmark parsers exist: the full one (`mdParser`, tables/task lists/
  frontmatter plus CommonMark inline parsers) and a block-only one used exactly
  when `ParseOptions.DropBodies` is set (`check --watch`, `repin`,
  `export json`/`export graph`). The block-only parser keeps CommonMark's block
  parsers verbatim (goldmark v2 exports no default list, so the priorities are
  copied from `parser.NewCommonMark`) and drops inline parsers and the
  link-reference paragraph transformer; heading text then comes from the raw
  source segments (`blockHeadingText`) and is inline-parsed per heading only
  when it contains `\ * _ ` [ < &`, so titles stay byte-identical to a full
  parse. That body-less mode tries `fastscan.Scan` first (one byte pass, no AST)
  and falls back to the block-only parser for the constructs it declines.
  `ls`/`stats` call `Discover(root, ParseOptions{DropBodies: true,
  EmitHeadinglessRoot: true})`, which keeps the level-0 headingless prose
  section they list while still releasing every body; a `--filter` run keeps the
  bodies, because filter pruning reads node prose to decide whether a leaf
  section survives.
  `check` does not use either: `parser.StreamFacts` (`parser/facts.go`) reads,
  parses, validates, filter-matches and projects each file into
  `model.FileFacts` while that file's attribute maps are still alive, then drops
  the tree, so validation never holds a document tree. `graph.NewFromFacts`
  builds the compact graph from those facts.
- **Schema**: YAML → map → JSON marshal → `jsonschema.Schema.UnmarshalJSON` → `Resolve()`.
  Base URI set to `file://<absolute-path>/schema.yaml`.
  `Compile` injects built-ins into a *copy* of the caller's map and clones the
  shared `builtinDefs` entries before appending `additional-status-values`, so
  one compile can never change the next. Schemas without `$ref` are deduped by
  SHA-256 of the normalized bytes (bounded cache), because hundreds of document
  directories often share one schema. Pass 1 validation short-circuits through
  `fast.go`, an *accept-only* projection of a whitelisted keyword subset: a
  positive result is a proof the library accepts the same map (zero allocs), and
  anything unproven falls back to `Resolved.Validate`, so every rejection and
  its message text still comes from the library. The whitelist is enforced by
  reflection over `jsonschema.Schema` fields, so a future library keyword
  disqualifies the fast path instead of slipping through.
- **Graph representation**: `Graph.nodes` is a dense `[]CachedNode` sized from
  the requirement count (`&g.nodes[i]` is stable; nothing appends after the
  build). `CachedNode` is a 40-byte pointer-free record — small integer indexes
  and interned value ids only — so a million requirements are one dense array
  with no per-node allocation. Requirement IDs live in one arena
  (`arena.go`: the ID bytes in slot order plus an open-addressed slot index),
  the repeated short values (status, disposition, verify, outcome) in a
  `u16Interner`, and files, titles, requires-trace-from and suppress lists in
  graph-level tables. Adjacency is CSR in both directions (`csr.go`: offsets,
  targets and a parallel edge-metadata array carrying the `~N` pin and — only
  under `BuildOptions.KeepSourceRefs` — the source-form ref), so an outbound or
  inbound lookup is one bounds pair and a subslice. Trace refs resolve in
  parallel over disjoint slot ranges; the reverse direction is assembled in
  document order by a counting sort, so edge order matches the serial build.
  `BuildOptions{KeepModel, KeepSourceRefs, KeepTitles, DisjointAttrs}` selects a
  full build (`New`, used by `repin`/`export`/`serve`/watch) or the lean one
  `NewFromFacts`, which is what `check` uses: it has no parsed documents at all
  and takes the disjoint values already projected. Duplicate-ID declarations are
  dropped but replayed as `dupAlias` edges so findings are unchanged.
  `QueryGraph` (`query.go`) is the read-only surface the exporter and `serve`
  read: per-node coverage, verification, outbound/inbound and trace-link views
  plus document summaries, the document-level upstream CSR and search — all from
  dense arrays filled once per graph revision (lazily, inside a `sync.Once`) and
  invalidated by `SetFilter`, so a page render never walks the content tree or a
  `map[string]any`. There is no incremental patch path: every change rebuilds
  linearly from resident facts (see the workspace bullet).
- **Properties order**: Required fields first (in schema's `required` order),
  then optional fields (in schema definition order).
- **Trace ref checking**: Pass 2 graph-based trace checks (`graph.CheckResults()`) run after
  Pass 1 validation. Every value in the `trace` attribute is checked against all requirement IDs
  across all documents. Missing refs appear as WARNING-level results, cycles appear as ERROR-level.
  WARNING/INFO do not affect exit code; ERROR does. `graph.New` is started before Pass 1 and joined
  after it, so graph construction hides behind validation with unchanged report order (hence error
  precedence); the checks themselves stay sequential.
- **requires-trace-from document default**: A document may declare
  `x-reqmd.requires-trace-from` in `schema.yaml` as its default downstream
  coverage expectation. At graph build (Pass 1) each requirement's effective
  `requires-trace-from` is its own attribute when declared, otherwise a copy of
  the document default when set. `[]` at either level means explicit opt-out
  ("no downstream coverage expected"); a requirement with neither its own attr
  nor a document default keeps `nil` and falls back to the generic
  untraced/no-downstream boundary checks. Document defaults are validated at
  schema compile time (token pattern `^[a-z0-9_-]+$`, no duplicates), accept a
  scalar string or an array, and resolve through the same doc-id/level index as
  per-requirement tokens (status gate and `--filter` apply identically).
- **Status lifecycle (built-in)**: `status` is a built-in enum `[draft, approved]`.
  Missing status defaults to `approved` (silent). Only `approved` requirements count
  as upstream coverage providers — a `draft` requirement can be referenced by a
  `trace` but does NOT satisfy a `requires-trace-from:` expectation. Extensions via
  `x-reqmd.additional-status-values: [review, ...]` (lowercase-only, no
  built-in collision, no duplicates). Per-document opt-out via
  `x-reqmd.ignore-status: true` (all requirements become coverage providers;
  status filter hidden in HTML export). The `checkNeedsCoverage` gate adds
  `(N draft downstreams ignored)` to the missing-coverage message when
  at least one inbound was filtered by the status check.
- **Version pins**: Trace refs may include a `~N` version pin (e.g. `UP-001~3`).
  When the upstream's `version` differs from the pin, `checkVersionPins()`
  emits a `version-pin` finding: `direction: "outdated"` (upstream newer than
  pin) is ERROR by default but can be demoted to WARNING via the
  `--relaxed-versions` CLI flag; `direction: "predated"` (pin ahead of upstream)
  is always ERROR. Unpinned refs and external/unversioned upstreams skip the
  check. Suppression: `reqmd-suppress: [version-pin]`.
- **Repin (`reqmd repin`)**: Proposes/applies `~N` version-pin updates against upstream
  versions. Pure-`graph.RepinDeltas` computes a sorted list of `RepinDelta`
  (kind: `outdated` | `unpinned` | `predated`); `internal/repin.Apply` rewrites the
  source files in place, scoped to ```reqmd blocks so surrounding Markdown prose is
  preserved verbatim. The out-edge table keeps the full source-form ref
  (`BuildOptions.KeepSourceRefs`) so deltas round-trip without re-parsing
  YAML. Predated findings are surfaced but never auto-fixed — they are data-
  integrity errors. `--promote-unpinned` adds `unpinned` deltas for refs without
  any `~N` against a versioned upstream (opt-in because it converts "no claim" into
  "claimed at current version"). Default behavior is dry-run; `--yes` applies.
- **Verification results (`reqmd check --results`)**: Ephemeral verification
  results close the right side of the V-model. Results are loaded per
  invocation (never persisted in the spec repo) from CTRF JSON reports
  (automated tests) or manual-results markdown dirs (review/inspection/
  analysis). `internal/verify` parses both into a `measureID → latestResult`
  map (latest by CTRF `tests[].stop` or manual `x-reqmd.verified-at`),
  synthesizes one pseudo-requirement per result (`RESULT:<id>`,
  `trace: [MEASURE-ID~N]`, `x-reqmd.outcome: pass|fail|skipped|inconclusive`,
  plus `x-reqmd.verifier`/`x-reqmd.evidence`/`x-reqmd.verified-at`), and
  appends them to the doc slice before the graph build (`NewFromFacts` for
  `check`, `New` for `export`/`serve`). Result attributes are
  tool-owned and namespaced under `x-reqmd.*` (same convention as the
  reqmd-code provenance attributes) so they never collide with authored
  schema attributes. Two new graph checks fire when result nodes are
  present: `missing-verdict` (approved measure with no result, WARNING) and
  `failing-verdict` (latest result is fail, ERROR). The existing
  `  version-pin` check applies to result→measure traces via `~N` pins,
  reusing stale-verdict detection with no new logic. CTRF→measure mapping
  via the `x-reqmd.id` extra field per test. Suppression:
  `reqmd-suppress: [missing-verdict]`, `[failing-verdict]`.

  Results may also bind through test cases: `extra.x-reqmd.case` +
  `verifies` (or `verifies` alone, keyed by the normalized `(suite, name)`)
  synthesizes a `TC:<case>` node with `trace` edges to the verified
  requirements and a `description` body; results merge latest-wins per
  (measure, case) by CTRF `stop`. The synthetic document (RESULT + TC
  nodes) is marked `Document.Synthetic`; repin skips synthetic nodes. The
  outcome-gated checks roll up a measure's evidence over its own results
  and approved, in-filter downstream cases (strict lattice: fail >
  inconclusive > skipped > pass; empty = none) with a memoized
  bottom-up pass; `missing-verdict`/`failing-verdict` skip draft and
  deferred/rejected measures, and failing-verdict names the failing
  case(s). `--ignore-unbound-results` suppresses `unbound-result` warnings
  (x-reqmd present but nothing bindable); result-attributed findings render
  in the report's "Verification results" section / JSON `results` array.
- **Machine-readable findings and `--strict`**: every `CheckResult` carries a
  stable `Code` (`broken-ref`, `ambiguous-ref`, `missing-parent`,
  `duplicate-id`, `duplicate-document-id`, `dangling-upstream`, `circular`,
  `unknown-coverage-source`, `missing-coverage`, `untraced`, `no-downstream`,
  `disposition-reason`, `mandatory-disposition`, `id-prefix`, `version-pin`,
  `missing-verdict`, `failing-verdict`, `verdict`, `disjoint-attribute`,
  `unbound-result`). WARNING findings exit 0 by default; `check --strict`
  promotes any WARNING to exit 1, because a warning-only run on an incomplete
  tree used to be a false green in CI. Document-scoped findings (duplicate
  document-id, dangling upstream) have no owning requirement and render in
  their own report section (`document_findings` in JSON).
- **Boundary inference is shared, not duplicated**: `model.ComputeDocBoundaries`
  is the single implementation used by both the Pass 2 checks
  (`graph.inferBoundaries` is a projection of it) and the HTML export's
  `exporter.ComputeDocBoundaries`. `x-reqmd.upstream.sources` entries are
  resolved with `model.ResolveUpstreamSource` (relative to the declaring
  document, absolute entries used as-is). A root document (top of the V) is
  exempt from `no-downstream`; a leaf document (bottom) is exempt from
  `untraced`. Getting this wrong silently disabled both generic checks across
  a whole tree, because raw source strings never matched document paths.
- **GC tuning and profiles**: `cmd/reqmd/main.go` sets `debug.SetGCPercent(100)`
  by default. Peak RSS lands near 2× the live heap at 100, which is what the 1M
  requirement budget needs: at 200 the same tree expands to ~3× live heap
  (measured 3.03 GB peak RSS for `check @1M` at 200 versus 2.8 GB at 100 before
  the body-less scanner landed). The collector is paid for in CPU instead (~7 %
  of a 1M check). `REQMD_GOGC` overrides it with an integer percentage or `off`
  (an unparsable value reports instead of silently keeping the default).
  `REQMD_SCAN_STATS=1` makes `check` print `scan: N files, M fallback (x%)` to
  stderr, so a collapse in the fast scanner's claim rate is visible without a
  profile (the 1M corpus claims 100 %, the `-prose-stress` fixture is declined by
  design). `REQMD_CPUPROFILE` / `REQMD_MEMPROFILE` write pprof profiles; `main` is
  split into `main`/`run` so those flush before `os.Exit`.
  `parser.Discover(root, opts)` is the one discovery entry point; `ParseOptions`
  carries the three parse knobs. A caller that keeps the content tree but never
  renders it (`export json`/`export graph`, `repin`; `check` streams facts
  instead, `export html`/`csv` keep bodies) passes `DropBodies`, and the parse
  then runs through `internal/parser/fastscan.go`'s single-pass byte scanner,
  falling back to the block-only goldmark parse for any file the scanner
  declines. `EmitHeadinglessRoot` additionally keeps the level-0 headingless
  section node, which is what `ls`/`stats` need. The fallback's
  goldmark parser registers only the structural GFM extensions (tables, task
  lists): bodies are stored as Markdown verbatim and heading text comes from
  `ast.Text`, so the inline extensions (linkify, e-mail scan, strikethrough)
  built AST nodes nothing read — ~45 MB of allocation and ~6 % of CPU,
  verified byte-identical output on `check --json`, `ls`, `export csv` and
  `export html`.
  Measured at 1M connected requirements on tmpfs (12 threads, one run per
  command; RSS is max-of-runs and varies ±10 % between runs) after the Stage 3
  streamed-facts / compact-graph landing: `check` 1.04 s / 1.02 GB peak RSS (was
  1.44 s / 1.84 GB at the previous commit), `check --json` 1.19 s / 1.16 GB,
  `ls --json` 2.41 s / 1.68 GB (was 2.32 s / 2.09 GB), and `serve` 1.97 GB peak
  RSS / 0.66 s edit publish / 168 KB `index.html` / 2.0 MB paginated page /
  0.38 s cold render (was 8.67 GB / 5.03 s / 150 MB / 190 MB). The live heap is
  now the compact graph plus the facts, not the parsed attribute maps: `check`
  never materializes the document tree (`parser.StreamFacts` validates and
  filter-matches each file while its attribute maps are alive and then drops
  it), which is what took `check @1M` under 1 GB. The remaining known gaps are
  stated here rather than implied: `serve` misses both its 1.5 GB RSS and its
  0.55 s edit-publish targets, a cold page render is 0.38 s rather than the
  <150 ms target, and the per-file `FileFacts` disk cache (M4, so a resident
  session could reload facts instead of re-parsing) is deferred. The next
  memory step is that cache, not more collector tuning.
- **Streaming report**: `internal/reporter` exposes `FormatTo(io.Writer)` /
  `FormatJSONTo(io.Writer)`; `Format()`/`FormatJSON()` are thin string wrappers
  kept for tests. The JSON writer emits one document section at a time with
  hand-written framing that reproduces `json.MarshalIndent(jr, "", "  ")`
  byte for byte (verified against captured baselines on the spec tree, an
  error corpus and a 1M-requirement corpus), so the report is never materialized
  whole and `check --json` no longer costs an extra peak of ~3× the output size.
  `check` streams into `cmd.OutOrStdout()`, computes the exit code first, writes
  the report, then returns the `ExitCodeError` so the stderr line still comes
  last.
- **Benchmark harness**: `cmd/reqmd-bench-run` takes its peak RSS from
  `ProcessState.SysUsage().(*syscall.Rusage).Maxrss` (exact; the 10 ms `/proc`
  poller survives only as a fallback) and, with `-ab <old-binary>`, runs both
  binaries over the same corpus with alternating order, reports per-command
  wall/RSS deltas plus throughput, and (with `-parity`, the default) proves
  stdout/exit-code/file-tree equality outside the timed runs — a parity failure
  makes the run exit non-zero. `-env K=V,...` injects `GOMAXPROCS`/`GOMEMLIMIT`/
  `REQMD_GOGC`, `-results` adds the `--results` commands, `-reuse` keeps an
  existing corpus. A/B numbers are only meaningful with `-runs 4` or more: RSS
  is max-of-runs and varies ±10 % run to run.
- **Resident workspace (`internal/workspace`)**: backs `check --watch` and
  `serve`. The tree is held at *file* granularity (`DocEntry.Files` +
  `Ordered`) in the same `model.FileFacts` form `check` streams — each file's
  requirements already schema-validated and filter-matched, every attribute map
  and body released. `reloadFile` compares the SHA-256 of the bytes before
  parsing, so an editor touch, a chmod or a duplicate event costs one read and
  no parse; a `.md` change re-parses that file only, a `schema.yaml` change
  recompiles that document, and a change touching the document set or
  `--results` drops the affected entries. `Apply` then rebuilds the graph
  *linearly* from the resident facts and re-runs the complete check pass, and
  there is no patch path: a linear rebuild cannot disagree with a cold run,
  and it is why any edit kind — attribute edit, add, delete, rename, duplicate
  promotion, schema change, results change, new or removed document directory —
  needs no special case. `TestApply_FuzzMatchesColdCheck` and
  `TestOpen_FilterParity` pin filter parity across a cycle. `Apply` builds the
  same `reporter.Report` a cold `check` produces (one formatter, no drift), and
  incremental speed never comes from checking less.
  `serve` opens with `KeepBodies:false`: a snapshot holds the graph, the
  document stubs, the computed boundaries, the output paths and the per-file
  content hashes, and every page is rendered on request from it, so an edit
  republishes a snapshot instead of building a whole-tree analysis. A
  document's prose is read (and hash-checked against the snapshot) only when one
  of its pages is requested; a mismatch means a re-check is in flight, so the
  request waits up to 2 s for the next snapshot, retries once, then answers 503
  with `Retry-After: 1` rather than render prose the graph does not describe.
  Rendered pages live in a 256 MB byte-bounded LRU with per-key single-flight,
  and a render that finishes for a superseded snapshot is neither cached nor
  served.
- **Baseline diff (`reqmd baseline diff`)**: Loads the spec tree at two git tags
  via `git archive | tar` (no checkout), parses both with the standard pipeline,
  and produces a semantic diff of requirements (added/removed/modified with
  attribute-level detail) and schemas (new/removed properties, changed required
  fields). Output: colored text by default, `--json` for structured. Uses
  `github.com/r3labs/diff/v3` for structured diffing.
- **Submodule diff**: `git ls-tree -t <tag>` extracts submodule commit pins. The
  diff reports added, removed, and updated submodules (same-commit skipped).
  No new dependencies; pure stdlib `os/exec`. Output: short hashes in text,
  full SHA in JSON. Section is hidden when no submodules exist.
- **Attribute filtering (`--filter`)**: Generic attribute-based requirement
  filtering using `expr-lang/expr` as the evaluation engine. A filter expression
  is compiled once at startup into bytecode (`internal/filter.Compile`), then
  evaluated against each requirement's attr map (plus built-in `id` and
  `title` vars). Compile-time validation rejects expressions referencing
  attributes not declared in any `schema.yaml` (global typo check) —
  unless `--relaxed-filter` is set, which downgrades that to a warning and
  additionally allows any attribute *present on a requirement* even when no
  schema declares it (`filter.BuildFoundAttrs` unions those into the allowed
  set; `filter.CompileRelaxed` returns the warnings, which every caller
  prints via `filter.WriteWarnings`). `AllowUndefinedVariables` lets
  per-document attribute absence evaluate to nil.
  The graph is always built from the full tree (trace refs to filtered-out reqs
  still resolve); only per-req checks and coverage are filter-aware via
  `Graph.SetFilter(map[string]struct{})`. Filter-aware coverage (RFC §3.2):
  a filtered-out inbound cannot satisfy coverage for a filtered-in requirement.
  Available on `check`, `ls`, `stats`, `export csv`, `export html`, `serve`, and
  `baseline diff`. `--relaxed-filter` is available on every one of them.
  `baseline diff --filter-a/--filter-b` compares two views of
  the same commit. `--json` adds `"filter"` to the summary object.
- **Disjoint-attribute check (`--disjoint-check <attr>`)**: For every trace link,
  verifies that source and target requirements have at least one overlapping
  value for the named array-typed attribute. Zero intersection → ERROR
  (`CodeDisjointAttribute`); empty/absent = "applies to all" (exempt). Enabled
  via `--disjoint-check <attr>` CLI flag (repeatable) or
  `x-reqmd.disjoint-check: <attr>` in `schema.yaml` (string or array).
  Suppression: `reqmd-suppress: [disjoint-attribute]`.
- **HTML export architecture**: `internal/exporter` has **one** renderer for
  both `export html` and `reqmd serve`: `RenderDocPage` (one document page) and
  `RenderIndex` (the project home), parameterised by `RenderHooks` (page URL,
  on-demand body loader, search endpoint, live-reload script, pagination,
  `Graph` query surface, queue links). The renderer builds an `Analysis`
  (`analysis.go`) over `graph.QueryGraph`, so coverage, verification and
  trace-link state come from the graph's dense query arrays. The Document view is
  server-rendered; Table/Trace/Coverage are rendered on demand by the embedded
  `static/app.js` from the `#req-model` JSON. `static/style.css` and `app.js` are
  `go:embed`-ed, so exports are fully offline and JS failure never hides
  requirement content. The favicon is the site mark inlined as a data URI, so a
  page needs no second file. The outline width is one CSS variable
  (`clamp(200px, 25%, 520px)` by default) set by a drag/keyboard handle. All visual decisions live in one token set at the top of
  `static/style.css` (`:root` light, `html.dark` dark: zinc surfaces, cobalt
  accent, semantic state colours, radii, elevation, type scale); component rules
  below it only consume those tokens (the markdown-alert accents, the overlay
  backdrop and the print base stay literal), and no build step exists. `project.go`
  renders the project home; `reqmd serve`
  serves it at `/`. Client URL-state helpers are exported for
  `static/url_state.test.js`, run by `TestClientURLState` when Node is installed.
  Document pages render on a worker pool of
  `min(NumCPU, docs)`; the project home is written once afterwards
  (`internal/cli/export/html.go`). A document above 2,000 requirements
  (`DefaultPaginationThreshold`) paginates at 1,000 requirements a page
  (`DefaultPageSize`): `export html` packs whole top-level subtrees so a section
  is never split and writes `<slug>-requirements-p2.html` onward (`serve` slices
  by requirement rank so `PageOf` stays one graph read and links use
  `?page=N`). `export html --single-file` keeps the old one-page-per-document
  output, and a project home above the threshold drops the embedded requirement
  index: a static export shows a note in place of the search box, while `serve`
  wires the box to `/api/search` (`RenderHooks.SearchEndpoint`). The threshold is
  a cliff — a document just under 2,000 requirements still renders as one page
  (about 62 MB of HTML at 1M-corpus density). Page file names stay
  `filepath.Base`-derived
  (`<leaf>-requirements.html`) unless several documents share a leaf name, in
  which case the shortest unique run of parent segments disambiguates
  (`outpath.go`), and the chain, the link map and the written files all read the
  same `OutputPaths` map. One path detail is unresolved: a page embeds the
  document directory it was rendered for, spelled the way the run was given, and
  `serve` resolves its root with `filepath.Abs` first, so a served page carries
  absolute local paths (an `export html` run keeps the root spelling the user
  passed).
- **Diagrams**: ` ```mermaid ` blocks reach the exporter as body Markdown, and
  the exporter renders them with `github.com/yuin/goldmark-diagram`'s mermaid
  client renderer pointed at the pinned UMD runtime (`mermaidCDN` in
  `internal/exporter/html.go`, kept in step with the site's pin): a diagram body
  becomes a `<pre class="mermaid">` container, and the renderer appends the
  `<script>` + `mermaid.initialize({startOnLoad:true})` to the converted
  fragment. The UMD build is deliberate — ES modules are blocked by CORS on
  `file://`. Only client-side rendering is wired up; goldmark-diagram's server
  renderer (`mmdc`, needs a Chromium and takes seconds per diagram) is not used.
  This CDN load is the only documented exception to the offline export guarantee
  — see `SW-EXP-004`. The export itself needs no browser, no Node, and no
  vendored blob; `static/style.css` (`.prose pre.mermaid`) only styles the
  container.
- **goldmark v2 AST**: `mdParser` is a `parser.Parser` (no renderer) and the
  exporter owns a `parser.New` + `html.New` pair, because v2 removed
  `goldmark.Markdown`/`goldmark.New`/`Convert` and split extensions into
  `parser.Extension` and `renderer.Extension[C]`. Consequences that bite when
  touching the parser: fenced and indented code blocks are one node type
  (`ast.CodeBlock`, kind via `CodeBlockKind`, info via `Language`), block content
  moves through `text.Lines`/`text.Value` instead of `Segment`/`Lines()`, block
  nodes expose `Source()` (only inline-parsed nodes have it), and node mutation
  methods no longer take a `self` argument.
- **Exchange-format import pipeline (v1)**: Every importer is split into a
  *producer* and the single *renderer*. The format is neutral: a bundle declares
  `"$schema": "https://reqmd.dev/exchange/v1/schema.json"`, each document has a
  stable `key` and `title`, and content is a **nested** tree of items whose
  `kind` is `requirement` (content: a reqmd block, validated, traced, counted)
  or `section` (structure only: heading, prose, children; no fields, no status,
  never traced to, never counted). Folder-versus-leaf is derived from
  `children`, never stored, so adding a subsection cannot change a node's kind.
  Nesting replaces a parent pointer, so a cycle, an out-of-order child and a
  dangling parent are unrepresentable. Requirements carry the producer's own
  stable `key` (unique per document) which becomes
  `<x-reqmd.id-prefix><key>`; `links` name other items by key (`"17"` locally,
  `"brakes/17"` across documents) and are rewritten to full requirement IDs,
  while `refs` carry external requirement IDs verbatim and are never resolved.
  Everything reqmd-specific lives in the optional `x-reqmd` block (`id-prefix`,
  `level`, `document-id`, `upstream`, `requires-trace-from`, `external`, `dir`,
  `file`), so a producer that is not reqmd-aware omits it. `properties`/
  `required` describe the reqmd-block JSON Schema; there is no field inheritance.
  A `body` must contain no headings — a producer obligation the renderer does
  **not** check, because that would need a Markdown parser in the render path.
  `exchange.Build` validates every rule in one pass and reports the violations
  together (max 20, addressed by item path): `$schema` mismatch, empty document
  list, duplicate/malformed document key, missing title, unknown or missing
  `kind`, requirement without key, duplicate key per document, fields or status
  on a section, undeclared field, unsatisfied `required`, nested attribute
  value, malformed attribute name, unresolved `link`, link to a section, title
  with a line break, escaping directory, nesting deeper than six heading
  levels, duplicate output path. `Decode` additionally rejects unknown fields,
  trailing data and nesting beyond 32 levels. `--validate-only` runs the same
  validation without writing; `--status-map "In Review=review"` maps a source
  vocabulary (an unmapped foreign value falls back to `approved` and is kept as
  `x-reqmd.source-status`).
  The `reqmd-code` bundle wraps this per package, and adds a requirement-less
  root document that carries the umbrella schema. The Go types in
  `reqmd-import/exchange` are the shared contract (imported by `reqmd-code`), and
  the Python `reqmd-io` package mirrors the same JSON shape.


```sh
go test ./...                         # reqmd unit tests (10 packages)
go test ./reqmd-code/...              # reqmd-code unit tests
go test ./reqmd-import/...            # exchange-format + writer unit tests
cd python && python -m unittest discover -s tests   # reqmd-io tests
go test -v ./internal/parser/   # parser tests (most complex)
go test -v ./internal/schema/   # schema tests (Compile, Validate, Properties)
go test ./internal/reporter/    # reporter tests (ExitCode, Format, FormatList, FormatStats, Warnings, FormatJSON, FormatListJSON, FormatStatsJSON)
go test ./internal/exporter/    # exporter tests (CSV + HTML format)
go test ./internal/model/       # model tests (struct construction)
go test ./internal/diff/        # baseline diff tests
go test ./internal/verify/      # CTRF parser, manual-results loader, merge, synth
go test ./internal/repin/        # repin tests (Build, Apply, format, whole-ref match safety)
go test ./internal/filter/       # filter compilation, matching, FilterDocs, MatchingIDs
go test ./internal/workspace/    # resident session: Apply vs cold run, per-file granularity, watcher, results refresh
go test ./internal/workspace/ -run TestApply_Fuzz  # 200 random edits vs a cold run
```

Tests use inline fixtures (no external files). No integration prerequisites.
Parser tests use `t.TempDir()` for file-based test cases.

## Go dependencies

| Package | Purpose |
|---------|---------|
| `github.com/spf13/cobra` | CLI framework |
| `github.com/yuin/goldmark/v2` | Markdown AST parsing and HTML rendering (v2 module path) |
| `github.com/yuin/goldmark-meta/v2` | YAML frontmatter → document metadata |
| `github.com/yuin/goldmark-alert` | GitHub-style `> [!NOTE]` alerts in exported bodies |
| `github.com/yuin/goldmark-diagram` | Client-side Mermaid rendering of ` ```mermaid ` blocks |
| `github.com/yuin/goldmark-highlighting/v3` | chroma syntax highlighting (pulls chroma v3, needs Go 1.27) |
| `github.com/yuin/goldmark-emoji/v2` | GitHub emoji shortcodes |
| `gopkg.in/yaml.v3` | YAML parsing |
| `github.com/google/jsonschema-go/jsonschema` | JSON Schema 2020-12 validation |
| `github.com/r3labs/diff/v3` | Structured diffing for baseline comparison |
| `github.com/mattn/go-isatty` | TTY detection for interactive `repin` prompt |
| `github.com/fsnotify/fsnotify` | Filesystem watching for `serve` live-reload |
| `golang.org/x/sync` | Parallel document loading via `errgroup` |
| `github.com/expr-lang/expr` | Expression evaluation engine for `--filter` attribute filtering |

**goldmark is on v2** (`github.com/yuin/goldmark/v2`), which is a separate
module path from v1 — every goldmark extension must import v2 or it cannot be
linked. KaTeX (`FurqanSoftware/goldmark-katex`) and Pandoc fenced divs
(`stefanfritsch/goldmark-fences`) were dropped because they are v1-only; the
alert extension covers callouts instead, and `$x^2$` is now plain text. Adding a
new extension means checking it imports `github.com/yuin/goldmark/v2`, and
registering it as a `parser.Extension` (structural, on `mdParser`) or a
`renderer.Extension[C]` (presentational, on the exporter's renderer).

## Important gotchas

- Schema files are named `schema.yaml` (the spec previously referenced `doc.schema.yaml`).
- The `$id` field in schema files is a relative URI. It resolves against the schema's
  `file://` base URI set automatically by the compiler.

# Development rules

## Backward compatibility

Do not care about backward compatibility but on writing clean code. Do not create code branches to be able to read old content versions.
Breaking changes are not a problem.

## Coding standards

Always comply to common best-practices and coding standards whenever possible

- DRY
- Clean Code
- KISS

## Test coverage

Whenever larger functionality is added, make sure to add unit-tests for
testing the functionality.

## Version control

This project uses Jujutsu (jj) as its own VCS. For each new feature create a new changeset.
Do not use Git for the tool's own history.

Note: the `baseline diff` command and `internal/parser/git.go` shell out to `git` to
read document trees (the spec repos reqmd operates on), which are typically git-backed.
That is expected: jj for the tool, git for the document trees the tool validates/diffs.

## Keep documentation up to date

After adding functionality:

- Check and update README.md
- Make sure that the specification (the `spec/` tree) is up to date
- Make sure that the software architecture (spec/workspace.dsl) is up to date
