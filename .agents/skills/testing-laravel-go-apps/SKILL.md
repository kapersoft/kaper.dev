---
name: testing-laravel-go-apps
description: Writes straightforward, high-signal tests for Laravel for Go applications using HTTP feature tests and laraveltest assertions. Use when adding or updating tests under tests/.
---

# Testing Laravel for Go Applications

Consult `<docs>/testing.md` (found via `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`) for exact assertion methods.

## Core Testing Philosophy

- Test your application, never the framework.
- Lead with straightforward HTTP feature tests under `tests/feature/` (`package feature_test`) using `tests.New(t)`.
- Use `laraveltest.Env(...)` for per-test environment overrides and `client.TravelTo(...)` / `client.Travel(...)` for time-dependent assertions.

## Running Tests

```sh
go test -race -count=1 ./...
go test ./tests/feature -run TestProfile
```
