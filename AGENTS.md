# Laravel for Rust Application

This is a single-page, **stateless** Laravel for Rust personal profile site ([kaper.dev](https://kaper.dev)). The only application route is `GET /` (`src/http/handlers/profile.rs` → `resources/views/profile.html`), plus the `/up` health endpoint. Profile content (name, bio, links, headshot) lives in `src/config/profile.rs`; the page is fully server-rendered with MiniJinja and inline CSS.

## Project Layout

- `src/app.rs` — Application configuration (`Application::configure()`), routing, and stateless edge-caching middleware.
- `src/routes/web.rs` — Web routes (`GET /`).
- `src/http/handlers/profile.rs` — Profile page handler.
- `src/config/profile.rs` — Typed profile content (`PROFILE`).
- `src/config/edge.rs` — Edge caching configuration (`EDGE_CACHE_MAX_AGE`, `EDGE_CACHE_S_MAXAGE`, `EDGE_CACHE_ETAG`).
- `src/testing.rs` — Test application bootstrap (`create()` / `configure()`).
- `resources/views/` — MiniJinja HTML templates (`profile.html`, `partials/link-icon.html`).
- `public/` — Static assets served directly (`images/headshot.jpg`, `favicon.ico`, `robots.txt`).
- `tests/` — Feature tests (`#[laravel::test]`).

## Conventions

- Check sibling files before adding new code and match the application's existing patterns.
- Write expressive, direct, idiomatic Rust. Favor clear domain names, short cohesive functions, and shallow structure over unnecessary abstractions.
- Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior using `#[laravel::test]` and `laravel::testing::prelude::*`.
- Format all Rust changes with `cargo fmt` and verify `cargo clippy --all-targets -- -D warnings` passes with zero warnings.
- Only create documentation files if explicitly requested by the user.

## Cursor Cloud specific instructions

### Runtime notes

- **No Node.js / npm / Vite.** All styling is inline in `resources/views/profile.html`; there is no asset build step.
- **No database, Redis, or queue worker at runtime.** Session, cookie encryption, and CSRF middleware (`EncryptCookies`, `StartSession`, `PreventRequestForgery`) are intentionally removed from the `web` middleware group in `src/app.rs` so responses are edge-cacheable without setting `Set-Cookie`.
- `laravel-rust` is configured with `default-features = false, features = ["minijinja"]` in `Cargo.toml`.

### Running the app

```bash
SERVER_HOST=0.0.0.0 SERVER_PORT=8000 cargo run
```

`GET /` renders the profile page and returns edge cache headers (`Cache-Control: public, max-age, s-maxage` + `ETag`) with `304 Not Modified` support for `If-None-Match`; these are asserted by `tests/profile.rs`.

### Lint, format, and tests

| Command | Purpose |
|---|---|
| `cargo fmt --check` | Code formatting |
| `cargo clippy --all-targets -- -D warnings` | Static analysis / lints |
| `cargo test` | Integration and feature tests |
| `cargo run -- route:list` | Inspect registered routes |
