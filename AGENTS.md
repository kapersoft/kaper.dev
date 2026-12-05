# Laravel for Go Application (kaper.dev)

This is a single-page, stateless personal profile site built with [Laravel for Go](https://laravel.com/go) (`go.laravel.com`).

## Project Layout

- `main.go` — Application entry point calling `laravel.Run(bootstrap.Options())`.
- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, edge cache middleware, stateless web middleware configuration, embedded views, and services.
- `routes/web.go` — HTTP route definitions (`GET /` → `profile.Show` and `404` fallback).
- `handlers/profile/` — Profile handler (`profile.go`) and typed profile content (`data.go`).
- `services/services.go` — Edge cache configuration read from `EDGE_CACHE_MAX_AGE` / `EDGE_CACHE_S_MAXAGE` and exposed via `services.From(ctx)`.
- `resources/` — Embedded Go `html/template` views (`resources/views/profile.html` and `resources/views/partials/link-icon.html`).
- `public/` — Static assets served automatically by Laravel (`favicon.ico`, `robots.txt`, `images/headshot.jpg`).
- `tests/` — Feature tests (`tests/feature/`) using `tests.New(t)` from `tests/tests.go`.

## Commands

- Run tests: `go test -race -count=1 ./...`
- Run app commands: `laravel <command>` (e.g. `laravel route:list`), or `go run . <command>`
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Build binary: `go build -o app .`

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns.
- Write expressive, direct, idiomatic Go. Keep handlers lean and avoid speculative abstractions. Use comments sparingly—only for a non-obvious *why*.
- Keep tests straightforward and focused on observable HTTP behavior using `tests.New(t)`.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, and Go style.
- `testing-laravel-go-apps` — Writing HTTP feature tests with `laraveltest`.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from `docs/upgrade.md`.

## Cursor Cloud specific instructions

This is a single-page, **stateless** Laravel for Go personal profile site (kaper.dev). The only meaningful route is `GET /` (`handlers/profile.Show` → `resources/views/profile.html`), plus the built-in `/up` health endpoint and static files under `public/`. Profile content (name, roles, links, headshot) lives in `handlers/profile/data.go`; the page is fully server-rendered with Go `html/template` and inline CSS.

### Runtime notes

- **No Node.js / npm / Vite.** All styling is inline in `resources/views/profile.html`; there is no asset build step.
- **No database, Redis, or queue worker at runtime.** Cookie encryption, session, and CSRF middleware are intentionally removed in `bootstrap/app.go` so responses set no `Set-Cookie` and are edge-cacheable.
- Views are embedded into the compiled binary via `resources/resources.go` (`//go:embed views`) and reloaded from disk automatically when `APP_DEBUG=true`.

### Running the app

```bash
SERVER_HOST=0.0.0.0 SERVER_PORT=8000 go run .
```

`GET /` renders the profile page and returns edge cache headers (`Cache-Control: public, max-age=..., s-maxage=...` + `ETag`); these are asserted by `tests/feature/profile_test.go`.

### Lint, analysis, and tests

| Command | Purpose |
|---|---|
| `gofmt -l .` | Formatting check |
| `go vet ./...` | Static analysis |
| `go test -race -count=1 ./...` | Feature tests |
| `go build -o app .` | Production binary build |
