#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CONFIG_PATH="${1:-${CONFIG_PATH:-}}"

cd "$ROOT"

echo "==> go test ./..."
go test ./...

if [[ -z "$CONFIG_PATH" ]]; then
  echo "==> skipped runtime config checks; pass a real config path or set CONFIG_PATH"
  exit 0
fi

if [[ ! -f "$CONFIG_PATH" ]]; then
  echo "config file not found: $CONFIG_PATH" >&2
  exit 1
fi

echo "==> go run ./cmd/server -config \"$CONFIG_PATH\" -check-config"
go run ./cmd/server -config "$CONFIG_PATH" -check-config

echo "==> go run ./cmd/server -config \"$CONFIG_PATH\" -production-check"
go run ./cmd/server -config "$CONFIG_PATH" -production-check
