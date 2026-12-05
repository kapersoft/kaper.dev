#!/usr/bin/env bash
set -euo pipefail

go mod download

if [[ ! -f .env ]]; then
  cp .env.example .env
fi
