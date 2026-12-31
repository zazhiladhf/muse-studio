#!/bin/bash
# Fix basic auth hash yang kepotong oleh shell expansion.
#
# Masalah: bcrypt hash berisi `$2a$14$...` — saat di-echo tanpa single quote,
# bash mengira $2a, $14, dst adalah variable dan expand ke string kosong.
# Hasilnya: hash pendek -> "hashedSecret too short".
#
# Fix: generate hash pakai single quote, tulis ke file dengan quoted heredoc.

set -e
cd ~/muse-studio

echo "=== Generating bcrypt hash (single-quoted) ==="
HASH=$(docker run --rm caddy:2-alpine caddy hash-password --plaintext 'muse2026' 2>/dev/null | tr -d '\r\n')
echo "  hash: $HASH"
echo "  len:  ${#HASH}"

if [ ${#HASH} -lt 50 ]; then
  echo "  WARN: hash still short — check quoting"
fi

echo ""
echo "=== Writing .env (quoted heredoc, no expansion) ==="
# 'EOF' dengan quote = no expansion, $ tetap literal
cat > .env << 'ENVEOF'
QUOTA_POLL_INTERVAL=5m
ENVEOF

# Append dengan printf supaya $ tidak di-expand
ENC=$(grep '^MUSE_ENCRYPTION_KEY=' .env 2>/dev/null | cut -d= -f2 || true)
if [ -z "$ENC" ]; then
  ENC=$(openssl rand -hex 32)
  echo "  generated new encryption key"
fi

printf 'MUSE_ENCRYPTION_KEY=%s\n' "$ENC" >> .env
printf 'BASIC_AUTH_HASH=%s\n' "$HASH" >> .env

echo ""
echo "=== .env contents ==="
cat .env

echo ""
echo "=== Restarting ==="
docker compose up -d --force-recreate 2>&1 | tail -8

echo ""
echo "=== Waiting ==="
sleep 5

echo ""
echo "=== TEST ==="
echo "backend: $(curl -s http://localhost:8080/api/health)"
echo "caddy:   $(curl -sk -u zazhil:muse2026 http://localhost:8443/api/health)"
echo ""
echo "index:   $(curl -sk -u zazhil:muse2026 http://localhost:8443/ | head -3)"
