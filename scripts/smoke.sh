#!/usr/bin/env bash
# 冒烟：把 03_reference 起起来，打 healthz / evaluate / stats，把原始回包打出来。
# 用法：bash scripts/smoke.sh [端口，默认 18344]
set -u
PORT="${1:-18344}"
KIT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="$(mktemp /tmp/rulechk_XXXXXX)"
LOG="$(mktemp /tmp/rulechk_log_XXXXXX)"

cd "$KIT/03_reference" || exit 1
go build -o "$BIN" ./cmd/api || exit 1
"$BIN" -addr "127.0.0.1:$PORT" >"$LOG" 2>&1 &
PID=$!
trap 'kill $PID 2>/dev/null; rm -f "$BIN"' EXIT

for i in $(seq 1 40); do
  if curl -fsS "http://127.0.0.1:$PORT/v1/healthz" >/dev/null 2>&1; then break; fi
  sleep 0.25
done

echo "== GET /v1/healthz =="
curl -sS -w "\n[status=%{http_code}]\n" "http://127.0.0.1:$PORT/v1/healthz"

echo "== POST /v1/evaluate（3 条事件）=="
curl -sS -w "\n[status=%{http_code}]\n" -X POST "http://127.0.0.1:$PORT/v1/evaluate" \
  -H 'Content-Type: application/json' \
  -d '{"items":[{"id":"I-150","amount":10000,"channel":"bank","tags":["vip-9"]},{"id":"I-777","amount":1,"channel":"wallet","tags":[]},{"id":"I-4050","amount":30000,"channel":"crypto","tags":["new-user"]}]}'

echo "== POST /v1/evaluate（非法：空批）=="
curl -sS -w "\n[status=%{http_code}]\n" -X POST "http://127.0.0.1:$PORT/v1/evaluate" \
  -H 'Content-Type: application/json' -d '{"items":[]}'

echo "== GET /v1/stats =="
curl -sS -w "\n[status=%{http_code}]\n" "http://127.0.0.1:$PORT/v1/stats"

echo "== 服务日志（前 5 行）=="
head -n 5 "$LOG"
