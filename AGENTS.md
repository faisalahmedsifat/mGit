# Repository Guidelines

## Project Structure & Module Organization
`cmd/mgit/` contains the CLI entrypoint. `cli/` defines Cobra commands and user-facing command behavior. Core implementation lives under `internal/`, split by concern such as `repo/`, `agent/`, `merge/`, `meta/`, and `worktree/`. Integration tests live in `integration/` and exercise repository setup and agent workflows. Root files of interest are `Makefile`, `README.md`, `CONTRIBUTING.md`, and `go.mod`.

## Build, Test, and Development Commands
Use the `Makefile` as the default interface:

- `make build` builds the local binary at `./mgit`.
- `make install` installs the CLI to `./bin/mgit` by default.
- `make test` runs `go test -v ./...`.
- `make clean` removes the built binary and local test artifacts such as `agents/` and `.mgit/`.

For direct Go workflows, `go test ./...` and `go build ./cmd/mgit` are equivalent. Run commands from the repository root.

## Coding Style & Naming Conventions
Use standard Go formatting and import ordering; run `gofmt` on edited files before submitting changes. Tabs are the default indentation in Go source. Keep package names short and lowercase (`repo`, `merge`, `worktree`). Exported identifiers use `CamelCase`; unexported helpers use `camelCase`. Name files by feature or command, for example `cli/agent_init.go` or `internal/merge/resolver.go`.

## Testing Guidelines
Add or update tests with every behavior change. Integration tests use Go’s `testing` package with `stretchr/testify` helpers such as `assert` and `require`. Follow the existing `TestXxx` naming pattern and prefer `t.TempDir()` for filesystem-based cases. Run `make test` before opening a PR; when local Go cache permissions interfere, rerun with a writable cache, for example `GOCACHE=$(mktemp -d) go test ./...`.

## Commit & Pull Request Guidelines
Recent history uses conventional prefixes such as `feat:` and `docs:`. Keep commit subjects imperative and scoped, for example `feat: add structured merge fallback`. Pull requests should explain the user-visible change, note test coverage, and link any related issue. Include command output or CLI examples when behavior changes affect the user interface.
