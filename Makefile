APP_ENV?=local
HTTP_ADDR?=:8083
DB_DSN?=postgres://booking:booking@localhost:5433/booking?sslmode=disable
REDIS_ADDR?=localhost:6379
KAFKA_BROKERS?=localhost:9092

.PHONY: help up up-full down ps logs dbshell migrate run test cover fmt tidy demo demo-json demo-clean

help:
	@echo "make up      - start infra (db)"
	@echo "make up-full - start infra (db/redis/kafka/kafka-ui)"
	@echo "make down    - stop infra and remove volumes"
	@echo "make ps      - show compose status"
	@echo "make logs    - follow compose logs"
	@echo "make db shell - psql inside db container"
	@echo "make migrate - apply migrations/0001_init.sql"
	@echo "make run     - run API"
	@echo "make test    - go test ./..."
	@echo "make cover   - coverage gate >= 80%"
	@echo "make fmt     - gofmt"
	@echo "make tidy    - go mod tidy"
	@echo "make demo    - run demo API flow (users/resources/bookings)"
	@echo "make demo-json  - run demo API flow with pretty JSON output"
	@echo "make demo-clean - remove demo data from database"

up:
	docker compose up -d db

up-full:
	docker compose up -d db redis kafka kafka-ui

down:
	docker compose down -v

ps:
	docker compose ps

logs:
	docker compose logs -f --tail=200

dbshell:
	docker compose exec db psql -U booking -d booking

migrate:
	docker compose exec -T db psql -U booking -d booking < migrations/0001_init.sql

run:
	APP_ENV=$(APP_ENV) \
	HTTP_ADDR=$(HTTP_ADDR) \
	DB_DSN=$(DB_DSN) \
	REDIS_ADDR=$(REDIS_ADDR) \
	KAFKA_BROKERS=$(KAFKA_BROKERS) \
	go run ./cmd/api

test:
	go test ./... -v

cover:
	go test ./... -cover profile=cover.out
	@go tool cover -func=cover.out | tail -n 1
	@total=$$(go tool cover -func=cover.out | tail -n 1 | awk '{print $$3}' | sed 's/%//'); \
	awk "BEGIN {exit !($$total >= 80)}" || (echo "Coverage $$total% < 80%"; exit 1)

fmt:
	gofmt -w .

tidy:
	go mod tidy

demo:
	./scripts/demo.sh

demo-json:
	DEMO_PRETTY=1 ./scripts/demo.sh

demo-clean:
	./scripts/demo_clean.sh
