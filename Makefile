.DEFAULT_GOAL := help
COMPOSE := docker compose

.PHONY: help up down logs reset psql test test-backend test-frontend lint check ci

help: ## List targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  %-15s %s\n", $$1, $$2}'

up: ## Start db, backend and frontend with hot reload
	$(COMPOSE) up --build

down: ## Stop all containers (data is kept)
	$(COMPOSE) down

logs: ## Follow logs of all services
	$(COMPOSE) logs -f

reset: ## Stop and delete all local data, including the database
	$(COMPOSE) down --volumes

psql: ## Open psql in the running database container
	$(COMPOSE) exec db sh -c 'psql -U $$POSTGRES_USER -d $$POSTGRES_DB'

test: test-backend test-frontend ## Run all unit tests

test-backend:
	cd backend && go test ./...

test-frontend:
	cd frontend && pnpm test

lint: ## Run linters, format and type checks
	cd backend && go vet ./... && test -z "$$(gofmt -l .)"
	cd frontend && pnpm lint && pnpm typecheck

check: lint test ## Lint, type checks, unit tests and frontend build
	cd backend && go build ./...
	cd frontend && pnpm build

ci: check ## check plus production image builds, like CI
	docker build --target prod backend
	docker build --target prod frontend
