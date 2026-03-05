# Copilot / AI agent instructions for Travel Planner

This file explains the minimal, concrete knowledge an AI coding agent needs to be productive in this repository.

## Big picture
- Single Go web service implemented under `cmd/web` that exposes a tiny HTTP server.
- The service is intentionally minimal: `main.go` wires a `zerolog` logger, parses a single `-addr` flag, and starts the HTTP server.
- Routing is implemented with the standard library `http.ServeMux` in `routes.go`. Handlers are methods on the `application` struct (see `handlers.go`).

## Key files
- `cmd/web/main.go` — app entrypoint and logger setup.
- `cmd/web/routes.go` — builds and returns the `http.Handler` (mux). Add new route registrations here.
- `cmd/web/handlers.go` — HTTP handler implementations as methods on `application`.
- `go.mod` — module and dependency declarations (uses `github.com/rs/zerolog` for logging).

## Coding conventions & patterns (project-specific)
- Use an `application` struct to share dependencies (currently just `logger`). New shared resources (DB, clients) should be added as fields on `application` and initialized in `main.go`.
- Handlers are receiver methods on `*application`. Example signature:

  func (app *application) someHandler(w http.ResponseWriter, r *http.Request) { ... }

- Register routes only inside `routes.go` by calling `mux.HandleFunc(path, app.handler)` or `mux.Handle(path, handler)`.
- Logging: use the `app.logger` (zerolog) instance created in `main.go`. Prefer structured logs (e.g., `app.logger.Info().Str("key", val).Msg("message")`).
- Port/addr: the server reads `-addr` flag (default `:4000`). Keep that in mind for integration tests or dockerization.

## Build / run / debug
- Run locally (fast):

  go run ./cmd/web -addr :4000

- Build binary:

  go build -o bin/web ./cmd/web

- There are no tests in the tree; follow standard `go test ./...` if tests are added.

## When adding features
- Add route registrations to `cmd/web/routes.go`.
- Add handler methods to `cmd/web/handlers.go` (or factor to a new file under `cmd/web` if large).
- Add shared dependencies to `application` and initialize in `cmd/web/main.go`.
- Update `go.mod` via `go get` or `go mod tidy` when adding dependencies.

## Integration points & dependencies
- External deps are minimal; only `github.com/rs/zerolog` is required now (see `go.mod`).
- No database, message bus, or external APIs exist yet; if you add integrations, prefer explicit initialization in `main.go` and pass clients through the `application` struct.

## Examples from the codebase
- Health endpoint registration: `mux.HandleFunc("/health", app.health)` in `routes.go`.
- Health handler implementation: `func (app *application) health(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }` in `handlers.go`.
- Logger construction: `logger := zerolog.New(os.Stderr).With().Caller().Timestamp().Logger()` in `main.go`.

## What not to change without consent
- Do not replace the `application` dependency-passing pattern with a global unless there is strong justification.
- Keep routing centralized in `routes.go` for discoverability.

If anything is unclear or you'd like this shortened/expanded, tell me which sections to adjust.
