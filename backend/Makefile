# Makefile for db_portfolio database management
# Using existing Docker container: mac-postgres

# Docker container name
DOCKER_CONTAINER ?= mac-postgres

# Database configuration
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= postgres
DB_PASSWORD ?= mac07012026
DB_NAME ?= db_portfolio
DB_SSL ?= disable

DB_URL = postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSL)

# Migration paths
MIGRATIONS_PATH = db/migrations

.PHONY: help docker-status db-create db-drop db-shell migrate-up migrate-down migrate-version migrate-force sqlc-generate sqlc-verify run build test

help:
	@echo "Docker Container: $(DOCKER_CONTAINER)"
	@echo ""
	@echo "Application Commands:"
	@echo "  make run             - Run the application"
	@echo "  make build           - Build binary"
	@echo "  make test            - Run tests"
	@echo ""
	@echo "Database Commands:"
	@echo "  make docker-status   - Check if container is running"
	@echo "  make db-create       - Create database in container"
	@echo "  make db-drop         - Drop database from container"
	@echo "  make db-shell        - Open psql shell in container"
	@echo ""
	@echo "Migration Commands:"
	@echo "  make migrate-up      - Run all pending migrations"
	@echo "  make migrate-down    - Rollback last migration"
	@echo "  make migrate-down-all- Rollback all migrations"
	@echo "  make migrate-version - Show current migration version"
	@echo "  make migrate-force   - Force set migration version (use: make migrate-force V=1)"
	@echo ""
	@echo "sqlc Commands:"
	@echo "  make sqlc-generate   - Generate Go code from SQL queries"
	@echo "  make sqlc-verify     - Verify sqlc configuration"
	@echo ""
	@echo "Development:"
	@echo "  make dev-setup       - Full development setup"
	@echo "  make dev-reset       - Reset database and migrate"

# Application commands
run:
	@echo "Starting application..."
	go run ./cmd/api

build:
	@echo "Building application..."
	go build -o bin/api ./cmd/api

test:
	@echo "Running tests..."
	go test -v ./...

# Docker status
docker-status:
	@docker ps --filter "name=$(DOCKER_CONTAINER)" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"

# Database lifecycle (via Docker exec)
db-create:
	@echo "Creating database $(DB_NAME) in container $(DOCKER_CONTAINER)..."
	@docker exec -it $(DOCKER_CONTAINER) psql -U $(DB_USER) -c "CREATE DATABASE $(DB_NAME) WITH ENCODING 'UTF8' TEMPLATE template0;" || true

db-drop:
	@echo "Dropping database $(DB_NAME) from container $(DOCKER_CONTAINER)..."
	@docker exec -it $(DOCKER_CONTAINER) psql -U $(DB_USER) -c "DROP DATABASE IF EXISTS $(DB_NAME);"

db-shell:
	@echo "Connecting to $(DB_NAME) in container $(DOCKER_CONTAINER)..."
	@docker exec -it $(DOCKER_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME)

# Migration commands
migrate-up:
	@echo "Running migrations..."
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" up

migrate-down:
	@echo "Rolling back last migration..."
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" down 1

migrate-down-all:
	@echo "Rolling back all migrations..."
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" down -all

migrate-version:
	@echo "Current migration version:"
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" version

migrate-force:
	@echo "Forcing migration version to $(V)..."
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" force $(V)

# Create new migration (usage: make migrate-new NAME=create_xxx_table)
migrate-new:
	@echo "Creating new migration: $(NAME)"
	migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $(NAME)

# sqlc commands
sqlc-generate:
	@echo "Generating Go code from SQL..."
	sqlc generate

sqlc-verify:
	@echo "Verifying sqlc configuration..."
	sqlc compile

# Development helpers
dev-setup: db-create migrate-up sqlc-generate
	@echo "Development environment ready!"

dev-reset: db-drop db-create migrate-up
	@echo "Database reset complete!"
