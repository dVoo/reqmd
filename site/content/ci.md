---
title: "GitHub Actions"
description: "The shipped CI surface as building blocks: an install action, a code-proxy generator, reusable workflows for validation, baseline diff and Pages, and a sticky PR report you can drop into your own pipeline."
weight: 45
---

reqmd ships its CI surface as GitHub-native building blocks: one install action,
one code-proxy generator, three reusable workflows, and one pull-request report
action. None of them is specific to this repository, so a spec tree in your
repository can validate, diff, and publish itself with a handful of YAML lines.

Every block installs the same three release binaries you would download by hand
— `reqmd`, `reqmd-code` and `reqmd-import`, named `<tool>-<os>-<arch>` (plus
`.exe` on Windows) and verified against the release's one `SHA256SUMS.txt` — so
a CI run and a developer laptop get the same tools.

## Pick the shape that fits

**Whole-job reusable workflow.** One `uses:` gives you checkout, install,
`reqmd check`, a step summary, and a job status that mirrors reqmd's own exit
code. Use it when the gate is the whole job.

```yaml
jobs:
  check:
    uses: dVoo/reqmd/.github/workflows/check.yml@v0.5-alpha
    with:
      dir: spec
      strict: true
```

**Composite actions inside your own job.** Use these when reqmd is one step in a
pipeline you already own: after your test suite produced CTRF results for
`--results`, inside a matrix, next to a coverage upload, or in a job that must
run on Windows or macOS.

```yaml
steps:
  - uses: actions/checkout@v4
    with:
      fetch-depth: 0
      persist-credentials: false
  - uses: dVoo/reqmd/.github/actions/pr-report@v0.5-alpha
    with:
      dir: spec
      results: ci-artifacts/tests.ctrf.json
```

**The raw CLI.** When you need a flag, a command, or an output shape the shipped
surface does not cover (`reqmd ls`, `reqmd stats`, `reqmd export csv`,
`reqmd repin`, a custom reporter), install with the setup action and call
`reqmd` yourself. The [cheat sheet](/cheat-sheet/) is the flag reference.

```yaml
  - uses: dVoo/reqmd/.github/actions/setup@v0.5-alpha
  - run: reqmd export csv spec -o out/
```

The three shapes compose: the workflows install through the same setup action,
and any step after a `uses:` of it can call `reqmd`, `reqmd-code` or
`reqmd-import` directly, because the binaries are on `PATH` for the rest of the
job.

## The setup action

`dVoo/reqmd/.github/actions/setup` downloads the three release binaries,
verifies each one's SHA-256 against its own line in the release's single
`SHA256SUMS.txt`, moves them into one per-version directory under `RUNNER_TEMP`,
and appends that directory to `GITHUB_PATH`. Nothing is installed globally and
no archive is unpacked; the assets are single-file binaries.

`reqmd-code` and `reqmd-import` are installed beside `reqmd` because they are
one pipeline — `reqmd-code` extracts a bundle and `reqmd-import` renders it —
and a caller installing them separately would repeat the URL, the asset naming
and the checksum rules in a second place. All three ship in the same release,
so installing them together costs one `SHA256SUMS.txt` download rather than
three.

| Input | Type | Default | Meaning |
| --- | --- | --- | --- |
| `version` | string | `''` | Release tag to install, e.g. `v0.5-alpha`. Empty falls back to the ref you pinned the action to. |
| `repo` | string | `dVoo/reqmd` | `owner/repo` hosting the release assets. Point it at your fork only if the fork publishes the same asset names and checksums. |

| Output | Meaning |
| --- | --- |
| `version` | The tag that was actually installed. |
| `bin-dir` | The directory holding the three binaries (its Windows form on Windows, matching what was appended to `PATH`). |

```yaml
- id: reqmd
  uses: dVoo/reqmd/.github/actions/setup@v0.5-alpha
  with:
    # Redundant while the action is pinned by tag, required when it is pinned by
    # SHA or branch (or reached through a local ./ path): then no tag can be
    # inferred and the action refuses to guess.
    version: v0.5-alpha

- run: reqmd check spec/ --strict

- name: Record what ran
  env:
    REQMD_VERSION: ${{ steps.reqmd.outputs.version }}
    REQMD_BIN: ${{ steps.reqmd.outputs.bin-dir }}
  run: echo "checked with reqmd ${REQMD_VERSION} (${REQMD_BIN})"
```

The binaries are on `PATH` for every later step, so `bin-dir` is only needed by
a step that has to name one of them as a path — a tool config, a checksum
record, a build that embeds the version it was checked with.

