#!/bin/bash
# Pull image dari GHCR dan jalankan.
# Dipakai setelah GitHub Actions build sukses.
#
# Kenapa pull, bukan build?
# - VPS cuma 1.8GB RAM, build Go + Node = OOM risk
# - GitHub Actions (x86, 7GB RAM) build 10x lebih cepat
# - Image yang sama = deterministik

set -e
cd "$(dirname "$0")/.."

echo "=== Current state ==="
docker compose ps 2>&1 || true
free -m | grep -E 'Mem|Swap'

echo ""
echo "=== Logging into GHCR ==="
# GITHUB_TOKEN dari Actions, tapi untuk manual pull pakai PAT
if [ -z "$GHCR_TOKEN" ]; then
  echo "  GHCR_TOKEN not set — trying anonymous pull"
  echo "  (works if package is public)"
else
  echo "$GHCR_TOKEN" | docker login ghcr.io -u zazhiladhf --password-stdin
fi

echo ""
echo "=== Pulling image ==="
IMAGE="ghcr.io/zazhiladhf/muse-studio:master"
if docker pull "$IMAGE" 2>&1; then
  echo "  pulled: $IMAGE"
else
  echo "  pull failed — package might be private"
  echo "  Set GHCR_TOKEN or make package public"
  exit 1
fi

echo ""
echo "=== Updating docker-compose to use pulled image ==="
# Comment out `build: .` so compose uses the pulled image
if grep -q "^    build: \.$" docker-compose.yml; then
  sed -i 's/^    build: \.$/    # build: .  <- disabled, using GHCR image/' docker-compose.yml
  echo "  build: . commented out"
fi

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
echo "caddy:   $(curl -sk -u zazhil:muse2026 https://localhost:8443/api/health 2>/dev/null || echo 'check manually')"

echo ""
echo "=== DONE ==="
echo "Access: https://192.168.8.119:8443 (user: zazhil, pass: muse2026)"
