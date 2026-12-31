#!/bin/bash
# Jalankan image yang sudah di-pull dari GHCR.
# Tidak build — cuma pull + up.

set -e
cd ~/muse-studio

echo "=== Disable local build (pakai image GHCR) ==="
if grep -q "^    build: \.$" docker-compose.yml; then
  sed -i 's/^    build: \.$/    # build: .  <- pakai image GHCR/' docker-compose.yml
  echo "  disabled"
else
  echo "  already disabled"
fi

echo ""
echo "=== Pull latest image ==="
docker pull ghcr.io/zazhiladhf/muse-studio:master 2>&1 | tail -3

echo ""
echo "=== Starting ==="
docker compose up -d 2>&1

echo ""
echo "=== Waiting for health ==="
for i in $(seq 1 40); do
  if curl -sf http://localhost:8080/api/health >/dev/null 2>&1; then
    echo "  healthy after ${i}s"
    break
  fi
  sleep 1
done

echo ""
echo "=== STATUS ==="
docker compose ps

echo ""
echo "=== TESTS ==="
echo "backend: $(curl -s http://localhost:8080/api/health)"
echo "caddy:   $(curl -sk -u zazhil:muse2026 https://localhost:8443/api/health 2>/dev/null || curl -sk -u zazhil:muse2026 http://localhost:8443/api/health 2>/dev/null || echo 'check manually')"

echo ""
echo "=== DATA ==="
docker compose exec -T app ls -la /data 2>&1 || echo "(no data dir yet)"

echo ""
echo "=== DONE ==="
