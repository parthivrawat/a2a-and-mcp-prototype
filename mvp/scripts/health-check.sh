#!/usr/bin/env bash
# Health check script: hits /health and /ready endpoints
set -e
BASE_URL="${1:-http://localhost:8080}"

echo "Checking $BASE_URL/health ..."
if curl -sf "$BASE_URL/health" > /dev/null; then
  echo "  /health OK"
else
  echo "  /health FAIL"
  exit 1
fi

echo "Checking $BASE_URL/ready ..."
if curl -sf "$BASE_URL/ready" > /dev/null; then
  echo "  /ready OK"
else
  echo "  /ready FAIL"
  exit 1
fi

echo "All health checks passed."
