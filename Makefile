.PHONY: up debug sandbox down logs rebuild-backend rebuild-frontend help

up:
	docker compose up --build -d

debug:
	docker compose -f compose.yaml -f compose.debug.yaml up --build -d

sandbox:
	@set -a && . ./.env && . ./.env.local && set +a && docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f resume-matcher-app

rebuild-backend:
	docker compose up -d --build resume-matcher-app

rebuild-frontend:
	docker compose up -d --build frontend

help:
	@echo "Available commands:"
	@echo "  make up               - Start all services (Normal mode, uses .env)"
	@echo "  make sandbox          - Start all services (Sandbox mode, .env.local overrides .env)"
	@echo "  make debug            - Start all services (Debug mode with Delve)"
	@echo "  make down             - Stop all services"
	@echo "  make logs             - View backend logs"
	@echo "  make rebuild-backend  - Rebuild and restart only the backend service"
	@echo "  make rebuild-frontend - Rebuild and restart only the frontend service"
