# AGENTS.md

Guidance for AI coding agents working in **greencoda/pkg**.

## What this is

A small shared Go library (module `github.com/greencoda/pkg`) containing helpers.
It is a library, not a service: there is no binary, no server,
and no migrations. Every package must be independently usable by consumers.

## How to operate

- **Understand before you change.** Read the surrounding code and follow existing patterns.
- **Prefer small, reversible, correct changes.** Don't add abstractions or flexibility without a real need.
- **Don't reformat or refactor unrelated code** in the same change.
- **Be honest about state.** Don't claim done until `just test` and `just lint` pass.

## Tooling

Tool versions are pinned in `mise.toml`; run `mise install` to get them. Don't install other versions.

- **Go** 1.26+ (per `go.mod`)
- **just**: task runner; all routine commands are recipes in `justfile`
- **golangci-lint** v2.15.0: linter, configured by `.golangci.yaml`
- **fzf**: used by `just` (no args) for interactive recipe selection; not needed by agents

## Build & test

```shell
just test          # go test ./... -cover
just test-cover    # test + HTML coverage report
just lint          # golangci-lint run
just deps          # go mod tidy && go mod vendor
```

Dependencies are vendored (`vendor/` is git-ignored, as in the upstream repo). After any change to
`go.mod` or `go.sum`, run `just deps`.

## Import grouping

Follow `.golangci.yaml` (gci): standard library → external packages → aliases → `github.com/greencoda/pkg` (local) → blank → dot.
