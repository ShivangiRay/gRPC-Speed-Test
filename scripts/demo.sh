#!/usr/bin/env bash
set -euo pipefail

echo "[demo] Building images..."
docker compose build

echo "[demo] Starting Go gRPC server..."
docker compose up -d server-go

echo "[demo] Running Python client..."
docker compose run --rm client-python || true

echo "[demo] Running Node client..."
docker compose run --rm client-node || true

echo "[demo] Running Java client..."
docker compose run --rm client-java || true

echo "[demo] Shutting down..."
docker compose down

echo "[demo] Done."


