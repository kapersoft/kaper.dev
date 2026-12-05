---
name: writing-laravel-go-apps
description: Builds and refactors Laravel for Go application code using the installed framework's Markdown documentation, resource-oriented handlers, and idiomatic Laravel for Go patterns. Use when adding features, routes, handlers, models, migrations, validation, jobs, mail, events, scheduling, or any backend application code.
---

# Writing Laravel for Go Applications

## 1. Consult the Installed Framework Docs

The `go.laravel.com` module bundles the complete Markdown documentation for the exact version this application depends on. Always check the relevant guide before using or changing a framework API—never guess from Laravel PHP or other Go frameworks.

Locate the docs directory for this project:

```sh
.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh
```

Start with `<docs>/documentation.md` for the full table of contents, or open the guide you need directly:

| Topic | Guide |
| --- | --- |
| App layout, config, services, context | `structure.md`, `configuration.md`, `services.md`, `context.md` |
| Routing, handlers, middleware, requests, responses | `routing.md`, `handlers.md`, `middleware.md`, `requests.md`, `responses.md`, `urls.md` |
| Validation & errors | `validation.md`, `errors.md` |
| Models, relationships, factories, queries, migrations | `models.md`, `model-relationships.md`, `factories.md`, `queries.md`, `migrations.md`, `pagination.md` |
| Auth, authorization, verification, passwords | `authentication.md`, `authorization.md`, `verification.md`, `passwords.md` |
| Queues, events, mail, notifications, scheduling, workflows | `queues.md`, `events.md`, `mail.md`, `notifications.md`, `scheduling.md`, `workflows.md` |
| Cache, session, storage, HTTP client, rate limiting | `cache.md`, `session.md`, `filesystem.md`, `http-client.md`, `rate-limiting.md` |
| Inertia, views, head metadata, Vite | `inertia.md`, `views.md`, `head.md`, `vite.md` |
| Time, strings, console commands | `time.md`, `strings.md`, `console.md` |
| Testing | `testing.md` |

## 2. Code Philosophy & File Organization

Write idiomatic Go guided by Laravel's emphasis on clarity and developer ergonomics:

- Before writing code, check sibling files (nearby handlers, tests) and follow the application's established patterns rather than introducing a second way to do the same job.
- Name types with domain nouns, operations with verbs, and predicates with `Is`, `Has`, `Can`, or `Should`.
- Put high-level operations first, followed by unexported helpers so files read top-down. Keep code in its owning domain and avoid catch-all `helpers`, `common`, or `utils` packages.
- Prefer direct concrete types and visible control flow over speculative abstractions.
- Use comments sparingly—only for a non-obvious *why*, never to narrate what a block does.
- Always read the current time via `date.Now(ctx)` (not `time.Now()`) so tests can control time with `client.Travel(...)`.
- Wire routes, middleware, views, and services explicitly in `bootstrap/app.go` and `services/services.go`.
