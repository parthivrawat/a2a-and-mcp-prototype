#!/usr/bin/env bash
# Create .env from env.docker.example if missing (for Docker deployment)
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$ROOT_DIR"

if [ ! -f .env ]; then
  cp env.docker.example .env
  echo "Created .env from env.docker.example"
else
  echo ".env already exists"
fi
