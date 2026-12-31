#!/bin/bash
cd ~/muse-studio

echo "=== Adding swap (RAM cuma 462MB free) ==="
if ! swapon --show | grep -q swapfile; then
  fallocate -l 2G /swapfile 2>/dev/null && \
  chmod 600 /swapfile && \
  mkswap /swapfile >/dev/null && \
  swapon /swapfile && \
  echo "  2GB swap added" || echo "  swap exists or failed"
else
  echo "  swapfile already active"
fi
free -m | grep -E 'Mem|Swap'

echo ""
echo "=== BUILDING (this takes 5-15 min on ARM) ==="
docker compose build --progress=plain 2>&1 | tail -60

echo ""
echo "=== STARTING ==="
docker compose up -d 2>&1

echo ""
echo "=== WAITING FOR HEALTH ==="
for i in $(seq 1 30); do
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
echo "backend:  $(curl -s http://localhost:8080/api/health)"
echo "caddy:    $(curl -sk -u zazhil:muse2026 https://localhost:8443/api/health 2>/dev/null || curl -sk -u zazhil:muse2026 http://localhost:8443/api/health)"
