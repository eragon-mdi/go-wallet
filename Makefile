include config.env
export

# ======= LOAD TESTS =======
run-load-test-post:
	mkdir -p ./test/tmp
	./test/load_test_post.sh -u http://$(SERVERS_REST_ADDR):$(SERVERS_REST_PORT) -w 11111111-1111-1111-1111-111111111111 -n 1000 -m 50 -c 100

run-load-test-get:
	mkdir -p ./test/tmp	
	./test/load_test_get.sh -u http://$(SERVERS_REST_ADDR):$(SERVERS_REST_PORT) -w 11111111-1111-1111-1111-111111111111 -n 1000 -c 100

# ======= BUILD =======
restart-quiet: down start-quiet
start-quiet:
	docker compose build && \
	docker compose up -d && \
	clear && \
	docker ps -a
down:
	docker compose down

# ======= DEV FAST BUILD =======
CONTAINER_DB_POSTGRES_NAME=fast-postgres
CONTAINER_DB_REDIS_NAME=fast-redis

dev-restart: dev-down dev-up
dev-up: run-postgres wait migrate-up run-app
dev-down: rm-postgres
##	
run-postgres:
	docker network create bridge_app || true
	docker run \
		--name $(CONTAINER_DB_POSTGRES_NAME) \
		--network=bridge_app \
		-e POSTGRES_USER=$(STORAGES_POSTGRES_USER) \
		-e POSTGRES_PASSWORD=$(STORAGES_POSTGRES_PASS) \
		-e POSTGRES_DB=$(STORAGES_POSTGRES_NAME) \
		-p $(STORAGES_POSTGRES_PORT):$(STORAGES_POSTGRES_PORT) \
		-d \
		postgres:latest
rm-postgres:
	docker rm -f $(CONTAINER_DB_POSTGRES_NAME) || true
	docker network rm bridge_app || true

migrate-up:
	migrate -path ./migrations/sql -database "postgres://$(STORAGES_POSTGRES_USER):$(STORAGES_POSTGRES_PASS)@$(STORAGES_POSTGRES_HOST):$(STORAGES_POSTGRES_PORT)/$(STORAGES_POSTGRES_NAME)?sslmode=$(STORAGES_POSTGRES_SSLM)" up

run-app:
	go run cmd/wallet/main.go
##	clear-port: 					# if don't correct close app
##		lsof -ti :$(SERVER_PORT)
##		kill -9 $$(lsof -ti :$(SERVER_PORT))
##	
##	
# ======= DEV TOOLS =======
# Need new migrate files
migrate-new:
	@if [ -z "$(name)" ]; then \
		echo "Error: укажи имя миграции через 'name=...'" && exit 1; \
	fi
	migrate create -ext sql -dir ./migrations/sql $(name)
# p.s. 
#curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.1/migrate.linux-amd64.tar.gz | tar xvz
#sudo mv migrate /usr/local/bin
##	
lint:
	golangci-lint run ./cmd/... ./internal/... ./pkg/...

swag:
	swag init -g ./cmd/wallet/main.go

gotests-transport:
	gotests -w -all ./internal/transport/http/rest/wallet/wallet.go
	go generate ./internal/transport/http/rest/wallet/wallet.go

gotests-service:
	gotests -w -all \
		./internal/service/wallet/wallet.go \
		./internal/service/operation/operation.go
	go generate ./internal/service/operation/... ./internal/service/wallet/...
#	
go-tests-coverage:
	mkdir -p ./tmp
	go test \
		-short \
		-count=1 \
		-race \
		-coverprofile=./tmp/coverage.out \
		./internal/service/... \
		./internal/transport/...
	go tool cover \
		-html=./tmp/coverage.out \
		-o ./tmp/coverage.html
	firefox tmp/coverage.html

wait:
	@sleep 2