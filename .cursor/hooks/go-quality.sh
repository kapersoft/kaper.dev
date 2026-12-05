#!/usr/bin/env bash
set -euo pipefail

input=$(cat)

file_path=$(echo "$input" | jq -r '.file_path // empty')
workspace_root=$(echo "$input" | jq -r '.workspace_roots[0] // empty')

if [[ -z "$file_path" ]]; then
  exit 0
fi

if [[ "$file_path" != *.go ]]; then
  exit 0
fi

if [[ -n "$workspace_root" ]]; then
  cd "$workspace_root"
fi

if [[ ! -f "$file_path" ]]; then
  echo "go-quality: file not found: $file_path" >&2
  exit 0
fi

if ! command -v go >/dev/null 2>&1 || ! command -v gofmt >/dev/null 2>&1; then
  echo "go-quality: Go toolchain missing" >&2
  exit 0
fi

failed=0

run_tool() {
  local label=$1
  shift

  echo "go-quality: running $label" >&2

  if ! "$@"; then
    echo "go-quality: $label failed" >&2
    failed=1
  fi
}

run_tool gofmt gofmt -w "$file_path"
run_tool "go vet" go vet ./...

exit "$failed"
