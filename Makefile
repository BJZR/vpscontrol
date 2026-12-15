.PHONY: build build-helper run clean test dev install migrate setup install-system uninstall start stop help

APP_NAME := vpscontrol
BUILD_DIR := ./bin
MAIN := ./cmd/server/main.go

export GO111MODULE=on

build: build-helper
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN)
	@echo "Build complete: $(BUILD_DIR)/$(APP_NAME)"

build-helper:
	@echo "Building auth-helper..."
	@mkdir -p $(BUILD_DIR)
	@gcc -o $(BUILD_DIR)/auth-helper cmd/auth-helper/auth-helper.c -lcrypt
	@echo "Auth helper built: $(BUILD_DIR)/auth-helper"

run: build
	@echo "Starting $(APP_NAME)..."
	@$(BUILD_DIR)/$(APP_NAME)

dev:
	@echo "Starting in development mode..."
	@go run $(MAIN)

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@go clean

test:
	@echo "Running tests..."
	@go test -v ./...

deps:
	@echo "Installing dependencies..."
	@go mod tidy
	@go mod download

install:
	@echo "Installing $(APP_NAME)..."
	@go install $(MAIN)

migrate:
	@echo "Running migrations..."
	@PGPASSWORD=$${DB_PASSWORD:-0619} psql -U postgres -h localhost -d vpscontrol -f migrations/001_initial.sql

install-system: build build-helper
	@sudo ./scripts/setup.sh

uninstall:
	@sudo ./scripts/uninstall.sh

start:
	@sudo ./scripts/start.sh

stop:
	@sudo ./scripts/stop.sh

setup:
	@echo "Setting up development environment..."
	@cp .env.example .env 2>/dev/null || true
	@echo "Please configure .env file"
	@make deps
	@make migrate

help:
	@echo "VPS Control Panel - Comandos disponibles"
	@echo ""
	@echo "  Compilación:"
	@echo "    make build          - Compilar servidor + auth-helper"
	@echo "    make build-helper   - Compilar solo auth-helper"
	@echo "    make clean          - Limpiar artefactos de compilación"
	@echo ""
	@echo "  Desarrollo:"
	@echo "    make dev            - Ejecutar en modo desarrollo"
	@echo "    make run            - Compilar y ejecutar"
	@echo "    make deps           - Instalar dependencias Go"
	@echo "    make test           - Ejecutar tests"
	@echo "    make migrate        - Ejecutar migraciones SQL"
	@echo "    make setup          - Setup completo de desarrollo"
	@echo ""
	@echo "  Sistema (requieren root):"
	@echo "    make install-system - Instalar servicio runit + setuid helper"
	@echo "    make uninstall      - Desinstalar todo del sistema"
	@echo "    make start          - Iniciar servicio vpscontrol"
	@echo "    make stop           - Detener servicio vpscontrol"
