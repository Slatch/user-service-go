COMPOSE = docker compose -f infrastructure/local/docker-compose.yml --env-file infrastructure/local/.env

.PHONY: setup build up down logs bash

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

logs:
	$(COMPOSE) logs -f

bash:
	$(COMPOSE) exec -it app sh