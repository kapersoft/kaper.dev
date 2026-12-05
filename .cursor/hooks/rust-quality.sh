#!/usr/bin/env bash
set -euo pipefail

if [[ -d "$HOME/.cargo/bin" ]]; then
  export PATH="$HOME/.cargo/bin:$PATH"
fi

input=$(cat)

file_path=$(echo "$input" | jq -r '.file_path // empty')
workspace_root=$(echo "$input" | jq -r '.workspace_roots[0] // empty')

if [[ -z "$file_path" ]]; then
  exit 0
fi

if [[ "$file_path" != *.rs ]]; then
  exit 0
fi

if [[ -n "$workspace_root" ]]; then
  cd "$workspace_root"
fi

if [[ ! -f "$file_path" ]]; then
  echo "rust-quality: file not found: $file_path" >&2
  exit 0
fi

if ! command -v cargo >/dev/null 2>&1; then
  echo "rust-quality: cargo not found on PATH" >&2
  exit 0
fi

failed=0

run_tool() {
  local label=$1
  shift

  echo "rust-quality: running $label on $file_path" >&2

  if ! "$@"; then
    echo "rust-quality: $label failed for $file_path" >&2
    failed=1
  fi
}

run_tool rustfmt cargo fmt -- "$file_path"
run_tool clippy cargo clippy --all-targets -- -D warnings

exit "$failed"
