---
title: "Benchmarks"
description: "How fast is reqmd? Real numbers: a few thousand requirements in ~0.1 s, and a connected 100,000-requirement V-model in ~0.4 s."
weight: 5
---

reqmd is fast enough to run on every commit and every save. This page shows the numbers we measured, what dominates them, and what to do instead when a tree gets too big for a cold run on every keystroke.

Every number here is wall-clock time (how long the command takes) and peak resident memory, on the hardware named at the bottom. The commands are the ones `reqmd-bench-run` measures, so you can reproduce them.

## The real spec tree

The tool's own spec: 3,857 requirements across 33 document directories — six hand-authored V-model layers plus the generated code-proxy documents. Run `reqmd stats spec/` for the exact totals on your checkout.

| Command | Time | Peak RSS |
|---|---|---|
| `reqmd check` | 99 ms | 36 MB |
| `reqmd check --json` | 96 ms | 37 MB |
| `reqmd ls` | 95 ms | 36 MB |
| `reqmd stats` | 82 ms | 35 MB |
| `reqmd export html` | 194 ms | 53 MB |

At this size every command is a fraction of a second and memory is in the tens of megabytes. Most project specs are in the hundreds to low thousands of requirements — this size.

## A connected V-model at 100,000 and 200,000

The synthetic corpus is a real V-model, not a copy of one document: 42 document directories across the layers, with cross-component fan-in — each software requirement traces to a system requirement, each system requirement to a stakeholder need, each test to a software requirement. Trace references are qualified across documents, so the graph stays connected at full size instead of degenerating into isolated islands.

That topology matters: a connected graph is the one that costs something, because every trace has to be resolved across document boundaries. The numbers below are the median of three runs.

### 100,000 requirements, 42 document directories

| Command | Time | Peak RSS |
|---|---|---|
| `reqmd check` | 390 ms | 174 MB |
| `reqmd check --json` | 417 ms | 190 MB |
| `reqmd ls` | 629 ms | 231 MB |
| `reqmd stats` | 358 ms | 211 MB |
| `reqmd export html` | 3,334 ms | 556 MB |

### 200,000 requirements, 42 document directories

| Command | Time | Peak RSS |
|---|---|---|
| `reqmd check` | 667 ms | 304 MB |
| `reqmd check --json` | 745 ms | 335 MB |
| `reqmd ls` | 1,173 ms | 424 MB |
| `reqmd stats` | 647 ms | 380 MB |
| `reqmd export html` | 6,716 ms | 1,127 MB |

Doubling the tree roughly doubles the time and the memory. There is no cliff and no super-linear blowup at the sizes we measured; `check` costs about 4 µs and under 2 KB of peak memory per requirement end to end.

## What is expensive

At 100,000 requirements, `reqmd check` finishes in under 0.4 s. The split below was measured on the same corpus on an earlier build, when that run still took 1.6 s, so the absolute times are out of date; the shares are why the check pass was left alone.

| Phase | Time |
|---|---|
| Parsing the Markdown files and JSON-Schema-validating every `reqmd` block | ~1.1 s |
| Building the trace graph | 345 ms |
| All trace and coverage checks together | 149 ms |

The lesson is that **reading and validating the documents is the cost, not the checks.** Parsing plus schema validation account for roughly two thirds of the run; the graph is a fifth; the checks that people assume are expensive are under a tenth. Optimising the check pass would move 149 ms; that is not where the time is.

Which commands pay for the graph:

| Command | Builds the trace graph | Why |
|---|---|---|
| `reqmd check` | yes | Trace resolution, coverage, cycles, pins, verdicts |
| `reqmd export html` | yes | Coverage/verdict chips and the document-chain navigation |
| `reqmd export json` | yes | `traces.ndjson` with `resolved` flags, and `findings.ndjson` |
| `reqmd serve` | yes | Same analysis as the export, kept resident |
| `reqmd ls` | no | Lists what is written, in document order |
| `reqmd stats` | no | Counts attribute values |
| `reqmd export csv` | no | Same rows as `ls`, as a table |

So `ls`, `stats`, and `export csv` are the cheapest commands and the least useful as a gate: they never look at a `trace:` reference. A green `ls` says nothing about the chain.

`export html` is the slowest command at scale — 3.3 s at 100,000 and 6.7 s at 200,000 — because it renders a card per requirement and runs the full analysis first. It is not incremental.

## Watching instead of re-running

For editing, `reqmd watch <root>` keeps the tree resident and re-checks on save. On the 100,000-requirement connected corpus, measured before the compact-graph work (a cold `check` on that corpus is 0.39 s today), so read the table for the ratio between a cold run and one edit, not the absolute times:

| Operation | Time |
|---|---|
| Cold start (full parse + schema validation + graph + checks) | 2.07–2.11 s |
| One-file edit → fresh findings | 186–271 ms |
| …of which the checks themselves | ~150 ms |
| One-file edit on the real `spec/` tree | ~12 ms |

An edit re-parses only the changed file and patches the graph; it does not rebuild either. That took the per-edit feedback from 494–515 ms to 186–271 ms. What is left is mostly the check pass, which deliberately still runs complete against the whole tree — cross-document trace resolution is never weakened for the sake of latency.

## Garbage collection

At these sizes the collector is a visible cost, and most of what it costs is *volume*, not pause: a 100,000-requirement `check` allocates roughly 900 MB of short-lived objects (about 9 KB per requirement) and marks a live heap that peaks near 370 MB. Before tuning, the collector used about 14 % of process CPU; three changes brought the measured run from 1,390 ms to 1,170 ms on the same machine:

