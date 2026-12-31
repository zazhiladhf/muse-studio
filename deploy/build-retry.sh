#!/bin/bash
# Build dengan retry — VPS ini sering TLS handshake timeout ke Docker Hub.
# Retry 5x dengan exponential backoff.

cd ~/muse-studio
LOG=/tmp/muse-build.log
rm -f "$LOG"

nohup bash -c '
  cd ~/muse-studio
  LOG=/tmp/muse-build.log

  for i in 1 2 3 4 5; do
    echo "=== ATTEMPT $i: $(date) ===" >> $LOG
    if docker compose build app >> $LOG 2>&1; then
      echo "" >> $LOG
      echo "=== BUILD OK on attempt $i ===" >> $LOG
      break
    fi
    echo "  failed, retrying in $((i * 15))s..." >> $LOG
    sleep $((i * 15))
  done

  echo "" >> $LOG
  echo "=== UP -d ===" >> $LOG
  docker compose up -d --force-recreate >> $LOG 2>&1
  sleep 5

  echo "" >> $LOG
  echo "=== TEST ===" >> $LOG
  curl -sk -u zazhil:muse2026 http://localhost:8443/ | head -5 >> $LOG 2>&1
  echo "" >> $LOG
  echo "=== DONE $(date) ===" >> $LOG
' > /dev/null 2>&1 &

echo "Build started with retry (5 attempts)."
echo "Log: /tmp/muse-build.log"
echo ""
echo "Cek: grep DONE /tmp/muse-build.log"
