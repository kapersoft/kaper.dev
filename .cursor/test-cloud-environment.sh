#!/usr/bin/env bash
set -euo pipefail

if [[ -d "$HOME/.cargo/bin" ]]; then
  export PATH="$HOME/.cargo/bin:$PATH"
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

pass() {
  echo "cloud-env-test: ok $*"
}

fail() {
  echo "cloud-env-test: FAIL $*" >&2
  exit 1
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || fail "missing command: $1"
}

echo "cloud-env-test: validating Cursor Cloud image prerequisites"

require_command rustc
require_command cargo
require_command rustfmt
require_command cargo-clippy
require_command git
require_command sudo
require_command jq
require_command bash

[[ -d /etc/ssh/sshd_config.d ]] || fail "missing /etc/ssh/sshd_config.d (install openssh-server)"
[[ -d /etc/sudoers.d ]] || fail "missing /etc/sudoers.d (install sudo)"

jq empty .cursor/environment.json || fail "invalid .cursor/environment.json"
[[ -f .cursor/Dockerfile ]] || fail "missing .cursor/Dockerfile"
[[ -x .cursor/hooks/rust-quality.sh ]] || fail "rust-quality hook is not executable"

pass "image prerequisites"

echo "cloud-env-test: running cloud agent install"

bash .cursor/cloud-agent-install.sh

[[ -f .env ]] || fail ".env was not created"
cargo run -- route:list >/dev/null || fail "route:list is not runnable"

pass "application install"

echo "cloud-env-test: running rust-quality hook smoke test"

hook_input=$(
  jq -n \
    --arg file_path "src/http/handlers/profile.rs" \
    --arg workspace_root "$ROOT" \
    '{file_path: $file_path, workspace_roots: [$workspace_root]}'
)

echo "$hook_input" | bash .cursor/hooks/rust-quality.sh

pass "rust-quality hook"

echo "cloud-env-test: running formatting, lint, and test suite"

cargo fmt --check
cargo clippy --all-targets -- -D warnings
cargo test

pass "all cloud environment checks passed"
