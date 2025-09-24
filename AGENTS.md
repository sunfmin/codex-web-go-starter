# Repository Guidelines

## Project Structure & Module Organization
`main.go` is a thin entry point that boots the HTTP mux assembled in `internal/platform/server`. That package wires the QOR5 builder, layout, and shared assets, while individual screens live in `internal/modules/<name>/` (for instance `internal/modules/home` and `internal/modules/dashboard`). Keep domain logic and Plaid handlers inside their module subdirectories so newcomers can locate everything for a page in one place. Dependencies are tracked in `go.mod`/`go.sum`. Agent-facing documentation and runnable usage samples sit in `agents/`; review `agents/doc.go` and `agents/examples_test.go` before extending UI patterns. Colocate client code (Vue packs, Tailwind snippets) with the module that consumes it until we introduce a dedicated asset pipeline.

## Build, Test, and Development Commands
- `go run .` — boots the development server on `PORT` (defaults to `9010`).
- `go build -o bin/server .` — produces a release-ready binary; check artifacts into git only for reproducible drops.
- `GOCACHE=$(pwd)/.gocache go test ./...` — runs unit tests and validates the documentation examples in `agents/`.
- `go fmt ./... && go vet ./...` — format and lint before sending a PR.

## Coding Style & Naming Conventions
Rely on `gofmt` defaults: tabs for indentation, CamelCase exports, concise receiver names. Keep handlers focused and let HTMLGo builders (e.g., `Div`, `Text`, `Class`) encode the DOM. Group `web.EventFunc` handlers near the pages that trigger them, and leave short comments only when event flow is non-obvious.

## Testing Guidelines
Author table-driven tests beside the code under test (`*_test.go`). Use `httptest` to exercise page rendering and assert HTML fragments via `MarshalHTML`. Documentation examples in `agents/` must continue to compile. Always run `go test ./...` before committing.

## Commit & Pull Request Guidelines
Write imperative, present-tense commit subjects (`Add Plaid greeting action`). Summaries should mention config changes or migrations, plus any screenshots when UI changes matter. Reference issues, document follow-ups, and confirm the Tailwind CDN injection still meets your feature requirements.

## Agent Workflow Notes
Treat `agents/` as the source of truth for composing QOR5 with HTMLGo, and mirror new modules with fresh examples when patterns evolve. Before adopting new APIs or updating module wiring, run `go doc <package>` (for example, `go doc github.com/theplant/htmlgo.P` or `go doc github.com/qor5/web/v3.Builder`) to confirm signatures instead of assuming usage.
