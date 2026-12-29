#!/usr/bin/env bash
# 容器内复跑：把 04_verifier/*_test.go 注入 03_reference 的临时副本，go test -count=1 -v。
set -euo pipefail
cd /srv
OUT="${REPORT_DIR:-/srv/out}"
mkdir -p "$OUT"
TMP="$(mktemp -d)"
cp -r 03_reference/. "$TMP/"
cp 04_verifier/*_test.go "$TMP/internal/httpapi/"
cd "$TMP"
go test ./... -count=1 -v > "$OUT/verifier_reference.log" 2>&1
echo "exit=$?" >> "$OUT/verifier_reference.log"
tail -3 "$OUT/verifier_reference.log"
