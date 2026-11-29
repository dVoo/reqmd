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

`serve` always serves the whole tree: there is no `--filter`/`--relaxed-filter` flag. Filtering happens in the served HTML — the toolbar writes `f=attr:value` URL state that narrows the views.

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

Now look at the status lifecycle that makes `SW-001` a draft — go to [Step 5](/quickstart/05-status-disposition/).
