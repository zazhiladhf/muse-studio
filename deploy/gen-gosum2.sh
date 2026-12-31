#!/bin/bash
# Generate go.sum pakai image yang SUDAH ADA di VPS (jangan pull ulang).
# TLS handshake timeout sering terjadi — retry + pakai local image.

cd ~/muse-studio

echo "=== Local golang images ==="
docker images | grep golang || echo "none"

echo ""
echo "=== Generating go.sum (using local image) ==="

# Pakai image yang sudah ada — jangan pull
for i in 1 2 3; do
  if docker run --rm \
    -v "$(pwd)":/src \
    -w /src \
    --network host \
    golang:1.25-alpine \
    sh -c "go mod tidy && cat go.sum" > /tmp/go.sum 2>/tmp/gosum-err.log; then
    echo "  SUCCESS on attempt $i"
    break
  fi
  echo "  attempt $i failed, retrying..."
  sleep 10
done

if [ -s /tmp/go.sum ]; then
  cp /tmp/go.sum ./go.sum
  echo ""
  echo "=== go.sum: $(wc -l < go.sum) lines ==="
  echo "---BEGIN---"
  cat go.sum
  echo "---END---"
else
  echo "=== STILL FAILED ==="
  tail -5 /tmp/gosum-err.log
fi
