#!/bin/bash
# Sync code dari GitHub ke VPS, lalu build lokal.
# Dipakai kalau GitHub Actions gagal dan kita ingin build di VPS.

set -e
cd ~/muse-studio

echo "=== Fetching latest ==="
git fetch origin 2>&1 | tail -2
git reset --hard origin/master 2>&1 | tail -2

echo ""
echo "=== Current commit ==="
git log --oneline -1

echo ""
echo "=== Memory ==="
free -m | grep -E 'Mem|Swap'

echo ""
echo "=== Building (ARM, 10-15 min) ==="
docker compose build --progress=plain 2>&1 | tail -50

echo ""
echo "=== Starting ==="
docker compose up -d 2>&1

echo ""
echo "=== Health check ==="
for i in $(seq 1 40); do
  if curl -sf http://localhost:8080/api/health >/dev/null 2>&1; then
    echo "  healthy after ${i}s"
    break
  fi
  sleep 1
done

echo ""
docker compose ps
echo ""
echo "backend: $(curl -s http://localhost:8080/api/health)"
