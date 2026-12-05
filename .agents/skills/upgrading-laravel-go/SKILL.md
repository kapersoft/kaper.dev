---
name: upgrading-laravel-go
description: Upgrades a Laravel for Go application to the latest (or a specified) go.laravel.com release, reads the new version's bundled upgrade guide, applies all applicable breaking-change migrations, and verifies the build and test suite. Use when asked to upgrade, update, or bump Laravel for Go / go.laravel.com.
---

# Upgrading Laravel for Go

Follow these steps in order whenever upgrading `go.laravel.com` in a Laravel for Go application.

## 1. Record the Current Version

```sh
go list -m -f '{{.Version}}{{if .Replace}} (replaced by {{.Replace.Path}}){{end}}' go.laravel.com
```

## 2. Upgrade `go.laravel.com`

```sh
go get go.laravel.com@latest
go mod tidy
```

## 3. Read the Installed Upgrade Guide

```sh
.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh
```

Read `<docs>/upgrade.md` in full after bumping `go.mod` and apply every applicable migration from oldest to newest.

## 4. Verify the Application

```sh
gofmt -w .
go vet ./...
go test -race -count=1 ./...
go run . route:list
```
