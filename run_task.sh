#!/usr/bin/env bash
set -euo pipefail

RESP=$(curl -s -H 'Content-Type: application/json' \
  -X POST http://localhost:8080/submit \
  -d '{"work":"demo"}')
echo "submit -> $RESP"

# Extract "id" from {"id":"..."} using sed (no jq/python)
ID=$(printf '%s' "$RESP" | sed -E 's/.*"id":"([^"]+)".*/\1/')
[ -z "$ID" ] && echo "could not parse id from response" && exit 1
echo "id=$ID"

while :; do
  RAW=$(curl -s http://localhost:8080/status/"$ID")
  STATUS=$(printf '%s' "$RAW" | sed -E 's/.*"status":"([^"]+)".*/\1/')
  [ -z "$STATUS" ] && echo "bad status response: $RAW" && exit 1
  echo "$STATUS"
  [[ "$STATUS" == "done" || "$STATUS" == "failed" ]] && break
  sleep 0.3
done
