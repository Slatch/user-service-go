COMPOSE = docker compose -f infrastructure/local/docker-compose.yml --env-file infrastructure/local/.env
GO = $(COMPOSE) run --rm --no-deps -u $(shell id -u):$(shell id -g) tools go

.PHONY: setup build up down restart logs bash go-get tidy

setup:
	cp infrastructure/local/.env.example infrastructure/local/.env
	@echo "Environment variables copied from `infrastructure/local/.env.example` to `infrastructure/local/.env`. Please review and update the .env file as needed."

build:
	$(COMPOSE) build

up:
	$(COMPOSE) up -d
	@echo "Service is up and running. Health check endpoint: http://localhost:8080/health"

down:
	$(COMPOSE) down

restart:
	make down
	make build
	make up

logs:
	$(COMPOSE) logs -f

bash:
	$(COMPOSE) exec -it app sh

go-get:
	$(GO) get $(p)
	$(GO) mod tidy

tidy:
	$(GO) mod tidy
