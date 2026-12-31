#!/bin/bash
# Pull image dari GHCR dan jalankan.
#
# Kenapa pull, bukan build?
# - VPS ARM lambat ke Docker Hub + proxy.golang.org (TLS timeout sering)
# - Build Go pertama kali = 15+ menit download deps
# - GitHub Actions (x86, 7GB RAM) build 10x lebih cepat
# - Image di GHCR = deterministik, bisa di-pull kapan saja

set -e
cd ~/muse-studio

echo "=== Login to GHCR ==="
# Pakai GITHUB_TOKEN dari Actions, atau PAT
if [ -n "$GHCR_TOKEN" ]; then
  echo "$GHCR_TOKEN" | docker login ghcr.io -u zazhiladhf --password-stdin
else
  echo "  GHCR_TOKEN not set — trying anonymous"
fi

echo ""
echo "=== Pulling image ==="
IMAGE="ghcr.io/zazhiladhf/muse-studio:master"
if docker pull "$IMAGE" 2>&1 | tail -3; then
  echo "  pulled: $IMAGE"
else
  echo "  pull failed"
  exit 1
fi

echo ""
echo "=== Updating docker-compose to use pulled image ==="
# Replace build: . with image: ghcr.io/...
sed -i "s|    build: \.$|    image: $IMAGE|" docker-compose.yml
grep -A1 "image:" docker-compose.yml | head -2

echo ""
echo "=== Starting ==="
docker compose up -d --force-recreate 2>&1 | tail -8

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
echo "index:   $(curl -sk -u zazhil:muse2026 http://localhost:8443/ | head -3)"

echo ""
echo "=== DONE ==="
