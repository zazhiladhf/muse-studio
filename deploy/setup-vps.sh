#!/bin/bash
# Setup VPS: generate keys, write .env, build, run.
# Jalankan di VPS: bash ~/muse-studio/deploy/setup-vps.sh

set -e
cd "$(dirname "$0")/.."

echo "=== Generating encryption key ==="
ENC=$(openssl rand -hex 32)
echo "  key: ${ENC:0:16}..."

echo "=== Generating basic auth hash ==="
HASH=$(docker run --rm caddy:2-alpine caddy hash-password --plaintext 'muse2026' 2>&1 | tail -1)
echo "  hash: ${HASH:0:20}..."

echo "=== Writing .env ==="
cat > .env << EOF
MUSE_ENCRYPTION_KEY=$ENC
BASIC_AUTH_HASH=$HASH
QUOTA_POLL_INTERVAL=5m
EOF
cat .env

echo "=== Creating data dirs ==="
mkdir -p data/files data/backups

echo "=== Building image (linux/arm64) ==="
docker compose build

echo "=== Starting services ==="
docker compose up -d

echo "=== Waiting for health ==="
for i in $(seq 1 30); do
  if curl -sf http://localhost:8080/api/health > /dev/null 2>&1; then
    echo "  healthy after ${i}s"
    break
  fi
  sleep 1
done

echo "=== Status ==="
docker compose ps

echo "=== Test ==="
curl -s http://localhost:8080/api/health
echo ""
curl -sk -u zazhil:muse2026 http://localhost:8443/api/health
echo ""

echo "=== DONE ==="
echo "Access: https://192.168.8.119:8443 (user: zazhil, pass: muse2026)"
