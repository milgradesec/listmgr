# Repository Guidelines

## Project Structure & Module Organization

- `cmd/listmgr/` contains the CLI entry point and argument parsing.
- `internal/listmgr/` contains source loading, downloads, domain parsing, and output.
- `internal/listmgr/testdata/` contains deterministic fixtures.
- `.github/workflows/` contains Go CI and CodeQL.

## Build, Test, and Development Commands

Use the Go version in `go.mod`.

```sh
go build -o bin/listmgr ./cmd/listmgr
go vet ./...
go test ./...
go test -coverprofile=coverage.out ./...
```

On Windows, build `bin/listmgr.exe`. Put local binaries under `bin/`.

## Coding Style & Naming Conventions

Run `gofmt` on changed Go files. Keep packages and APIs internal to the CLI unless a caller needs them. Use the standard library where it fits. Send CLI diagnostics to stderr.

## Testing Guidelines

Place tests beside their code in `*_test.go` files and name them `Test<Behavior>`. Keep deterministic fixtures in `testdata/` and use local HTTP servers for download and CLI tests. Use table-driven tests for specific cases and Rapid for properties over generated inputs. Keep Rapid imports in test files so the binary builds without it.

## Commit & Pull Request Guidelines

Use concise imperative commit subjects. Explain user-visible changes in the body when needed. PRs describe their intent, list validation performed, link the relevant issue when applicable, and include CLI output when it clarifies a behavior change.
