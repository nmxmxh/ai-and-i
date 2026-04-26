# AI&I Makefile
# Cognitive Journal for Human-AI Collaboration

.PHONY: all build run dev test lint clean docker-up docker-down migrate-up migrate-down proto capnp help

# ═══════════════════════════════════════════════════════════════════════════════
# VARIABLES
# ═══════════════════════════════════════════════════════════════════════════════
GO := go
GOFLAGS := -v
BINARY_NAME := aiandi
BINARY_MCP := aiandi-mcp

# ═══════════════════════════════════════════════════════════════════════════════
# BUILD
# ═══════════════════════════════════════════════════════════════════════════════

all: build

build: ## Build server and MCP binaries
	$(GO) build $(GOFLAGS) -o bin/$(BINARY_NAME) ./cmd/server
	$(GO) build $(GOFLAGS) -o bin/$(BINARY_MCP) ./cmd/mcp

build-server: ## Build server only
	$(GO) build $(GOFLAGS) -o bin/$(BINARY_NAME) ./cmd/server

build-mcp: ## Build MCP server only
	$(GO) build $(GOFLAGS) -o bin/$(BINARY_MCP) ./cmd/mcp

# ═══════════════════════════════════════════════════════════════════════════════
# RUN
# ═══════════════════════════════════════════════════════════════════════════════

run: build ## Build and run server
	./bin/$(BINARY_NAME)

run-mcp: build-mcp ## Build and run MCP server
	./bin/$(BINARY_MCP)

dev: ## Start development environment (docker + hot reload)
	docker-compose up -d postgres redis
	@echo "Waiting for services..."
	@sleep 3
	$(MAKE) migrate-up
	$(GO) run ./cmd/server

# ═══════════════════════════════════════════════════════════════════════════════
# TEST
# ═══════════════════════════════════════════════════════════════════════════════

test: ## Run all tests
	$(GO) test -v -race ./...

test-unit: ## Run unit tests only
	$(GO) test -v -short ./...

test-integration: test-db-setup ## Run integration tests
	$(GO) test -v -run Integration ./...

test-coverage: ## Run tests with coverage
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

test-db-setup: ## Setup test database
	@echo "Setting up test database..."
	@docker exec -i aiandi-postgres psql -U aiandi -tc "SELECT 1 FROM pg_database WHERE datname = 'aiandi_test'" | grep -q 1 || \
		docker exec -i aiandi-postgres psql -U aiandi -c "CREATE DATABASE aiandi_test;"
	@docker exec -i aiandi-postgres psql -U aiandi -d aiandi_test -c "CREATE EXTENSION IF NOT EXISTS vector;"
	@docker exec -i aiandi-postgres psql -U aiandi -d aiandi_test -c "CREATE EXTENSION IF NOT EXISTS pgcrypto;"
	migrate -path ./migrations -database "postgres://aiandi:aiandi_dev_2026@localhost:5432/aiandi_test?sslmode=disable" up
	@echo "Test database ready"

test-db-reset: ## Reset test database
	@echo "Resetting test database..."
	migrate -path ./migrations -database "postgres://aiandi:aiandi_dev_2026@localhost:5432/aiandi_test?sslmode=disable" down -all
	migrate -path ./migrations -database "postgres://aiandi:aiandi_dev_2026@localhost:5432/aiandi_test?sslmode=disable" up
	@echo "Test database reset complete"

# ═══════════════════════════════════════════════════════════════════════════════
# LINT
# ═══════════════════════════════════════════════════════════════════════════════

lint: ## Run linters
	golangci-lint run ./...

lint-fix: ## Run linters and fix issues
	golangci-lint run --fix ./...

# ═══════════════════════════════════════════════════════════════════════════════
# DATABASE
# ═══════════════════════════════════════════════════════════════════════════════

migrate-up: ## Run database migrations
	migrate -path ./migrations -database "$${DATABASE_URL}" up

migrate-down: ## Rollback last migration
	migrate -path ./migrations -database "$${DATABASE_URL}" down 1

migrate-reset: ## Reset database (down all, up all)
	migrate -path ./migrations -database "$${DATABASE_URL}" down -all
	migrate -path ./migrations -database "$${DATABASE_URL}" up

migrate-create: ## Create new migration (usage: make migrate-create name=add_feature)
	migrate create -ext sql -dir ./migrations -seq $(name)

# ═══════════════════════════════════════════════════════════════════════════════
# DOCKER
# ═══════════════════════════════════════════════════════════════════════════════

docker-up: ## Start all docker services
	docker-compose up -d

docker-down: ## Stop all docker services
	docker-compose down

docker-logs: ## Tail docker logs
	docker-compose logs -f

docker-build: ## Build docker image
	docker-compose build server

docker-clean: ## Remove volumes and containers
	docker-compose down -v --remove-orphans

# ═══════════════════════════════════════════════════════════════════════════════
# CODE GENERATION
# ═══════════════════════════════════════════════════════════════════════════════

capnp: ## Generate Go code from Cap'n Proto schemas
	capnp compile -I/usr/local/include -ogo:./internal/arena/gen \
		./api/schemas/cognitive/v1/arena.capnp

proto: ## Generate Go code from protobuf
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		./api/protos/**/*.proto

# ═══════════════════════════════════════════════════════════════════════════════
# FRONTEND
# ═══════════════════════════════════════════════════════════════════════════════

frontend-install: ## Install frontend dependencies
	cd frontend && npm install

frontend-dev: ## Start frontend dev server
	cd frontend && npm run dev

frontend-build: ## Build frontend for production
	cd frontend && npm run build

frontend-test: ## Run frontend tests
	cd frontend && npm test

# ═══════════════════════════════════════════════════════════════════════════════
# UTILITIES
# ═══════════════════════════════════════════════════════════════════════════════

clean: ## Clean build artifacts
	rm -rf bin/
	rm -rf coverage.out coverage.html

deps: ## Download dependencies
	$(GO) mod download
	$(GO) mod tidy

verify: lint test build ## Run full verification (lint, test, build)

# ═══════════════════════════════════════════════════════════════════════════════
# HELP
# ═══════════════════════════════════════════════════════════════════════════════

help: ## Show this help
	@echo "AI&I - Cognitive Journal for Human-AI Collaboration"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'
