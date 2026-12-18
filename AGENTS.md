# Agent notes

Personal CLI for read-only Google Calendar access.

## Layout

- `cmd/cli`: process entry only. Signals, XDG, wire deps, dispatch `gcal`.
- `internal/gcal`: command parsing, calendar logic, and Google OAuth.
- `internal/xdg`: token path and private directory setup.
- No `pkg/`, no `internal/shared`.

## Files

- Package names: short, lowercase (`gcal`, `xdg`).
- Go files: lowercase, no underscores (`command.go`, `calendar.go`).
- Fixtures: `testdata/`.
- Tests: same package, `_test.go`.

## CLI

- No flag frameworks. Hand-parse `args`.
- `cmd/cli` constructs deps. `gcal.App` runs commands.
- Usage errors: `fmt.Errorf("usage: cli gcal ...")`.
- Inject I/O (`Stdin`/`Stdout`/`Stderr`) and collaborators on `App`. Do not read/write `os.Stdout` from library packages except `cmd/cli`.

## Style

- `go fmt`. No aliases. Stdlib import group, then one group for module + third party.
- Small consumer interfaces (`EventSource`).
- Sparse comments.
- No logger, DI container, or assertion library.

## Errors

- Return errors. `main` prints `cli: <err>` to stderr and exits 1.
- Wrap with `fmt.Errorf("verb noun: %w", err)` at package boundaries.
- User-facing messages: `fmt.Errorf`, not `errors.New`.
- Sentinels only when callers need `errors.Is`. No custom error types.

## OAuth token

- `$XDG_DATA_HOME/cli/google/oauth-token.json`. Unset or relative `$XDG_DATA_HOME` is an error.
- Token directory `0700`, OAuth token `0600`.

## Tests

- Std `testing`. Helpers: `t.Helper()`, `t.Cleanup()`, `t.TempDir()`.
- Assert with `t.Fatal` / `t.Fatalf`.
- Table tests: anonymous struct + `t.Run`.
- HTTP: `httptest`. Output: `bytes.Buffer`. Fakes for small interfaces.

## Verify

```
go test ./...
go build ./cmd/cli
```