A second call for the same version in the same job finds all three binaries in
place and only re-publishes the `PATH` entry, so chaining the
[code-proxies action](#the-code-proxies-action) after setup costs no second
download.

### Pin it, then say which version

The action can only infer a release tag when you reference it by tag: a local
`./.github/actions/setup` call has no ref at all, and a commit pin has no tag.
So the two rules are:

- Pin by tag (`@v0.5-alpha`) when you want the install version to follow the
  pin. That is the shortest path and it keeps the workflow honest about what it
  tested against.
- Pin by commit SHA when you want the strongest supply-chain pin, and then pass
  `version:` explicitly. Without it the action fails with a message naming the
  ref it received rather than silently installing the wrong binary.

Nothing in the chain silently installs "latest": an empty or non-tag version is
a hard error.

### Supported runners

Each tool is published for three target triples, so nine assets come from one
tag:

| Runner | Runner OS / arch | Assets |
| --- | --- | --- |
| `ubuntu-*` | linux / amd64 | `reqmd-linux-amd64`, `reqmd-code-linux-amd64`, `reqmd-import-linux-amd64` |
| `windows-*` | windows / amd64 | `reqmd-windows-amd64.exe`, `reqmd-code-windows-amd64.exe`, `reqmd-import-windows-amd64.exe` |
| `macos-15` and later, `macos-latest` (Apple Silicon) | darwin / arm64 | `reqmd-darwin-arm64`, `reqmd-code-darwin-arm64`, `reqmd-import-darwin-arm64` |

There is no `darwin/amd64` asset and no `linux/arm64` asset. On any other
combination the action fails and prints the fallback:

```yaml
- uses: actions/setup-go@v5
  with:
    go-version-file: go.mod
- run: go install github.com/dVoo/reqmd/cmd/reqmd@v0.5-alpha
```

Building from source also works when you want a commit that has no tagged
release yet; it builds all three binaries, and `go install` covers each module
(`./cmd/reqmd`, `./reqmd-code/cmd/reqmd-code`, `./reqmd-import/cmd/reqmd-import`).

## The code-proxies action

`dVoo/reqmd/.github/actions/code-proxies` generates the code-proxy requirement
documents: it runs `reqmd-code` over the source root into a bundle file under
`RUNNER_TEMP`, then renders that bundle with `reqmd-import -o <out>`. Run it
before `reqmd check` in the same job and the check sees a code layer of one
requirement per extracted symbol, with nothing to commit.

The two tools run as two steps over a file, never as
`reqmd-code … | reqmd-import -o <dir>`: under `pipefail` a bundle the renderer
rejects makes the reader exit while the writer dies of `SIGPIPE`, so the step
reports `reqmd-code`'s exit `141` and the message blames the tool that was
working. A file keeps each tool's own status — `1` for a bundle the renderer
rejects, `2` for an unreadable or unwritable destination — and leaves the bundle
on disk for inspection.

| Input | Type | Default | Meaning |
| --- | --- | --- | --- |
| `out` | string | *required* | Directory the generated documents are written to, inside the spec tree you check, e.g. `spec/03-software/code-proxies`. |
| `src` | string | `.` | Source root to extract symbols from. `.` covers every module of a multi-module repository; a narrower path silently drops packages. |
| `id-prefix` | string | `CODE-` | Prefix of every generated requirement ID (`--id-prefix`). |
| `lang` | string | `''` | One language — `c`, `cpp`, `go`, `python` or `rust`. Empty extracts every registered language. |
| `link-tests` | string | `'true'` | Link a unit test to the symbol its name refers to (`--link-tests`), by name convention only; an explicit `reqmd:trace` directive in the source wins. |
| `heuristic-traces` | string | `'false'` | Also mine bare requirement IDs from source comments (`--heuristic-traces`). Off by default: a comment naming a requirement that no longer exists becomes a broken-reference finding, and `--strict` fails on a warning. |
| `version` | string | `''` | Release tag to install. Derived from the action's own ref when empty. |
| `repo` | string | `dVoo/reqmd` | `owner/repo` hosting the release assets, forwarded to the setup action. |

| Output | Meaning |
| --- | --- |
| `out` | The directory the documents were written to. |
| `version` | The release tag the action installed. |

`out` is required and has no default: it has to be a directory inside the tree
`reqmd check` reads, and every consumer names its spec root differently, so a
guessed path would write proxies where the check that follows never looks.

```yaml
jobs:
  requirements:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          persist-credentials: false

      - uses: dVoo/reqmd/.github/actions/code-proxies@v0.5-alpha
        with:
          out: spec/03-software/code-proxies

      # After the generator: a check that runs first reads the tree without the
      # generated layer.
      - run: reqmd check spec/ --strict
```

The action installs through the setup action, so a job that already ran setup
pays only the `PATH` entry rather than a second download, and it leaves
`reqmd`, `reqmd-code` and `reqmd-import` on `PATH` for the steps after it.

Generating is what makes committing the layer optional. This repository still
commits `spec/03-software/code-proxies/` — run `reqmd stats spec/03-software/code-proxies/`
for the current count, a few thousand derived requirements — and its own
pipeline checks that committed copy; the action is a building block a consumer
can adopt, and no reusable workflow calls it yet. That is also its limit: a
reusable workflow owns its own checkout and runs `reqmd check` as its first
tool, so a tree that is generated at run time has to come from a job you write
yourself, as above. A tree that exists only in that job's working directory is
in neither ref that `baseline diff` extracts, so [the diff workflow](#diffyml--the-baseline-diff)
compares only what the tree holds in git.

## The reusable workflows

All three are `on: workflow_call` and run on `ubuntu-latest`. They own their
checkout (so a caller cannot forget `fetch-depth`), and they resolve their own
release tag from `job.workflow_ref`, which means `version:` is optional when you
pin them by tag and required when you pin by SHA or branch.

### `check.yml` — the validation gate

What it does: depth-1 checkout, install, `reqmd check <dir> --json`, a step
summary that is written even when the check failed, an optional JSON artifact,
and a final step that exits with reqmd's own code (0, 1, or 2).

| Input | Type | Default | Meaning |
| --- | --- | --- | --- |
| `version` | string | `''` | Release tag to install. Derived from the caller's tag when empty. |
| `dir` | string | `.` | Requirement tree to validate. |
| `strict` | boolean | `false` | Fail on WARNING-level findings (`--strict`). This is the gate. |
| `filter` | string | `''` | expr-lang expression limiting which requirements are checked. |
| `relaxed-filter` | boolean | `false` | Warn instead of error on filter attributes no schema declares. |
| `ignore` | string | `''` | Check codes dropped before the exit code is computed. Comma or whitespace separated. |
| `results` | string | `''` | CTRF files and/or manual-results directories (`--results`). Newline or comma separated; paths may contain spaces. Resolved inside the workflow's own checkout. |
| `schema-dir` | string | `''` | Vendored schema directories indexed by `$id`. Newline or comma separated. |
| `upload-report` | boolean | `false` | Upload the raw JSON report as an artifact. |
| `artifact-name` | string | `reqmd-check-json` | Artifact name; change it when one run checks several trees. |

| Output | Meaning |
| --- | --- |
| `exit-code` | reqmd's process exit code (0 valid, 1 validation error, 2 parse error). |
| `total`, `valid`, `invalid` | Requirement counts from `summary`. |
| `warnings` | WARNING-level findings. |
| `parse-errors` | Files that could not be read or parsed. |

```yaml
name: Requirements
on: [pull_request]

permissions:
  contents: read

jobs:
  check:
    uses: dVoo/reqmd/.github/workflows/check.yml@v0.5-alpha
    with:
      dir: spec
      strict: true
      # A known-benign code, silenced at the source rather than by loosening --strict.
      ignore: unbound-result

  announce:
    needs: check
    runs-on: ubuntu-latest
    steps:
      # `if: always()` is what makes the outputs available after a failed gate.
      - if: ${{ always() }}
        env:
          EXIT_CODE: ${{ needs.check.outputs.exit-code }}
          TOTAL: ${{ needs.check.outputs.total }}
          VALID: ${{ needs.check.outputs.valid }}
        run: echo "reqmd exit ${EXIT_CODE} (${VALID}/${TOTAL} valid)"
```

Two limits worth knowing before you build on the outputs:

- Outputs are written before the job fails, so a consumer needs
  `if: always()`. Do not put the reusable call behind `strategy.matrix` if you
  depend on outputs from a failing run: GitHub drops outputs from failed matrix
  executions (the build of the matrix leg still fails correctly).
- `exit-code: 1` is not always "your requirements are wrong". An unusable
  `schema-dir`, an unreadable directory, or a tree with no `schema.yaml` also
  exits 1 because nothing was validated. The step log carries the message.
- There is no hook for caller steps. The checkout is the workflow's own, so
  `results: ci-artifacts/tests.ctrf.json` only resolves there: a CTRF file
  committed to the repository works, an artifact uploaded by an earlier job does
  not. That is the case for the [PR report action](#the-pr-report-action), which
  runs in your job and sees your worktree.

### `diff.yml` — the baseline diff

What it does: full-history checkout with tags, install, `git rev-parse --verify`
on the base ref, `reqmd baseline diff <dir> <base> <head> --json`, a step
summary with the counts and the changed requirements, and an optional JSON
artifact. It fails fast when the base ref is missing, with a message saying so.

| Input | Type | Default | Meaning |
| --- | --- | --- | --- |
| `version` | string | `''` | Release tag to install. |
| `dir` | string | `.` | Git repository root whose spec tree is compared. |
| `base-ref` | string | `''` | Older ref (tag, full SHA, or any ref in the clone). Empty uses the pull request base commit. |
| `head-ref` | string | `HEAD` | Newer ref. `HEAD` is the PR merge commit on `pull_request`. |
| `filter` | string | `''` | Filter applied to both snapshots before diffing. |
| `relaxed-filter` | boolean | `false` | Warn instead of error on unknown filter attributes. |
| `schema-dir` | string | `''` | Vendored schema directories. |
| `upload-json` | boolean | `false` | Upload the raw diff JSON as an artifact. |
| `artifact-name` | string | `reqmd-diff-json` | Artifact name. |

| Output | Meaning |
| --- | --- |
| `added`, `removed`, `modified` | Requirements added, removed, modified between the two refs. |
| `unchanged` | Requirements identical between the two refs. |

```yaml
name: Spec changes
on: [pull_request]

permissions:
  contents: read

jobs:
  diff:
    uses: dVoo/reqmd/.github/workflows/diff.yml@v0.5-alpha
    with:
      dir: .
      # Left out on purpose: the default is the pull request base commit. On a
      # push trigger there is no such commit, so the same call needs
      # `base-ref: v0.4-alpha` (the previous release) and fails with a clear
      # message without it.
      filter: '"Premium" in variant'
      upload-json: true
```

`base-ref` is deliberately empty by default rather than an expression: a
reusable-workflow input default is a literal, so the PR base commit is read from
the event inside the step. That is also why a `push`-triggered call without
`base-ref` fails with a clear message instead of diffing against nothing.

### `pages.yml` — publish the HTML export

What it does: a `build` job (checkout, install, `actions/configure-pages`,
`reqmd export html <dir> -o <output>`, upload the Pages artifact) and a `deploy`
job (`actions/deploy-pages`, `environment: github-pages`). The export is
self-contained: CSS, JS, favicon, and the shared `search-index.js` are inlined or
written beside the pages, so the published site needs no server and no site
generator. Its only external URL is the optional Mermaid runtime on pages that
contain a diagram.

| Input | Type | Default | Meaning |
| --- | --- | --- | --- |
| `version` | string | `''` | Release tag to install. |
| `dir` | string | `spec` | Requirement tree to export. |
| `output` | string | `_site` | Directory written and uploaded as the Pages artifact. Created if missing. |
| `filter` | string | `''` | Export only matching requirements. |
| `artifact-name` | string | `github-pages` | Pages artifact name. Change it when one repository publishes several sites. |

| Output | Meaning |
| --- | --- |
| `page-url` | URL of the deployed site. |

```yaml
name: Docs

on:
  push:
    branches: [main]
  workflow_dispatch:

permissions:
  contents: read

jobs:
  pages:
    uses: dVoo/reqmd/.github/workflows/pages.yml@v0.5-alpha
    # The caller grants everything the called workflow's jobs declare; a callee
    # can never use more than this.
    permissions:
      contents: read
      pages: write
      id-token: write
    with:
      dir: spec
      output: _site

  # Print the URL without depending on the deploy result.
  link:
    needs: pages
    runs-on: ubuntu-latest
    steps:
      - if: ${{ always() }}
        run: echo "published ${{ needs.pages.outputs.page-url }}"
```

Prerequisites and limits:

- Pages must already be enabled with Source = "GitHub Actions". The build job
  holds `pages: read` only (enough for `configure-pages` on private
  repositories), so it cannot switch Pages on for you.
- The deploy job is skipped on `pull_request` events: a same-repo PR run gets a
  write token, and publishing a PR's tree over your live site is never wanted.
- The deploy concurrency group is `pages-<artifact-name>`, not `pages`. Do not
  add `concurrency: group: pages` to your own workflow as well: GitHub cancels
  the run with a deadlock between the two groups. In-flight deploys are never
  cancelled (`cancel-in-progress: false`).

## The PR report action

`dVoo/reqmd/.github/actions/pr-report` runs `reqmd check` and (best effort)
`reqmd baseline diff` against a checkout you own, writes a Markdown report to
the job summary, and maintains one sticky pull-request comment per
`dir` + `filter` pair.

It does **not** run `actions/checkout`. Configure it with `fetch-depth: 0` so the
base commit exists locally; without that the action tries one shallow fetch, and
if that fails too it puts a note in the report and keeps the check verdict.

| Input | Type | Default | Meaning |
| --- | --- | --- | --- |
| `dir` | string | `.` | Spec tree to check and diff. |
| `version` | string | `''` | Release tag. Resolved from the action's own ref when empty. |
| `repo` | string | `dVoo/reqmd` | Release asset source. |
| `base-ref` | string | PR base SHA | Older ref for the diff. Empty on non-PR events, so the diff is skipped with a note. |
| `head-ref` | string | `HEAD` | Newer ref. |
| `strict` | string | `'false'` | `'true'` adds `--strict`. |
| `filter` | string | `''` | Filter for both commands. |
| `relaxed-filter` | string | `'false'` | `'true'` adds `--relaxed-filter`. |
| `ignore` | string | `''` | Codes to drop. Comma or whitespace separated. |
| `results` | string | `''` | CTRF / manual-results paths. Newline or comma separated. |
| `schema-dir` | string | `''` | Vendored schema directories. Newline or comma separated. |
| `comment-mode` | string | `always` | `always`, `on-change`, `on-failure`, or `never`. |
| `max-entries` | string | `'50'` | Rows shown per section; overflow folds into a `<details>` block. |
| `token` | string | job token | Token used to list and post comments. |

Outputs: `exit-code`, `comment-id`, `version`, `total`, `valid`, `invalid`,
`warnings`, `parse-errors`, `added`, `removed`, `modified`, `unchanged`.

The action's final step exits with the captured `reqmd check` code, so the job
status reflects the spec, never the commenter.

### What the comment contains

- A verdict heading (`passed`, `failed`, or `failed (parse error)`) with the
  counts, including the `(strict)` marker when strictness decided the outcome.
- A status alert under the heading — red `[!CAUTION]` for a failed check, amber
  `[!WARNING]` for a pass with warnings, and nothing at all on a clean pass —
  carrying the counts line: total, valid, invalid, and only the non-zero parse
  error, warning and verdict tallies (`verdicts: 12 pass · 1 fail`, present only
  when `--results` produced verdict rows). Zero counters are never printed, and
  the heading stays above the alert so an email or plain-text renderer still
  shows the verdict.
- The change line: `+added ~modified -removed unchanged` between the two refs,
  with the same zero suppression, and `no requirement changes (N unchanged)`
  only when nothing at all changed.
- **Findings**: grouped by level and check code, every ERROR before the
  WARNINGs, the message hoisted to the group header when all of its items share
  it and repeated per item when they differ. Each item links to the requirement's
  heading (`…/blob/<sha>/<file>#L<n>`, the head commit for an added or modified
  requirement and the base commit for a removed one) and falls back to a code
  span when the report carries no file. INFO rows are omitted, except the verdict
  tally above. `max-entries` bounds finding *items* across the groups. A group of
  outdated `version-pin` findings adds a one-line next step — `reqmd repin <dir>`
  — and never suggests it for a predated pin, which `repin` refuses to rewrite.
- **Requirement changes**: a table of added, removed, and modified requirements;
  modified rows list the attribute deltas (`variant[1]: "Base" -> "Premium"`,
  `title`, and so on), and a prose rewrite is named by the field that moved and
  its line counts — `body` (+3/-1), `rationale` (+0/-2) — instead of falling back
  to the title. Unchanged requirements are never listed.
- **Description changes**: one block per requirement whose body or rationale
  moved, headed by **`ID`** (`docPath`), then _Body:_ / _Rationale:_ and the line
  diff in a fenced block. The renderer's own cap applies first (40 rendered
  lines, both ends kept, the rest counted as omitted); the block then shows at
  most 25 lines of 500 characters each and names what it dropped, so a shortened
  diff never reads as the whole one. Every line is collapsed to a single line
  before it is fenced, and the fence is one backtick longer than the longest run
  the diff contains, so prose can never close its own block.
- **Schema changes**: one bullet per distinct change, deduplicated across the
  documents a shared base schema fans out to. An array value (`enum`, `type`)
  reports its set delta (`added "tbd"`) instead of a truncated pair, a change
  over more than one document says so (`(4 docs)`) and folds the paths into a
  `<details>` block past three, and a `via <origin>` note appears when the JSON
  names the schema file that declares the property. Values are code spans, so a
  schema value can never become a live mention.
- **Duplicate requirement IDs**, when present.
- A footer with the reqmd version, directory, filter, short commit, and a link
  to the workflow run, plus a hidden marker.

The same body is always written to the job step summary, so the report survives
even when commenting is impossible. Comments are capped at 60,000 characters:
`max-entries` bounds the rows per section and the renderer narrows that width
itself before it drops a section. The description section is dropped first — its
blocks are the longest by far — and the other sections only disappear when even
one row of each cannot fit, so a huge diff still shows rows. A prose-only pull
request is a change: the report counts modified requirements, so
`comment-mode: on-change` publishes it.

### Comment modes and the sticky update

| Mode | Behaviour |
| --- | --- |
| `always` (default) | Post or update on every run. |
| `on-change` | Post only when there is no comment yet and either the check failed or the diff shows changes; update an existing comment only when the rendered report changed. |
| `on-failure` | Post when the check fails, and still update an existing comment once a later push makes it pass. |
| `never` | Step summary only. |

The sticky comment is found by the hidden marker in its footer, not by its
author, so it keeps working with a PAT or app token and updating uses
`PATCH /repos/{owner}/{repo}/issues/comments/{id}`. A comment is reused only
when its body ends with that marker on its own line, so a PATCH can never
overwrite an unrelated comment that merely quotes the marker.

The marker is the literal

```text
<!-- reqmd:pr-report:<scope> -->
```

where `<scope>` is the first 16 hex characters of the SHA-256 of `dir`, a NUL
byte, and `filter` (the inputs as given, before any defaulting). Two workflows,
or two product variants, therefore maintain independent comments on the same
pull request, and changing `dir` or `filter` starts a new comment instead of
adopting the old one. `on-change` and `on-failure` update a stale comment when a
fix or a revert lands, so a PR does not keep a red report after the failure is
gone.

### Pull requests from forks

A PR from a fork gets a read-only token. GitHub downgrades every write scope the
caller declared, and the action detects the fork (`head.repo.id != base.repo.id`),
emits a warning annotation, skips the REST calls, and writes the full report to
the job step summary instead.

That is deliberate, not a gap: the alternative, commenting from a workflow that
runs untrusted PR content, needs a write token on a PR that may have edited
`.github/` in the same push. If you must have a comment on fork PRs, split it in
two, as the [fork-safe section](#fork-prs-a-report-without-write-access)
shows. `pull_request_target` is never the answer.

## Composing your own workflow

### Tests, then the gate, then a browsable export

Your test suite already produced CTRF; fold it in and keep a known-benign code
quiet instead of relaxing `--strict`.

```yaml
name: Requirements
on:
  pull_request:
  push:
    branches: [main]

permissions:
  contents: read

jobs:
  report:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      # Same-repo PRs get a real comment; on forks GitHub downgrades this to
      # read-only and the report lands in the job summary.
      pull-requests: write
    steps:
      - uses: actions/checkout@v4
        with:
          # pr-report diffs against the PR base commit, so the base commit has
          # to be in the clone.
          fetch-depth: 0
          persist-credentials: false

      - name: Run tests (writes CTRF)
        run: ./scripts/test.sh --ctrf ci-artifacts/tests.ctrf.json

      - name: Check, diff, comment
        uses: dVoo/reqmd/.github/actions/pr-report@v0.5-alpha
        with:
          dir: spec
          strict: true
          results: ci-artifacts/tests.ctrf.json
          ignore: unbound-result
          comment-mode: on-change

      # pr-report installed reqmd onto PATH, so plain commands work from here on.
      - name: Export the browsable report
        env:
          RESULTS: ci-artifacts/tests.ctrf.json
        run: |
          set -euo pipefail
          reqmd export html spec --results "$RESULTS" -o _site

      - uses: actions/upload-artifact@v4
        with:
          name: reqmd-html
          path: _site
```

### A variant matrix with one filter per leg

Each leg is its own reusable-workflow call, so each needs its own
`artifact-name`: `actions/upload-artifact@v4` rejects a duplicate name within
one run.

```yaml
name: Variants
on: [pull_request]

permissions:
  contents: read

jobs:
  check:
    name: Check ${{ matrix.name }}
    strategy:
      fail-fast: false
      matrix:
        include:
          - name: premium
            tree: spec/premium
            filter: '"Premium" in variant'
          - name: base
            tree: spec/base
            filter: '"Base" in variant'
    uses: dVoo/reqmd/.github/workflows/check.yml@v0.5-alpha
    with:
      dir: ${{ matrix.tree }}
      filter: ${{ matrix.filter }}
      strict: true
      upload-report: true
      artifact-name: reqmd-check-${{ matrix.name }}
```

`--disjoint-check` is not a `check.yml` input, so a matrix leg cannot pass it.
Declare the attribute in the tree instead, once, under `x-reqmd` in
`schema.yaml` (as [Step 14](/quickstart/14-variant-management/) shows) — the
reusable workflow picks it up — or run the check from your own job through the
setup action. The filter keeps each leg inside one variant; the disjointness
check is what catches the mistake the filter would hide.

### A release job that diffs against the previous tag and attaches the bundle

```yaml
name: Release requirements
on:
  push:
    tags: ['v*']

permissions:
  contents: read

jobs:
  bundle:
    name: Diff against the previous release
    runs-on: ubuntu-latest
    # `gh release upload` writes; the diff itself only reads.
    permissions:
      contents: write
    steps:
      - uses: actions/checkout@v4
        with:
          # baseline diff needs the previous tag and the history between them.
          fetch-depth: 0
          fetch-tags: true
          persist-credentials: false

      - uses: dVoo/reqmd/.github/actions/setup@v0.5-alpha

      - name: Diff, export, keep both
        env:
          CURRENT: ${{ github.ref_name }}
        run: |
          set -euo pipefail
          # The commit before this tag is the baseline. A failure here is a real
          # failure: nothing to compare against means nothing to publish.
          previous=$(git describe --tags --abbrev=0 "${CURRENT}^")
          echo "diffing ${previous} -> ${CURRENT}"
          reqmd baseline diff . "$previous" "$CURRENT" --json > reqmd-diff.json
          reqmd export html spec -o _site

      - name: Attach the diff to the release
        env:
          GH_TOKEN: ${{ github.token }}
          TAG: ${{ github.ref_name }}
        run: |
          set -euo pipefail
          # The release must already exist: either your release job created it
          # earlier in this run (use `needs:`), or create it here.
          gh release upload "$TAG" reqmd-diff.json --clobber

      - uses: actions/upload-artifact@v4
        with:
          name: reqmd-html-${{ github.ref_name }}
          path: _site
```

### Fork PRs: a report without write access

`workflow_run` is the only fork-safe way to comment when the pipeline runs
tools over untrusted PR content: the `pull_request` run holds no write scope,
and the follow-up run never touches the PR's code. Two rules make it safe:

- Never check out `github.event.workflow_run.head_sha`, and never execute
  anything from a downloaded artifact. A fork PR can edit the workflow that
  produces the artifact, including the PR number it claims.
- Resolve the pull request from the API, not from the artifact, and match the
  head SHA.

```yaml
# Producer: runs on the untrusted PR, read-only, no secrets.
name: requirements-report
on: pull_request

permissions:
  contents: read

jobs:
  report:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          persist-credentials: false
      - uses: dVoo/reqmd/.github/actions/setup@v0.5-alpha
      # `|| true`: the artifact must upload even when the check failed; the
      # report carries its own exit_code for the consumer.
      - run: reqmd check spec --json > report.json || true
      - uses: actions/upload-artifact@v4
        with:
          name: reqmd-report
          path: report.json
```

```yaml
# Consumer: the only writer, and it runs no PR code.
name: requirements-comment
on:
  workflow_run:
    workflows: [requirements-report]
    types: [completed]

permissions:
  actions: read
  pull-requests: write

jobs:
  comment:
    if: ${{ github.event.workflow_run.event == 'pull_request' }}
    runs-on: ubuntu-latest
    steps:
      # run-id names the producing run explicitly; download-artifact must not
      # guess.
      - uses: actions/download-artifact@v4
        with:
          name: reqmd-report
          run-id: ${{ github.event.workflow_run.id }}
          path: report

      - name: Resolve the pull request and comment
        env:
          GH_TOKEN: ${{ github.token }}
          HEAD_OWNER: ${{ github.event.workflow_run.head_repository.owner.login }}
          HEAD_BRANCH: ${{ github.event.workflow_run.head_branch }}
          HEAD_SHA: ${{ github.event.workflow_run.head_sha }}
          RUN_ID: ${{ github.event.workflow_run.id }}
        run: |
          set -euo pipefail

          # Cross-repository forks report `pull_requests: []`, so ask the API and
          # match the head SHA: a stale fork branch could otherwise name another
          # PR.
          pr=$(curl --silent --show-error --location \
                 -H "Authorization: Bearer ${GH_TOKEN}" \
                 -H "Accept: application/vnd.github+json" \
                 "${GITHUB_API_URL}/repos/${GITHUB_REPOSITORY}/pulls?state=open&head=${HEAD_OWNER}:${HEAD_BRANCH}&per_page=100" \
               | jq -r --arg sha "${HEAD_SHA}" '.[] | select(.head.sha == $sha) | .number' | head -n 1)
          case "$pr" in
            ''|*[!0-9]*)
              echo "::error::could not resolve the pull request for ${HEAD_SHA}"
              exit 1
              ;;
          esac

          # Post a fixed body that points at the run: the artifact is untrusted
          # input, so it is summarized, never rendered verbatim.
          printf 'reqmd findings: see the [producing run](%s/%s/actions/runs/%s).\n' \
            "${GITHUB_SERVER_URL}" "${GITHUB_REPOSITORY}" "${RUN_ID}" > body.md
          jq -Rs '{body: .}' body.md > payload.json
          curl --silent --show-error --location --fail \
            -H "Authorization: Bearer ${GH_TOKEN}" \
            -H "Accept: application/vnd.github+json" \
            -X POST --data-binary @payload.json \
            "${GITHUB_API_URL}/repos/${GITHUB_REPOSITORY}/issues/${pr}/comments"
```

Sanitize before you post: markdown from a PR can carry HTML, hidden markers, or
`@` mentions. `pr-report` does that for you (it collapses newlines, escapes
`<`/`>` and `|`, and inserts a zero-width space after `@`); a hand-written
commenter needs the same discipline.

## Operating notes

### Permissions

A called workflow cannot use more than the calling job grants. `check.yml` and
`diff.yml` declare `contents: read` only, so a caller needs nothing beyond the
default; `pages.yml` needs `contents: read`, `pages: write`, and
`id-token: write` on the calling job.

Commenting is an action, not a workflow, for a specific reason: a reusable
workflow that declares `pull-requests: write` or `issues: write` is rejected at
startup on fork pull requests, before the first step, even when every use is
guarded by `if:`. A composite action runs inside the caller's job with the
caller's token, so GitHub's normal fork downgrade applies (write becomes read)
instead of a startup failure. A caller that combines `check.yml`/`diff.yml` with
`pr-report` may therefore declare `pull-requests: write` safely.

### Pinning

| Pin | `version:` | Notes |
| --- | --- | --- |
| Tag, e.g. `@v0.5-alpha` | optional | The reusable workflow reads the tag from `job.workflow_ref`; the action reads it from `github.action_ref`. |
| Commit SHA | required | A SHA is not a tag, so both fail fast with a message rather than guessing. |
| Branch (`@main`) | unsupported | Not a release; the release check rejects it. |

Inside this repository, the workflows and actions reach the setup action with
GitHub's self-repository syntax `$/` (for example `uses: $/.github/actions/setup`),
which resolves this repository at the exact running commit: no `@ref` and no
checkout. It requires GitHub.com and runner v2.336.0 or newer. On GHES the
reusable workflows are therefore not usable as published: call the composite
actions from your own job instead ([setup](#the-setup-action), then `reqmd
check`, then [pr-report](#the-pr-report-action) for the comment), or vendor a
workflow and replace its `$/` reference with
`dVoo/reqmd/.github/actions/setup@v0.5-alpha`.

### Fetch depth

- `check.yml` owns a depth-1 checkout: validation needs no history.
- `diff.yml` owns a `fetch-depth: 0` checkout with tags: `baseline diff` shells
  out to `git rev-parse --verify` and `git archive`, so the refs must exist
  locally.
- `pr-report` uses your checkout. Set `fetch-depth: 0`; if the base commit is
  missing it attempts one shallow fetch with the token, and otherwise degrades
  to a note.

### Exit codes

| Code | Meaning | Job should |
| --- | --- | --- |
| 0 | Every requirement and trace link is valid | pass |
| 1 | Validation errors (or any WARNING under `--strict`). Also: the run could not validate anything (bad `--schema-dir`, unreadable tree, no `schema.yaml`) | fail, and read the message |
| 2 | A parse error: broken YAML block, unclosed frontmatter, a `schema.yaml` that does not compile | fail, and read the report |

A parse error is still a report: the output is emitted and the process exits 2.
The shipped workflows propagate the real code (`exit 2`, not a generic `exit 1`)
so a rerun tells you which kind of failure it was.

### Reading the JSON

`check --json` puts the active filter in `summary.filter`, and
`document_findings[]` carries `.source` (not `.file`) and no `.id`; only
`parse_errors[]` has a `.file`. `baseline diff --json` lists every requirement
inside `documents[].requirements[]`, including
`category: "unchanged"`, so filter before rendering.

```sh
set -euo pipefail
# A usage error (missing dir, bad --filter, bad --schema-dir) writes nothing to
# stdout, so guard every jq call instead of letting it fail on an empty file.
if [ -s report.json ] && jq empty report.json 2>/dev/null; then
  jq -r '"\(.summary.valid)/\(.summary.total) valid, \(.summary.invalid) invalid, \(.summary.warnings) warnings" + (if .summary.filter then " (filter: \(.summary.filter))" else "" end)' report.json
else
  echo "reqmd produced no report; see the step log" >&2
fi

if [ -s reqmd-diff.json ] && jq empty reqmd-diff.json 2>/dev/null; then
  jq -r '.documents[] | .requirements[] | select(.category != "unchanged")
         | "\(.category) \(.id) (\(.docPath))"' reqmd-diff.json
fi
```

`attrChanges[].oldVal` and `newVal` are arbitrary JSON (string, number, array,
object, `null`), so stringify with `if type == "string" then . else tojson end`
before truncating.

### Troubleshooting

| Symptom | Cause and fix |
| --- | --- |
| `curl: (22) ... 404` during setup | The tag has no release, or no asset for this runner or for one of the three tools (`darwin/amd64` and `linux/arm64` are not published, nor is a tool the release forgot to build). Pin a real tag and use a supported runner, or build from source. |
| `SHA256SUMS.txt for vX has no entry for ...` or `checksum mismatch` | The asset and the checksum list disagree, usually a truncated download or a fork release missing one of the three binaries. The action refuses to install unverified; rerun, or fix the release. |
| `no version to install` / `cannot determine which reqmd release to install` | You pinned by SHA, by a branch, or called through `./`. Pass `version: vX.Y` to the action, or `with.version: vX.Y` to the reusable workflow. |
| `tag "<ref>" not found: exit status 128` | The ref is not in the clone. `diff.yml` fetches full history and tags, so it usually means the ref name is wrong, or your own checkout has depth 1 (add `fetch-depth: 0`). |
| `<dir> does not exist in the tree at "<ref>"` | The spec directory (or the `dir` input) is not in that snapshot, for example a tree added after the tag you diff against. |
| The gate is green with warnings | WARNINGs are informational until you pass `--strict` / `strict: true`. |
| No comment on a fork PR | Expected: read-only token. Read the job summary, or use the two-workflow pattern above. |
| `Resource not accessible by integration` | The calling job lacks `pull-requests: write`. |
| `jq: error (at report.json:0)` | reqmd wrote no report (missing dir, bad `--filter`). Guard with `[ -s report.json ] && jq empty report.json`. |
| A matrix leg's outputs are empty even though the leg ran | GitHub drops outputs from failed matrix executions, so `needs.<job>.outputs` is only reliable on a passing leg. Read the counts from the uploaded report artifact instead. |
| Job red only at "Apply verdict" | That step re-exits with reqmd's own code; the failure is above it. |

## What's next

- The full flag reference, example output, and `schema.yaml` options: [Cheat sheet](/cheat-sheet/).
- CTRF, manual review documents, and how verdicts roll up: [Step 11](/quickstart/11-verification-results-ctrf/) and [Step 12](/quickstart/12-review-documentation/).
- Comparing two releases by hand: [Step 9](/quickstart/09-baseline-diff/).
