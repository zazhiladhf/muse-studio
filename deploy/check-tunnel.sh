#!/bin/bash
# Cek ke mana Cloudflare Tunnel mengarah.
# Tunnel pakai token, jadi ingress dikonfigurasi di dashboard Cloudflare,
# bukan di config file lokal. Cara cek: lihat request yang masuk ke app.

echo "=== App logs (request yang masuk) ==="
docker logs muse-studio 2>&1 | grep -E '"(GET|POST)' | tail -10

echo ""
echo "=== Caddy logs ==="
docker logs muse-caddy 2>&1 | grep -E 'serving|request' | tail -5

echo ""
echo "=== Tunnel config ==="
cat /etc/cloudflared/token 2>/dev/null | head -c 50 && echo "...(token)" || echo "no token file"

echo ""
echo "=== Test both ports from VPS ==="
for p in 8443 8080; do
  printf "port %s: " "$p"
  curl -sk -m 5 -u zazhil:muse2026 "http://localhost:${p}/api/health" 2>&1 | head -1
  echo ""
done
