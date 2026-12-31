#!/bin/bash
# Build di background VPS — tidak tergantung SSH session.
#
# Kenapa? Build ARM butuh 12-15 menit. SSH timeout sebelum selesai.
# nohup + log file = build jalan terus, kamu cek kapan saja.

cd ~/muse-studio

LOG=/tmp/muse-build.log
rm -f "$LOG"

nohup bash -c "
  cd ~/muse-studio
  echo '=== BUILD START: '\$(date)' ===' >> $LOG
  docker compose build app >> $LOG 2>&1
  echo '' >> $LOG
  echo '=== BUILD END: '\$(date)' ===' >> $LOG
  echo '' >> $LOG
  docker compose up -d --force-recreate >> $LOG 2>&1
  sleep 5
  echo '=== TEST ===' >> $LOG
  curl -sk -u zazhil:muse2026 http://localhost:8443/ | head -5 >> $LOG 2>&1
  echo '' >> $LOG
  echo '=== DONE ===' >> $LOG
" > /dev/null 2>&1 &

echo "Build started in background."
echo "Log: $LOG"
echo ""
echo "Cek progres:"
echo "  tail -f $LOG"
echo ""
echo "Cek selesai:"
echo "  grep DONE $LOG"
