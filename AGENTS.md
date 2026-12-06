# ReqMD — AGENTS.md

## Overview

Go CLI and spec for **reqmd**, a tool that validates and exports requirement specs stored in Markdown files with embedded `reqmd` YAML blocks validated against JSON Schema 2020-12.

- **Binary name:** `reqmd` (not `mdreq`).
- **Go workspace (`go.work`):** links three independent Go modules — root (`reqmd`), `reqmd-code`, and `reqmd-import`. Note: `./...` alone stops at module boundaries; pass all three module paths for repo-wide builds/tests.
- **Python package (`python/`):** `reqmd-io` (import `reqmd_io`), typed dataclasses emitting exchange-format v1 JSON with **no** Markdown/YAML logic. Versioned independently via `py-v<version>` tags (never bare `v*`).

## Go Editing & Refactoring

Do **not** use Python scripts, `sed`, or ad-hoc regexes to search, refactor, or rewrite Go code.

- **Use `gopls`** for semantic operations:
  - Finding definitions, implementations, and all references across the `go.work` workspace.
  - Renaming symbols (`gopls rename`), updating signatures, and organizing imports.
  - Checking diagnostics/type errors before running `go test`.
- **Use `ast-grep` (`sg`)** for structural search and bulk code transformations:
  - Finding call patterns, struct literals, or error-handling idioms (`sg -p '<pattern>' -l go`).
  - Performing syntax-aware rewrites (`sg -p '<pattern>' -r '<rewrite>' -l go -U`) so comments, strings, and unrelated identifiers are never corrupted.
- Fall back to targeted file edits only for localized, non-repetitive changes.

## Build & Test

```sh
# Build all binaries
go build -o reqmd ./cmd/reqmd
go build -o reqmd-code ./reqmd-code/cmd/reqmd-code
go build -o reqmd-import ./reqmd-import/cmd/reqmd-import

# Test everything across the Go workspace
go test ./... ./reqmd-code/... ./reqmd-import/...

# Test Python package
cd python && python -m unittest discover -s tests

# Workspace fuzz parity test (200 random edits vs cold check)
go test ./internal/workspace/ -run TestApply_Fuzz
```

- Tests use inline fixtures and `t.TempDir()` — no external setup required.
- Exit codes for `reqmd`: `0` (valid), `1` (validation error, or warning under `--strict`), `2` (parse error).

## Repo Layout

- `spec/` — the authoritative, dogfooded V-model spec tree (`spec/workspace.dsl` holds the C4 Structurizr model; there is no generator for it, hand-edit).
- `cmd/reqmd/main.go` — `reqmd` CLI entry point; cobra commands live in `internal/cli/`.
- `internal/` — core packages (`model`, `parser`, `schema`, `graph`, `search`, `reporter`, `exporter`, `diff`, `verify`, `repin`, `filter`, `workspace`, plus `spec` — the shared load/parse/filter/graph pipeline every tree-reading command goes through — and `cli`, the cobra command tree; `skills` embeds the Agent Skills that `reqmd skill install` writes and the Hugo site mounts; `ci` holds no production code and is the guard test over the shipped GitHub Actions surface).
- `.github/` — the reusable GitHub Actions surface this repository publishes for consumers: `actions/setup` (install the three pinned release binaries — `reqmd`, `reqmd-code`, `reqmd-import` — each verified against its own `SHA256SUMS.txt` line), `actions/code-proxies` (generate the code-proxy layer during the run instead of committing it), `actions/pr-report` (the sticky pull-request comment), and the `workflows/check.yml`, `diff.yml` and `pages.yml` reusable workflows (`on: workflow_call`). Consumers pin a release tag; `internal/ci` asserts the invariants they rely on (no `pull_request_target`, no write permission inside a reusable workflow, no moving-branch `uses:`). `.yamllint` records the house rules for these files.
- `reqmd-code/` — tree-sitter source extractor (C, C++, Go, Python, Rust) emitting exchange-format v1 JSON to stdout. Languages are one declarative `Spec` table per language in `reqmd-code/internal/lang/<name>.go` (with `queries/<name>.scm`), listed in `registry.go`'s `all` and walked by a single `Parse`.
- `reqmd-import/` — exchange-format v1 renderer. The renderer is unexported in `reqmd-import/exchange` (`render.go`), the idempotent write policy is `reqmd-import/internal/cli/write.go`, and `exchange` is the shared contract package imported by `reqmd-code`. (`reqmd init` also writes files, from its own `internal/cli/init_templates` presets, not through the renderer.)
- `python/` — `reqmd-io` exchange-format producer library + CSV importer example.
- `quickstart/` & `site/` — the tutorial lives in `site/content/quickstart/*.md` (Hugo source for `reqmd.dev`) and is authored nowhere else; each `quickstart/NN-*/` holds that step's example spec tree plus a `README.md` pointer to its page.
- `bench.sh` & `cmd/reqmd-bench-*` — benchmark harness. `bench.sh` is a thin wrapper; the flags (`-ab <old-bin>`, `-parity`, `-runs`, `-scales`, `-topology`) belong to `cmd/reqmd-bench-run`, which owns their defaults.
- `discussions/` — design RFCs and review notes.
- `LICENSE` (GPL-3.0) and `THIRD_PARTY_NOTICES` — the go-potion MIT licence compiled into the binary and the POTION model-weight terms `reqmd serve --semantic` downloads at run time.

## Architecture & Key Invariants

