DOCKER_COMPOSE ?= docker compose
POSTGRES_SERVICE ?= postgres
POSTGRES_USER ?= postgres
POSTGRES_DB ?= room_booking
GOLANGCI_LINT ?= golangci-lint
SWAG_VERSION ?= v1.16.4

.PHONY: up down reset seed lint lint-integration swagger
up:
	$(DOCKER_COMPOSE) up --build -d

down:
	$(DOCKER_COMPOSE) down

reset:
	$(DOCKER_COMPOSE) down -v

seed:
	$(DOCKER_COMPOSE) exec -T $(POSTGRES_SERVICE) psql -v ON_ERROR_STOP=1 -U $(POSTGRES_USER) -d $(POSTGRES_DB) -f /seeds/dev.sql

lint:
	$(GOLANGCI_LINT) run ./...

lint-integration:
	$(GOLANGCI_LINT) run --build-tags=integration ./...

swagger:
	go run github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION) init -g main.go -d cmd/service,internal/handler -o docs
