#!/bin/bash
# Generate go.sum di VPS, lalu print isinya supaya bisa di-commit.
#
# Kenapa? go mod tidy download semua deps SETIAP build karena go.sum
# tidak ada. Dengan go.sum di-commit, build berikutnya pakai cache.

cd ~/muse-studio

echo "=== Generating go.sum ==="
# Run go mod tidy in a temporary container to generate go.sum
docker run --rm \
  -v "$(pwd)":/src \
  -w /src \
  golang:1.25-alpine \
  sh -c "go mod tidy && cat go.sum" > /tmp/go.sum 2>/tmp/gosum-err.log

if [ -s /tmp/go.sum ]; then
  echo "=== go.sum generated ($(wc -l < /tmp/go.sum) lines) ==="
  cp /tmp/go.sum ./go.sum
  echo ""
  echo "=== Copy this to your local machine ==="
  echo "---BEGIN go.sum---"
  cat go.sum
  echo "---END go.sum---"
else
  echo "=== FAILED ==="
  cat /tmp/gosum-err.log
fi
