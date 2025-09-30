#!/bin/bash

BASE_URL="http://localhost:8080/api/v1/wallet"

# Тестовые кошельки
WALLETS=("11111111-1111-1111-1111-111111111111" "22222222-2222-2222-2222-222222222222" "55555555-5555-5555-5555-555555555555")

echo "=== 1. DEPOSIT 1000 to wallet 111...111 ==="
curl -s -X POST "$BASE_URL" -H "Content-Type: application/json" \
  -d "{\"walletId\":\"${WALLETS[0]}\",\"operationType\":\"DEPOSIT\",\"amount\":1000}" | jq .

echo -e "\n=== 2. WITHDRAW 500 from wallet 222...222 ==="
curl -s -X POST "$BASE_URL" -H "Content-Type: application/json" \
  -d "{\"walletId\":\"${WALLETS[1]}\",\"operationType\":\"WITHDRAW\",\"amount\":500}" | jq .

echo -e "\n=== 3. WITHDRAW 100000 from wallet 555...555 (should fail) ==="
curl -s -X POST "$BASE_URL" -H "Content-Type: application/json" \
  -d "{\"walletId\":\"${WALLETS[2]}\",\"operationType\":\"WITHDRAW\",\"amount\":100000}" | jq .

echo -e "\n=== 4. DEPOSIT 50000 to wallet 222...222 ==="
curl -s -X POST "$BASE_URL" -H "Content-Type: application/json" \
  -d "{\"walletId\":\"${WALLETS[1]}\",\"operationType\":\"DEPOSIT\",\"amount\":50000}" | jq .

echo -e "\n=== 5. GET balances for all test wallets ==="
for w in "${WALLETS[@]}"; do
  echo "Wallet $w:"
  curl -s "http://localhost:8080/api/v1/wallets/$w" | jq .
done
