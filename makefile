# Use environment variables with defaults
MIGRATIONS_DIR ?= ./internal/db/migrations
DB_USER ?= $(DB_USER)
DB_PASSWORD ?= $(DB_PASSWORD)
DB_HOST ?= $(DB_HOST)
DB_PORT ?= $(DB_PORT)
DB_NAME ?= $(DB_NAME)
DB_URL ?= mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)

# Go build
.PHONY: build
build:
	go build -o bin/app ./...

# Run the app
.PHONY: run
run:
	go run main.go

# Create a new migration
# Usage: make create-migration NAME=your_migration_name
.PHONY: create-migration
create-migration:
ifndef NAME
	$(error NAME is required. Usage: make create-migration NAME=your_migration_name)
endif
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(NAME)

# Apply migrations (up)
.PHONY: migrate-up
migrate-up:
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" up

# Rollback last migration (down)
.PHONY: migrate-down
migrate-down:
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" down 1

# Show migration version
.PHONY: migrate-version
migrate-version:
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" version