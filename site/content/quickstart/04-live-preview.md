---
title: "Step 4 — Live preview"
description: "Serve a live-reloading HTML preview of the boot-sequence spec while you edit it."
weight: 4
---

Serve a live-reloading HTML preview of the [boot-sequence spec](/quickstart/02-trace-your-spec/) while you edit it.

## Start the server

```sh
reqmd serve 02-trace-your-spec/
```

This serves the preview at `http://localhost:8080` (pass `--open` to launch a browser) showing the HTML export with live reload. Every time you save a `.md` or `schema.yaml` file, the browser auto-refreshes via SSE (Server-Sent Events).

Every file event goes through the `--debounce` window (default `200ms`) before
a re-check runs. Each cycle runs the same passes as `reqmd check` — schema
validation, trace graph, coverage — and renders pages from that snapshot, so a
save republishes both attribute errors and trace findings.

## Flags

| Flag | Default | What it does |
|------|---------|--------------|
| `--addr` | `localhost:8080` | Listen address |
| `--open` | `false` | Open the preview URL in the default browser once listening |
| `--debounce` | `200ms` | Debounce window for file-change events |
| `--results` | _(none)_ | Load verification results (CTRF `.ctrf.json` or manual-results dirs). Repeatable. Result file changes also trigger rebuild. |
| `--semantic` | `false` | Load a local embedding model in the background and fuse vector matches into `/api/search` |
| `--semantic-model` | `blink-8m` | Model preset: `blink-8m`, `multilingual`, or `base-4m`. An explicit flag implies `--semantic`. |
| `--semantic-max-reqs` | `50000` | Refuse the vector index above this requirement count (`0` = unlimited, negative is an error) |

`serve` always serves the whole tree: there is no `--filter`/`--relaxed-filter` flag. Filtering happens in the served HTML — the toolbar writes `f=attr:value` URL state that narrows the views.

## Search

The palette (⌘K / Ctrl+K) searches across every document
through `/api/search`, which returns ranked hits, plain-text snippets, and counts
per document, type, status, and verdict; on document pages it offers an "All
docs | This doc" scope.

Semantic search is opt-in because it costs a weights download (tens to hundreds
of megabytes, model-dependent) and resident memory for the vectors:

```sh
reqmd serve 02-trace-your-spec/ --semantic
reqmd serve 02-trace-your-spec/ --semantic --semantic-model multilingual
```

The first load downloads the weights into `REQMD_MODEL_DIR`, else an existing
`GO_POTION_HOME`, else `<user cache>/reqmd/models`, and prints the chosen preset
and cache directory. `REQMD_SEMANTIC_MODEL` picks the preset for a run that is
already semantic-enabled; it never enables one.

The preview keeps answering from full-text search while the vector index builds,
and also when it cannot be built: a model that fails to download or load, a tree
above `--semantic-max-reqs`, or vectors that would exceed a quarter of the
process memory limit all fall back to full-text search, with the state
(`indexing`, `disabled_limit`, `disabled_memory`, `error`) shown in the palette.

## Usage

```sh
# Serve the preview (open it yourself at the printed URL)
reqmd serve 02-trace-your-spec/

# ...or let reqmd open the browser
reqmd serve 02-trace-your-spec/ --open

# With verification results — verdict badges on measure cards
reqmd serve 02-trace-your-spec/ --results 11-verification-results-ctrf/
reqmd serve 02-trace-your-spec/ --results 12-review-documentation/
```

## With verification results

Pass `--results` (repeatable) to load CTRF or manual verification results. Verdict badges appear on measure cards (pass / fail / skipped / inconclusive). Result files are watched alongside spec files — editing a CTRF JSON or manual-results markdown triggers a rebuild after the debounce window and a browser refresh.

```sh
reqmd serve 02-trace-your-spec/ --results 11-verification-results-ctrf/
```

The `failing-verdict` graph check runs on every rebuild: a `fail` verdict on a measure produces an ERROR-level finding, turning the status line red.

## Where to look things up

Every `reqmd serve` flag in one table: [`reqmd serve` in the cheat sheet](/cheat-sheet/#reqmd-serve--live-reloading-html-preview)

## What's next

Now look at the status lifecycle — how draft and approved requirements affect coverage — go to [Step 5](/quickstart/05-status-disposition/).
