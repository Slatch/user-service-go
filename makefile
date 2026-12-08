setup:
	cp .env.example .env
	@echo "Environment variables copied from .env.example to .env. Please review and update the .env file as needed."

build:
	docker compose build

up:
	docker compose up -d
	@echo "Service is up and running. Health check endpoint: http://localhost:8080/health"

down:
	docker compose down

logs:
	docker compose logs app

bash:
	docker compose exec -it app sh