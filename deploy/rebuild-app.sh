#!/bin/bash
# Rebuild app dengan static file serving + SPA fallback.
# Kenapa rebuild di VPS? GitHub Actions pakai image lama (sebelum fix ini).

set -e
cd ~/muse-studio

echo "=== Syncing latest code ==="
git fetch origin 2>&1 | tail -1
git reset --hard origin/master 2>&1 | tail -1
git log --oneline -1

echo ""
echo "=== Memory ==="
free -m | grep -E 'Mem|Swap'

echo ""
echo "=== Building app only (layer cached) ==="
docker compose build app 2>&1 | tail -30

echo ""
echo "=== Restarting ==="
docker compose up -d --force-recreate 2>&1 | tail -8

echo ""
echo "=== Waiting ==="
sleep 5

echo ""
echo "=== TESTS ==="
echo "health:   $(curl -s http://localhost:8080/api/health)"
echo "index:"
curl -sk -u zazhil:muse2026 http://localhost:8443/ | head -6
echo ""
echo "accounts: $(curl -sk -u zazhil:muse2026 http://localhost:8443/api/accounts)"
echo "spa:      $(curl -sk -u zazhil:muse2026 http://localhost:8443/accounts | head -2)"
