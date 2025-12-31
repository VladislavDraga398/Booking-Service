APP_ENV ?= local
HTTP_ADDR ?= :8083
DB_DSN ?= postgres://booking:booking@localhost:5433/booking?sslmode=disable
REDIS_ADDR ?= localhost:6379
KAFKA_BROKERS ?= localhost:9092

COMPOSE ?= docker compose
DB_SERVICE ?= db
DB_USER ?= booking
DB_NAME ?= booking
MIGRATIONS ?= migrations/*.sql
TEST_ARGS ?= -v
COVER_MIN ?= 80

.DEFAULT_GOAL := help

.PHONY: help env up up-full down down-clean ps logs dbshell db-shell db-restart db-port migrate conflicts-clean run test cover fmt tidy demo demo-json demo-clean

help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Infra:"
	@echo "  up             Start db container"
	@echo "  up-full        Start db/redis/kafka/kafka-ui"
	@echo "  down           Stop containers (keep volumes)"
	@echo "  down-clean     Stop containers and remove volumes"
	@echo "  ps             Show compose status"
	@echo "  logs           Follow compose logs"
	@echo "  db-shell       Psql inside db container"
	@echo "  db-restart     Restart db container"
	@echo "  db-port        Show db host port"
	@echo ""
	@echo "Database:"
	@echo "  migrate        Apply all migrations"
	@echo "  conflicts-clean  Cancel overlapping pending/confirmed bookings"
	@echo ""
	@echo "App:"
	@echo "  run            Run API"
	@echo "  test           Run tests (TEST_ARGS='-v')"
	@echo "  cover          Coverage gate >= $$COVER_MIN"
	@echo ""
	@echo "Dev:"
	@echo "  fmt            Go fmt"
	@echo "  tidy           Go mod tidy"
	@echo ""
	@echo "Demo:"
	@echo "  demo           Run demo API flow"
	@echo "  demo-json      Run demo with pretty JSON"
	@echo "  demo-clean     Remove demo data from database"
	@echo ""
	@echo "Config:"
	@echo "  make env        Print effective env variables"

env:
	@echo "APP_ENV=$(APP_ENV)"
	@echo "HTTP_ADDR=$(HTTP_ADDR)"
	@echo "DB_DSN=$(DB_DSN)"
	@echo "REDIS_ADDR=$(REDIS_ADDR)"
	@echo "KAFKA_BROKERS=$(KAFKA_BROKERS)"
	@echo "COMPOSE=$(COMPOSE)"
	@echo "DB_SERVICE=$(DB_SERVICE)"
	@echo "DB_USER=$(DB_USER)"
	@echo "DB_NAME=$(DB_NAME)"
	@echo "MIGRATIONS=$(MIGRATIONS)"
	@echo "TEST_ARGS=$(TEST_ARGS)"
	@echo "COVER_MIN=$(COVER_MIN)"

up:
	$(COMPOSE) up -d $(DB_SERVICE)

up-full:
	$(COMPOSE) up -d $(DB_SERVICE) redis kafka kafka-ui

down:
	$(COMPOSE) down

down-clean:
	$(COMPOSE) down -v

ps:
	$(COMPOSE) ps

logs:
	$(COMPOSE) logs -f --tail=200

dbshell:
	$(COMPOSE) exec $(DB_SERVICE) psql -U $(DB_USER) -d $(DB_NAME)

db-shell: dbshell

db-restart:
	$(COMPOSE) restart $(DB_SERVICE)

db-port:
	@$(COMPOSE) port $(DB_SERVICE) 5432

migrate:
	@for f in $(MIGRATIONS); do \
		echo "Applying $$f"; \
		$(COMPOSE) exec -T $(DB_SERVICE) psql -v ON_ERROR_STOP=1 -U $(DB_USER) -d $(DB_NAME) < $$f; \
	done

conflicts-clean:
	$(COMPOSE) exec -T $(DB_SERVICE) psql -v ON_ERROR_STOP=1 -U $(DB_USER) -d $(DB_NAME) < scripts/resolve_booking_conflicts.sql

run:
	APP_ENV=$(APP_ENV) \
	HTTP_ADDR=$(HTTP_ADDR) \
	DB_DSN=$(DB_DSN) \
	REDIS_ADDR=$(REDIS_ADDR) \
	KAFKA_BROKERS=$(KAFKA_BROKERS) \
	go run ./cmd/api

test:
	go test ./... $(TEST_ARGS)

cover:
	go test ./... -coverprofile=cover.out
	@go tool cover -func=cover.out | tail -n 1
	@total=$$(go tool cover -func=cover.out | tail -n 1 | awk '{print $$3}' | sed 's/%//'); \
	awk "BEGIN {exit !($$total >= $(COVER_MIN))}" || (echo "Coverage $$total% < $(COVER_MIN)%"; exit 1)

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
