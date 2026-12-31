#!/bin/bash
# Fix: Caddy serve static dari container app (bukan dari caddy sendiri).
# Caddy container tidak punya /app/web/dist — file ada di app container.

set -e
cd ~/muse-studio

echo "=== Updating Caddyfile ==="
cat > deploy/Caddyfile << 'CADDYEOF'
{
	admin off
}

:8443 {
	encode gzip

	# WebSocket upgrade
	@ws {
		header Upgrade websocket
	}
	handle @ws {
		reverse_proxy /api/ws app:8080
	}

	# Static React build — proxy ke app, tambah cache header
	handle /assets/* {
		reverse_proxy app:8080
		header Cache-Control "public, max-age=31536000, immutable"
	}

	# API + SPA fallback — semuanya ke app
	handle {
		reverse_proxy app:8080
	}
}
CADDYEOF

echo "  written"
echo ""
cat deploy/Caddyfile

echo ""
echo "=== Restarting caddy ==="
docker compose restart caddy 2>&1 | tail -3

echo ""
echo "=== Waiting ==="
sleep 4

echo ""
echo "=== TESTS ==="
echo "health:  $(curl -sk -u zazhil:muse2026 http://localhost:8443/api/health)"
echo ""
echo "index:"
curl -sk -u zazhil:muse2026 http://localhost:8443/ | head -8
echo ""
echo "accounts: $(curl -sk -u zazhil:muse2026 http://localhost:8443/api/accounts)"
echo "summary:  $(curl -sk -u zazhil:muse2026 http://localhost:8443/api/accounts/quota-summary)"