### Content Model & Parsing
- **Document tree:** `#` (h1) is `Document.Title`, never a node, and cannot hold a `reqmd` block. `h2+` with a `reqmd` block (`yaml reqmd` or `reqmd`) is `KindRequirement`; everything else (including level-0 headingless prose) is `KindSection`. `ParentID` is the nearest ancestor *requirement*.
- **Two parse paths:**
  - `parser.StreamFacts(root, parser.FactsOptions{...})` (`check`): streams, validates, filter-matches, and projects each file into `model.FileFacts`, then drops the tree and attribute maps.
  - `parser.Discover(root, opts)` (`export`, `repin`, `ls`, `stats`): builds the content tree. With `DropBodies: true`, tries `fastscan.Scan` (single-pass byte scanner) before falling back to a block-only goldmark parser.
- **goldmark v2 gotcha:** The repo uses `github.com/yuin/goldmark/v2` (incompatible with v1 extensions). Any new extension must import `/v2` and register as a `parser.Extension` (on `mdParser`) or `renderer.Extension[C]` (on the exporter). Fenced and indented code blocks share `ast.CodeBlock`.

### Schema & Validation
- Schema files are always named `schema.yaml` (not `doc.schema.yaml`). Relative `$id` values resolve against the `file://` base URI set by `schema.Compile`. - `schema.Compile` clones caller maps/builtins and caches `$ref`-free schemas by SHA-256. Pass 1 validation uses an accept-only fast path (`fast.go`); any unproven case falls back to `jsonschema.Resolved.Validate`.
- **Status lifecycle:** built-in `[draft, approved]` (missing defaults to `approved`). Only `approved` requirements satisfy `requires-trace-from` coverage unless `x-reqmd.ignore-status: true`.
- **Boundary inference:** `model.ComputeDocBoundaries` is the single shared implementation for both graph checks and HTML export. Never duplicate it.

### Compact Graph & Resident Workspace
- `Graph.nodes` is a dense `[]CachedNode` (40-byte pointer-free records) with interned strings and CSR adjacency (`arena.go`, `csr.go`). `QueryGraph` (`query.go`) is the read-only surface for `exporter` and `serve`.
- `internal/workspace` backs `reqmd watch` and `serve` (both open `workspace.Open`) using per-file `FileFacts`. **There is no incremental graph patch path:** edits re-parse only changed files (gated by SHA-256) and rebuild the graph linearly so watch/serve results always match a cold `check`.
- `reqmd serve` keeps no parsed content trees or attribute maps: it opens the tree through `workspace.Open`, which holds per-file `model.FileFacts` from `parser.StreamFacts`; a document's Markdown is read and hash-checked against the snapshot on demand for rendering, and rendered pages are cached in a 256 MB byte-bounded LRU. The cross-document search index is maintained separately from stripped, length-capped plaintext records (`internal/search`), updated incrementally per file by SHA-256 so an unchanged file is never re-read or re-projected.

### Exporters & Exchange Pipeline
- **Single HTML renderer:** `internal/exporter` (`RenderDocPage`, `RenderIndex`) powers both `export html` and `serve` via `RenderHooks`. Assets (`static/style.css`, `static/app.js`) are `go:embed`-ed for offline use (the only CDN exception is client-side Mermaid UMD for `mermaid` fenced blocks). Documents over 2,000 requirements paginate at 1,000/page.
- **Cross-document search:** `internal/search` projects requirements into flat records and builds an immutable BM25 index; `RenderHooks.SearchEndpoint` is the only mode switch (serve sets `/api/search`, `export html` never does). An export writes the shared root `search-index.js` (`search.CompactScript`, metadata and attribute tags only, hrefs relative to `index.html`) and every page reaches it through its `data-root-prefix`. There is no search-size threshold: every export is cross-document searchable offline from `index.html`, and serve always searches through its endpoint. Semantic (vector) search is opt-in via `--semantic` in serve only; `internal/search` exposes the engine an injected `Embedder` backs, so the package itself carries no model dependency.
- **Streaming reporter:** `internal/reporter` streams text and JSON directly to `io.Writer` without materializing the full report in memory.
- **Exchange format v1:** Producers (`reqmd-code`, `reqmd-io`) emit JSON; `reqmd-import` is the sole Markdown/YAML writer. `reqmd-import/exchange` is the single source of truth for the schema.

### Runtime Env Knobs
- `REQMD_GOGC` — overrides default `debug.SetGCPercent(100)`.
- `REQMD_SCAN_STATS=1` — logs `fastscan` claim/fallback rates to stderr.
- `REQMD_CPUPROFILE` / `REQMD_MEMPROFILE` — writes pprof profiles.
- `REQMD_MODEL_DIR` — semantic model cache directory; resolved once at `reqmd serve` startup and applied through `GO_POTION_HOME` (`REQMD_MODEL_DIR` > existing `GO_POTION_HOME` > `<user cache>/reqmd/models`).
- `REQMD_SEMANTIC_MODEL` — semantic model preset (`blink-8m` default, `multilingual`, `base-4m`); selects the preset only and never enables semantic search.

## Development Rules

- **No backward compatibility:** Prioritize clean code over legacy support. Do not add branches to read old content versions; breaking changes are fine.
- **Coding standards:** Follow DRY, Clean Code, and KISS.
- **Tests:** Add unit tests for any non-trivial feature or bug fix.
- **Version control (Jujutsu):** This repo uses `jj` for its own history. Create a new changeset for each feature; do **not** use `git` for reqmd's own commits. (Shelling out to `git` inside `baseline diff` / `internal/parser/git.go` is expected — that reads target spec repos.)
- **Keep docs in sync:** After adding functionality, update `README.md`, the `spec/` tree, and `spec/workspace.dsl`.
