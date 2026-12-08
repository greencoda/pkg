[![Go 1.26][goversion-badge]][goversion-url]
[![Build Status][actions-badge]][actions-url]
[![Go Coverage][gocoverage-badge]][gocoverage-url]
[![Go Report card][goreportcard-badge]][goreportcard-url]

# pkg

Shared Go helpers.

Module: `github.com/greencoda/pkg`

## Packages

- `constant/releaseStage`
- `instrumentation/logging` (with `logFormat`, `logLevel`): Zerolog and Fx logger setup
- `util/app`: app selector helpers
- `util/config`: config loading (built on `github.com/greencoda/confiq`)
- `util/gin` (with `dto`): Gin error handler and error-status mapping
- `util/zerolog`: fixed-level Zerolog logger
- `util/test/byteBuffer` (with `mock`): test helpers for byte buffers

## Development

### Prerequisites

- [Go](https://go.dev/) 1.26+ (see `go.mod`)
- [mise](https://mise.jdx.dev/): installs the pinned tool versions from `mise.toml`:
  - [golangci-lint](https://golangci-lint.run/) v2.15.0 (config: `.golangci.yaml`)
  - [fzf](https://github.com/junegunn/fzf) v0.74.5 (used by `just` with no arguments to pick a recipe)
- [just](https://just.systems/): task runner (see `justfile`)

```shell
mise install
```

### Commands

```shell
just         # pick a recipe interactively (fzf)
just deps    # go mod tidy && go mod vendor
just test    # go test ./... -cover
just lint    # golangci-lint run
```

[actions-badge]: https://github.com/greencoda/pkg/actions/workflows/main.yml/badge.svg
[actions-url]: https://github.com/greencoda/pkg/actions/workflows/main.yml
[goversion-badge]: https://img.shields.io/badge/Go-1.26-%2300ADD8?logo=go
[goversion-url]: https://golang.org/doc/go1.22
[goreportcard-badge]: https://goreportcard.com/badge/github.com/greencoda/pkg
[goreportcard-url]: https://goreportcard.com/report/github.com/greencoda/pkg
[gocoverage-badge]: https://github.com/greencoda/pkg/wiki/coverage.svg
[gocoverage-url]: https://raw.githack.com/wiki/greencoda/pkg/coverage.html