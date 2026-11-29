---
title: "Step 0 — Installation"
description: "Install reqmd in 30 seconds from a prebuilt binary or a source build, then verify the install against the bundled dogfooded spec (~2k requirements)."
weight: -1
---

Two ways to get reqmd on your machine. Pick one.

## Option 1 — Prebuilt binary (easiest)

Download a release from [GitHub Releases](https://github.com/dVoo/reqmd/releases). Extract the archive and put `reqmd` on your `$PATH`.

## Option 2 — Build from source

Requires Go 1.27 or newer.

```sh
git clone https://github.com/dVoo/reqmd
cd reqmd
go build -o reqmd ./cmd/reqmd
./reqmd --help
```

Works on every platform Go supports — Linux, macOS, Windows, \*BSD.

To install into `$(go env GOPATH)/bin` instead of building in place:

```sh
go install ./cmd/reqmd
# or, from a tagged release:
go install github.com/dVoo/reqmd/cmd/reqmd@latest
```

## Prerequisites

- **Go 1.27 or newer** — required for the source build.

That's it. `reqmd` is pure Go: no Cgo toolchain, no build tags, no runtime
library to install.

## Verify the install

```sh
reqmd check spec/       # validate the bundled dogfooded spec (~2k requirements)
```

The last line should read:

```text
Summary: <N> total, <N> valid, 0 invalid, 0 parse errors
```

The warnings are expected — they come from the external ASPICE base practices in `spec/00-aspice/`, which have no upstream traces.

## What's next

Now write your first requirement — go to [Step 1](../01-get-started/).
