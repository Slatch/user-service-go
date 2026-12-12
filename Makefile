-include infrastructure/local/.env

COMPOSE = docker compose -f infrastructure/local/docker-compose.yml --env-file infrastructure/local/.env
MIGRATE = $(COMPOSE) run --rm migrate
GO = $(COMPOSE) run --rm --no-deps -u $(shell id -u):$(shell id -g) tools go
DB_URL = mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)

.PHONY: setup build up down restart logs bash go-get tidy

### service >>>
setup:
	cp infrastructure/local/.env.example infrastructure/local/.env
	@echo "Environment variables copied from 'infrastructure/local/.env.example' to 'infrastructure/local/.env'. Please review and update the .env file as needed."

build:
	$(COMPOSE) build

up:
	$(COMPOSE) up -d
	@echo "Service is up and running. Health check endpoint: http://localhost:8080/health"

down:
	$(COMPOSE) down

restart:
	$(MAKE) down
	$(MAKE) build
	$(MAKE) up

rebuild:
	$(COMPOSE) up -d --build --no-deps app

watch:
	$(COMPOSE) watch

logs:
	$(COMPOSE) logs -f

bash:
	$(COMPOSE) exec -it app sh
### <<< service


### go-specific commands >>>
go-get:
	$(GO) get $(p)
	$(GO) mod tidy

tidy:
	$(GO) mod tidy
### <<< go-specific commands

### go-utils >>>
fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...
### <<< go-utils

### database >>>
migrate-create:
	mkdir -p db/migrations
	$(COMPOSE) run --rm --no-deps -u $(shell id -u):$(shell id -g) migrate create -ext sql -dir /migrations -seq $(n)

migrate-up:
	$(MIGRATE) -path /migrations -database '$(DB_URL)' up

migrate-down:
	$(MIGRATE) -path /migrations -database '$(DB_URL)' down 1
### <<< database
