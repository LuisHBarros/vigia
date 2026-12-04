# Vigia — developer tasks. Run `make help` to list targets.

# Load local overrides (e.g. VIGIA_DB_URL) from .env if present.
-include .env
export

CMD            ?= ./cmd/vigia
MIGRATIONS_DIR ?= migrations
VIGIA_DB_URL   ?= postgres://vigia:vigia@localhost:5432/vigia?sslmode=disable

GO            ?= go
# goose and sqlc are pinned as tools in go.mod: no separate install needed.
GOOSE         ?= $(GO) tool goose
SQLC          ?= $(GO) tool sqlc
GOLANGCI_LINT ?= golangci-lint
COMPOSE       ?= docker compose

.DEFAULT_GOAL := help

.PHONY: help up down run build test lint migrate generate

help: ## List available targets
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

up: ## Start Postgres + Vigia with docker compose (creates .env from .env.example if missing)
	@test -f .env || cp .env.example .env
	$(COMPOSE) up -d --build

down: ## Stop the compose stack
	$(COMPOSE) down

run: ## Run Vigia locally
	$(GO) run $(CMD)

build: ## Build the vigia binary into bin/
	CGO_ENABLED=0 $(GO) build -trimpath -o bin/vigia $(CMD)

test: ## Run all tests with the race detector
	$(GO) test -race ./...

lint: ## Run golangci-lint
	$(GOLANGCI_LINT) run ./...

migrate: ## Apply migrations to VIGIA_DB_URL
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(VIGIA_DB_URL)" up

generate: ## Generate type-safe DB code with sqlc
	$(SQLC) generate
