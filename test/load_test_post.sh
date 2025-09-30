#!/usr/bin/env bash
set -euo pipefail

# Скрипт для нагрузочного теста POST /api/v1/wallet
# ./post_load.sh -u http://localhost:8080 -w WALLET_ID -n NUM -m MAX_AMOUNT -c CONCURRENCY -s SEED

BASE_URL="http://localhost:8080"
WALLET_ID="11111111-1111-1111-1111-111111111111"
NUM_REQUESTS=1000
MAX_AMOUNT=100
CONCURRENCY=1
SEED=
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
LOG_FILE="$SCRIPT_DIR/tmp/post_load.log"
EXPECTED_FILE="$SCRIPT_DIR/tmp/expected_balance.txt"
REQUESTS_FILE="$SCRIPT_DIR/tmp/prepared_requests.jsonl"

while getopts "u:w:n:m:c:s:h" opt; do
  case ${opt} in
    u) BASE_URL="$OPTARG" ;;
    w) WALLET_ID="$OPTARG" ;;
    n) NUM_REQUESTS="$OPTARG" ;;
    m) MAX_AMOUNT="$OPTARG" ;;
    c) CONCURRENCY="$OPTARG" ;;
    s) SEED="$OPTARG" ;;
    h) echo "Usage: $0 -u BASE_URL -w WALLET_ID -n NUM -m MAX_AMOUNT -c CONCURRENCY -s SEED" && exit 0;;
  esac
done

POST_URL="${BASE_URL}/api/v1/wallet"
GET_URL="${BASE_URL}/api/v1/wallets/${WALLET_ID}"

# Определяем начальный баланс
echo "Подхватываем текущий баланс кошелька $WALLET_ID..." | tee -a "$LOG_FILE"
INITIAL_BALANCE=0
if command -v jq >/dev/null 2>&1; then
  CUR_JSON=$(curl -s "$GET_URL" || true)
  if [ -n "$CUR_JSON" ] && echo "$CUR_JSON" | jq -e .balance >/dev/null 2>&1; then
    INITIAL_BALANCE=$(echo "$CUR_JSON" | jq -r .balance)
    echo "Обнаружен баланс на сервере: $INITIAL_BALANCE" | tee -a "$LOG_FILE"
  else
    echo "Не удалось получить баланс; используем $INITIAL_BALANCE" | tee -a "$LOG_FILE"
  fi
else
  echo "jq не найден, используем баланс по умолчанию: $INITIAL_BALANCE" | tee -a "$LOG_FILE"
fi

# Генерация запросов
balance=$INITIAL_BALANCE
> "$REQUESTS_FILE"

# Соляной сид: время + PID + немного randomness
RANDOM_SEED=${SEED:-$(( $(date +%s) ^ $$ ^ $(od -An -N2 -i /dev/urandom) ))}

echo "Генерируем $NUM_REQUESTS запросов (seed=$RANDOM_SEED)..." | tee -a "$LOG_FILE"


for i in $(seq 1 "$NUM_REQUESTS"); do
  AMOUNT=$(( ( $(od -An -N2 -i /dev/urandom) % MAX_AMOUNT ) + 1 )) #AMOUNT=$(( ( (RANDOM_SEED + i) % MAX_AMOUNT ) + 1 ))
  if [ $((i % 2)) -eq 0 ]; then
    TYPE="DEPOSIT"
    balance=$((balance + AMOUNT))
    WILL_FAIL=false
  else
    TYPE="WITHDRAW"
    if [ "$AMOUNT" -gt "$balance" ]; then
      WILL_FAIL=true
    else
      WILL_FAIL=false
      balance=$((balance - AMOUNT))
    fi
  fi

  jq -c -n \
    --arg walletId "$WALLET_ID" \
    --arg opType "$TYPE" \
    --argjson amount "$AMOUNT" \
    --argjson willFail "$WILL_FAIL" \
    '{walletId: $walletId, operationType: $opType, amount: $amount, willFail: $willFail}' \
    >> "$REQUESTS_FILE"
done
# for i in $(seq 1 "$NUM_REQUESTS"); do
#   AMOUNT=$(( ( (RANDOM_SEED + i) % MAX_AMOUNT ) + 1 ))
#   TYPE="DEPOSIT"
#   balance=$((balance + AMOUNT))
#   WILL_FAIL=false

#   jq -c -n \
#     --arg walletId "$WALLET_ID" \
#     --arg opType "$TYPE" \
#     --argjson amount "$AMOUNT" \
#     --argjson willFail "$WILL_FAIL" \
#     '{walletId: $walletId, operationType: $opType, amount: $amount, willFail: $willFail}' \
#     >> "$REQUESTS_FILE"
# done

echo "Подготовлено $NUM_REQUESTS запросов. Ожидаемый итоговый баланс (симуляция): $balance" | tee -a "$LOG_FILE"
echo "$balance" > "$EXPECTED_FILE"

# Отправка запросов
echo "Отправка запросов на $POST_URL с concurrency=$CONCURRENCY ..." | tee -a "$LOG_FILE"

run_request() {
  local line="$1"
  payload=$(echo "$line" | jq -c 'del(.willFail)')
  httpcode=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$POST_URL" -H "Content-Type: application/json" -d "$payload")
  echo "$payload -> $httpcode" >> "$LOG_FILE"
}

if [ "$CONCURRENCY" -le 1 ]; then
  while IFS= read -r line; do
    [ -z "$line" ] && continue
    run_request "$line"
  done < "$REQUESTS_FILE"
else
  sem=""
  count=0
  while IFS= read -r line; do
    [ -z "$line" ] && continue
    run_request "$line" &
    count=$((count + 1))
    if [ "$count" -ge "$CONCURRENCY" ]; then
      wait
      count=0
    fi
  done < "$REQUESTS_FILE"
  wait
fi

# Проверка баланса раз в секунду до совпадения с ожидаемым
echo "Подождите, баланс будет проверяться раз в секунду (на случай большого числа запросов)..." | tee -a "$LOG_FILE"

while true; do
  FINAL_JSON=$(curl -s "$GET_URL")
  ACTUAL=$(echo "$FINAL_JSON" | jq -r '.balance // empty')
  echo "Текущий баланс: $ACTUAL (ожидаемый: $balance)" | tee -a "$LOG_FILE"
  if [ "$ACTUAL" -eq "$balance" ]; then
    echo "Баланс совпадает с ожидаемым!" | tee -a "$LOG_FILE"
    break
  fi
  sleep 1
done