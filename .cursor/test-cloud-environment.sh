#!/usr/bin/env bash
set -euo pipefail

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

require_command go
require_command gofmt
require_command git
require_command sudo
require_command jq
require_command bash

go version | grep -q 'go1\.27' || fail "expected Go 1.27"

[[ -d /etc/ssh/sshd_config.d ]] || fail "missing /etc/ssh/sshd_config.d (install openssh-server)"
[[ -d /etc/sudoers.d ]] || fail "missing /etc/sudoers.d (install sudo)"

jq empty .cursor/environment.json || fail "invalid .cursor/environment.json"
[[ -f .cursor/Dockerfile ]] || fail "missing .cursor/Dockerfile"
[[ -x .cursor/hooks/go-quality.sh ]] || fail "go-quality hook is not executable"

pass "image prerequisites"

echo "cloud-env-test: running cloud agent install"

bash .cursor/cloud-agent-install.sh

[[ -f .env ]] || fail ".env was not created"

pass "application install"

echo "cloud-env-test: running go-quality hook smoke test"

hook_input=$(
  jq -n \
    --arg file_path "handlers/profile/profile.go" \
    --arg workspace_root "$ROOT" \
    '{file_path: $file_path, workspace_roots: [$workspace_root]}'
)

echo "$hook_input" | bash .cursor/hooks/go-quality.sh

pass "go-quality hook"

echo "cloud-env-test: running go test suite"

go test -race -count=1 ./...

pass "all cloud environment checks passed"
