#!/usr/bin/env bash
set -euo pipefail

# Скрипт для нагрузочного теста GET /api/v1/wallets/{wallet_id}
# ./get_load.sh -u BASE_URL -w WALLET_ID -n NUM -c CONCURRENCY

BASE_URL="http://localhost:8080"
WALLET_ID="11111111-1111-1111-1111-111111111111"
NUM_REQUESTS=100
CONCURRENCY=10
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
LOG_FILE="$SCRIPT_DIR/tmp/get_load.log"

while getopts "u:w:n:c:h" opt; do
  case ${opt} in
    u) BASE_URL="$OPTARG" ;;
    w) WALLET_ID="$OPTARG" ;;
    n) NUM_REQUESTS="$OPTARG" ;;
    c) CONCURRENCY="$OPTARG" ;;
    h) echo "Usage: $0 -u BASE_URL -w WALLET_ID -n NUM -c CONCURRENCY" && exit 0;;
  esac
done

GET_URL="${BASE_URL}/api/v1/wallets/${WALLET_ID}"

echo "Отправка $NUM_REQUESTS GET запросов (concurrency=$CONCURRENCY) на $GET_URL" | tee -a "$LOG_FILE"

run_request() {
  local idx="$1"
  httpcode=$(curl -s -o /dev/null -w "%{http_code}" "$GET_URL")
  echo "GET#$idx -> $httpcode" >> "$LOG_FILE"
}

count=0
for i in $(seq 1 "$NUM_REQUESTS"); do
  run_request "$i" &
  count=$((count + 1))
  if [ "$count" -ge "$CONCURRENCY" ]; then
    wait
    count=0
  fi
done
wait

# Финальный GET для проверки баланса
echo "Выполняем финальный GET для проверки баланса..." | tee -a "$LOG_FILE"
FINAL_JSON=$(curl -s "$GET_URL")
if command -v jq >/dev/null 2>&1; then
  ACTUAL=$(echo "$FINAL_JSON" | jq -r '.balance // empty')
  echo "Итоговый баланс: $ACTUAL" | tee -a "$LOG_FILE"
else
  echo "Raw response:" | tee -a "$LOG_FILE"
  echo "$FINAL_JSON" | tee -a "$LOG_FILE"
fi
