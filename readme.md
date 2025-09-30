# Golang Wallet Service

Данное приложение реализует сервис управления кошельками с REST API и хранением данных в PostgreSQL. Примечателен - высоконагруженным сценарием.

## Стек технологий
- Golang
- PostgreSQL
- Docker / Docker Compose

## Функционал
- Создание и выполнение операций изменения баланса кошелька (DEPOSIT / WITHDRAW)
- Получение текущего баланса и истории операций по кошельку
- Высокая устойчивость к нагрузке: поддержка 1000 RPS на один кошелек без 50X ошибок

## Особенности реализации
1. Все POST-запросы на изменение баланса гарантированно принимаются и обрабатываются:
   - Статус 200 — операция выполнена сразу
   - Статус 201 — операция принята к обработке
2. Внутренняя очередь с одним воркером на кошелек обеспечивает последовательное выполнение операций, а также снимает разгрузку с БД
3. Реализован SingleFlight для предотвращения множества запросов к БД на один кошелек
4. В связку к SingleFlight добавлен LRU-кеш для снижения нагрузки на базу при большом числе RPS
>**Примечание**: в данную схему необходимо добавить бекап очереди операций во внешнюю очередь/распределенный лог, чтобы не терять данные  об операциях при падении сервиса.

## Запуск
1. Скопировать `.env` в `config.env` и заполнить переменные
2. Запустить систему с помощью Makefile:
```bash
make restart-quiet
make start-quiet
make down
```
3. Запустить тесты нагрузки:
```bash
make run-load-test-post
make run-load-test-get
```
4. Если очень сильно хочеться, то можно запустить сервис не в контейнере
```bash
dev-restart
dev-up
dev-down
```

## Конфигурация запуска
Опеределяется в `config.env`. Помимо базовых настроек для сервера, хранилища и логгера, наиболее важны параметры бизнес-логики
```bash
### --- STORAGES --- ###
STORAGES_POSTGRES_HOST=localhost
STORAGES_POSTGRES_PORT=5432
STORAGES_POSTGRES_USER=wallet_user
STORAGES_POSTGRES_PASS=wallet_pass
STORAGES_POSTGRES_NAME=wallet_db
STORAGES_POSTGRES_SSLM=disable

### --- SERVERS --- ###
SERVERS_REST_ADDR=0.0.0.0
SERVERS_REST_PORT=8080
SERVERS_REST_READ_TIMEOUT=5s
SERVERS_REST_WRITE_TIMEOUT=5s
SERVERS_REST_READ_HEADER_TIMEOUT=5s
SERVERS_REST_IDLE_TIMEOUT=30s

### --- LOGGER --- ###
LOGGER_LEVEL=info
LOGGER_ENCODING=json
LOGGER_OUTPUT=stdout
LOGGER_MESSAGE_KEY=message

### --- BUSSINES_LOGIC --- ###
# Максимальный размер кеша
BUSSINES_LOGIC_CACHE_CAPACITY=100
# Кол-во первых запросов для ожидания при огромном числе входящих запросов POST
BUSSINES_LOGIC_FAST_PATH_QUEUE_LIMIT=10
BUSSINES_LOGIC_REMAINING_TIMEOUT=200ms      # Базовое время ожидания Fast-Pathа, если не задана таймаут запроса
BUSSINES_LOGIC_REMAINING_SAFETY_MARGIN=5ms  # Безопасное время для возвращения ответа клиенту до таймаута
# Кол-во попыток завершить операцию по измениению баланса
BUSSINES_LOGIC_TRANSACT_OPERATION_RETRIES=3
BUSSINES_LOGIC_RETRIES_INTERVAL=10ms        # Длительность ожидания между попытками 
```

## Тестирование
- Покрыты юнит-тестами транспортный и сервисный слои
- Load-тесты проверяют корректную работу при 1000 RPS на один кошелек, параметры можно менять как в Makefile, так и в самих скриптах

## Структура проекта
- `cmd/wallet` — точка входа
- `internal/service` — бизнес-логика
- `internal/transport/http/rest` — REST API
- `internal/repository/sql` — работа с базой
- `docker` и `docker-compose.yaml` — контейнеризация
- `migrations/sql` — миграции базы данных
- `test` — bash скрипты для нагрузочного тестирования


## API
### POST /api/v1/wallet
Создает операцию изменения баланса кошелька.

**Пример запроса:**
```json
{
  "amount": 10,
  "operation_type": "WITHDRAW",
  "wallet_id": "11111111-1111-1111-1111-111111111111"
}
```

**Пример ответа:**
- 200 — операция выполнена
```json
{
  "operation_info": {
    "amount": 10,
    "balance_after": 990,
    "completed_at": "2025-09-30T12:01:32.36911Z",
    "created_at": "2025-09-30T15:01:32.357903581+03:00",
    "operation_id": "d7753ed4-8b26-4077-8803-148aaba2174e",
    "operation_type": "WITHDRAW",
    "status": "COMPLETED"
  },
  "status": "COMPLETED",
  "wallet_id": "11111111-1111-1111-1111-111111111111"
}
```
- 202 — операция принята к обработке
```json
{
  "status": "PENDING",
  "wallet_id": "11111111-1111-1111-1111-111111111111"
}
```
- 400 — некорректный JSON
```json
{
  "details": "code=400, message=bad request body",
  "error": "BAD_REQUEST"
}
```
- 404 — кошелек не найден
```json
{
  "details": "no content found",
  "error": "NO_DATA"
}
```
- 422 — ошибка валидации
```json
{
  "details": "code=422, message=bad request body",
  "error": "VALIDATION_ERROR"
}
```

### GET /api/v1/wallets/{uuid}
Возвращает текущий баланс кошелька.

**Пример ответа:**
```json
{
  "balance": 1000,
  "wallet_id": "11111111-1111-1111-1111-111111111111"
}
```

**Ошибки:**
- 404 — кошелек не найден
```json
{
  "details": "no content found",
  "error": "NO_DATA"
}
```
- 422 — некорректный ID
```json
{
  "details": "code=400, message=bad request body",
  "error": "BAD_REQUEST"
}
```

Документация Swagger доступна по адресу: [http://localhost:8080/api/v1/swagger/index.html](http://localhost:8080/api/v1/swagger/index.html)