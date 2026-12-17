.DEFAULT_GOAL := help
COMPOSE := docker compose
SQLC_IMAGE := sqlc/sqlc:1.31.1
TEST_DATABASE_URL ?= postgres://ehrenamt:ehrenamt@localhost:$${POSTGRES_PORT:-55432}/postgres?sslmode=disable

.PHONY: help up down logs reset seed psql gen gen-check test test-backend test-frontend lint check ci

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

seed: ## Fill an empty local database with demo accounts and areas (development only)
	$(COMPOSE) up -d --wait db
	$(COMPOSE) run --rm --no-deps backend go run ./cmd/seed

psql: ## Open psql in the running database container
	$(COMPOSE) exec db sh -c 'psql -U $$POSTGRES_USER -d $$POSTGRES_DB'

gen: ## Regenerate code from OpenAPI spec and SQL queries
	cd backend && go tool oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml
	docker run --rm -v "$(CURDIR)/backend":/src -w /src $(SQLC_IMAGE) generate
	cd frontend && pnpm gen:api

gen-check: gen ## Fail if generated code is out of date
	git diff --exit-code -- backend/internal/api backend/internal/store frontend/src/api/gen

test: test-backend test-frontend ## Run all tests (starts the database container)

test-backend:
	$(COMPOSE) up -d --wait db
	cd backend && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test ./...

test-frontend:
	cd frontend && pnpm test

lint: ## Run linters, format and type checks
	cd backend && go vet ./... && test -z "$$(gofmt -l .)"
	cd frontend && pnpm lint && pnpm typecheck

check: lint test ## Lint, type checks, tests and builds
	cd backend && go build ./...
	cd frontend && pnpm build

ci: gen-check check ## check plus generated-code drift and production images, like CI
	docker build --target prod backend
	docker build --target prod frontend
