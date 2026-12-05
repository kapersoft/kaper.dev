#!/usr/bin/env bash
set -euo pipefail

if [[ -d "$HOME/.cargo/bin" ]]; then
  export PATH="$HOME/.cargo/bin:$PATH"
fi

if [[ ! -f .env ]]; then
  cp .env.example .env
fi

cargo build --all-targets
