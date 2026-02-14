#!/usr/bin/env bash
# Start MVP server (local binary or via Docker)
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$ROOT_DIR"

MODE="${1:-local}"

case "$MODE" in
  local)
    if [ ! -f bin/server ]; then
      echo "Building server..."
      go build -o bin/server ./cmd/server
    fi
    exec ./bin/server --config config.yaml
    ;;
  docker)
    ./scripts/setup-env.sh
    docker compose up -d
    echo "Server starting. Check: make health-check"
    ;;
  *)
    echo "Usage: $0 [local|docker]"
    exit 1
    ;;
esac
