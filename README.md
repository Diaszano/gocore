# gocore

[![CI](https://github.com/Diaszano/gocore/actions/workflows/ci.yml/badge.svg)](https://github.com/Diaszano/gocore/actions/workflows/ci.yml)
![Coverage](https://img.shields.io/badge/coverage-100.0%25-brightgreen)
[![Go Reference](https://pkg.go.dev/badge/github.com/Diaszano/gocore.svg)](https://pkg.go.dev/github.com/Diaszano/gocore)
[![Go version](https://img.shields.io/github/go-mod/go-version/Diaszano/gocore)](./go.mod)
[![Release](https://img.shields.io/github/v/release/Diaszano/gocore)](https://github.com/Diaszano/gocore/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](./LICENSE)

Reusable Go code, written once and imported wherever it is needed. Each subject
lives in its own package.

## Packages

| Package | What it does |
|---|---|
| [`envx`](./envx) | Reads environment variables into typed values and structs. |
| [`errorsx`](./errorsx) | Records where an error started, compatible with `errors.Is` and `errors.AsType`. |
| [`keyedmap`](./keyedmap) | Map whose key identity comes from a function, for keys that are not comparable or only partly significant. |
| [`logx`](./logx) | JSON `slog` loggers with context attributes, error stacks and extra destinations. |
| [`mapsx`](./mapsx) | Filters, transforms and safely inverts maps. |
| [`ptr`](./ptr) | Reads optional values held in pointers. |
| [`semanticversion`](./semanticversion) | Parses, formats and compares [Semantic Versioning 2.0.0](https://semver.org) versions. |
| [`set`](./set) | Set with union, intersection, difference and subset checks. |
| [`slicesx`](./slicesx) | Filters, maps, groups and deduplicates slices. |
| [`telemetry`](./telemetry) | OpenTelemetry traces, metrics and logs over OTLP, with trace IDs for the logs. |
| [`gocore`](./gocore) | Exposes the current version of this module. |

Guides with examples for each package are in [`docs/`](./docs/README.md).

## Installation

Requires Go 1.27 or later.

```bash
go get github.com/Diaszano/gocore
```

## Quick start

```go
package main

import (
	"fmt"
	"log"

	"github.com/Diaszano/gocore/semanticversion"
)

func main() {
	current := semanticversion.MustNew("1.2.3")

	next, err := semanticversion.New("1.3.0-rc.1")
	if err != nil {
		log.Fatal(err)
	}

	if next.Compare(current) > 0 {
		fmt.Println("update available:", next) // update available: 1.3.0-rc.1
	}
}
```

Use `New` for external input and `MustNew`, which panics on error, only for
versions fixed in the code. More examples are in
[`example_test.go`](./semanticversion/example_test.go), and the full API is
available through `go doc -all ./semanticversion`.

## Development

Tools and tasks are managed by [mise](https://mise.jdx.dev).

```bash
mise install       # install Go and the linters
mise run hooks     # install the git hooks, once per clone
mise run fmt       # format the code
mise run test      # race tests of the changed packages
mise run coverage  # every test, coverage.html; fails below 80%
mise run hygiene   # file and secret checks
mise run vuln      # known vulnerabilities
mise run lint      # go vet, go mod tidy, vxc, actionlint and shellcheck
mise run ci        # everything CI runs
```

### Adding a package

1. Create a directory named after the subject, such as `semanticversion/`.
2. Document the package and every exported identifier, in English.
3. Add tests, plus `Example` functions for the main use cases.
4. List it in the [Packages](#packages) table.

## Releases

Commits follow [Conventional Commits](https://www.conventionalcommits.org).
[semantic-release](https://semantic-release.gitbook.io) uses them to choose the
next version, update `CHANGELOG.md` and `gocore/version.go`, and publish the
GitHub release.

## License

[MIT](./LICENSE)