| Change | What it does | Effect at 100,000 |
|---|---|---|
| `check` parses without retaining prose | A check never renders a body, so the parse no longer builds or keeps node prose and rationales | −3.5 % wall, −25…50 MB retained |
| Collector target 200 instead of the default 100 (`REQMD_GOGC=200`) | Fewer, cheaper cycles; the live set is what each cycle marks | −6.6 % wall, GC CPU 14 % → 7 %, pause 358 → 194 ms |
| Goldmark inline extensions off for the validator | Bodies are stored as Markdown and heading text comes from text nodes, so linkifying URLs and scanning e-mails built AST nodes nothing reads | −7 % wall, −45 MB allocated |

The rest of the allocation volume is the Markdown AST itself (about 19 % of all bytes), JSON Schema validation (9 %), and the trace graph (9 %). Those are structural — they are what the Stage 2 plan (`CompactGraph`) is for. Raising the collector target further (400, 800) keeps buying CPU at a steep memory price: 400 costs +40 % RSS at 200,000 requirements for about 10 % wall time, and disabling the collector entirely costs more than twice the memory and is not faster.

The shipped default stays at 100 anyway: 200 is faster but a million-requirement tree then needs ~3 GB of live heap and blows the 1 GB peak-RSS budget, so the collector is paid for in CPU (~7 % of a 1M `check`) instead.

A tight `GOMEMLIMIT` is *not* a cure: pinned to 512 MiB on a 200,000-requirement tree the collector spends 57 % of CPU trying to keep up and the run takes 81 % longer. `REQMD_GOGC` is there for the case where you know your CI box has memory to spare.

## Memory

Peak memory tracks the tree size: 36 MB for the real spec, ~175 MB at 100,000 requirements, ~305 MB at 200,000 — `check` figures; `export html` peaks higher, at 556 MB and 1.1 GB. `reqmd watch` holds the resident tree, so a watch session sits at roughly the cold-run peak for as long as it runs; a 100,000-requirement corpus is a couple of hundred megabytes resident.

## What this means for CI

Run `reqmd check --strict` on the **assembled tree** — the root that holds every document directory, including submodules. That is the gate:

```sh
reqmd check --strict requirements/
```

`--strict` exits 1 on any WARNING-level finding, not just errors. Without it, broken references, unknown coverage sources, untraced requirements, missing downstream coverage, and dangling `upstream.sources` are warnings and the run exits 0 — a partially assembled or half-linked tree goes green. `--json` adds `"strict": true` to the summary so the report records which mode produced it.

Two things that do **not** work as a way to make CI cheaper:

- **Checking a subtree instead of the whole tree.** A check on one document directory cannot validate cross-document trace chains: the references that leave the directory resolve nowhere, so the run either fails on references that exist elsewhere or passes while proving nothing about the chain. The check is cheap enough on the assembled tree; splitting it removes the guarantee you were buying.
- **Caching `--json` output keyed on a tree hash.** `check` builds its graph in memory on every run and takes ~100 ms on a 3,857-requirement tree. There is no cache to maintain because there is nothing worth caching.

For reporting views, narrow with `--filter` rather than a smaller root: the graph is still built from the full tree, so trace refs keep resolving, while the output only shows the requirements you asked for.

## Known limits

- **Resident memory scales with the tree.** `reqmd watch` at 100,000 requirements is a couple of hundred megabytes; a million-requirement resident tree does not fit yet, so watch mode is for trees in the hundreds of thousands. Cold runs are fine at 200,000.
- **`export html` is not incremental.** At 100,000 requirements it is seconds, not milliseconds. Use `serve` for browsing and keep the export a build step.
- **A subtree check does not validate trace chains.** Covered above; it is the one measurement-adjacent mistake that silently weakens CI.

## How the numbers were measured

Two bundled tools do the work: `reqmd-bench-gen` builds a corpus, `reqmd-bench-run` runs each command and records wall time and peak RSS.

The connected corpus is generated from scratch: the requested total is split across the V-model layers and components, and every document is emitted with references that cross document boundaries. Nothing is copied from `spec/`; the only input is the target requirement count.

```sh
# Build the bench tools
go build -o reqmd-bench-gen ./cmd/reqmd-bench-gen
go build -o reqmd-bench-run ./cmd/reqmd-bench-run
go build -o reqmd ./cmd/reqmd

# Real spec baseline plus a connected 100k / 200k V-model
./bench.sh --topology connected --scales 100000,200000

# Or invoke the runner directly
./reqmd-bench-run -src spec/ \
                  -gen ./reqmd-bench-gen \
                  -reqmd ./reqmd \
                  -topology connected \
                  -scales 100000,200000 \
                  -work /tmp/reqmd-bench \
                  -out /tmp/reqmd-bench-results.json
```

The numbers on this page are the median of three runs; the watch figures are ranges from an earlier build and predate the compact-graph work. `bench.sh` defaults to more runs per measurement and reports the median; its saved JSON includes the CPU model, core count, Go version, and kernel for reproducibility.

**Hardware:** 12th Gen Intel Core i5-1245U (12 threads), 2022 mainstream laptop CPU, Linux, Go 1.27. A desktop or server CPU with more performance cores will be faster; the ratios between phases will hold.

## See also

- [Quickstart](/quickstart/) — try `reqmd check --strict` on the bundled spec.
- [CI integration](/quickstart/06-ci-integration/) — the gate in a workflow file.
- [`reqmd-bench-gen` source](https://github.com/dVoo/reqmd/tree/main/cmd/reqmd-bench-gen) — the corpus generator.
- [`reqmd-bench-run` source](https://github.com/dVoo/reqmd/tree/main/cmd/reqmd-bench-run) — the benchmark runner that produced these numbers.
