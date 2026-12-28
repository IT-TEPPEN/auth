.PHONY: setup dev dev-mock build image test test-integration clean docker-up docker-down migrate help

# Variables
BACKEND_DIR = backend
FRONTEND_DIR = frontend
DOCKER_COMPOSE = docker-compose -f .devcontainer/docker-compose.yml

# Default target
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

setup: ## Initial setup of the development environment
	@echo "Setting up development environment..."
	cd $(BACKEND_DIR) && go mod download
	cd $(FRONTEND_DIR) && npm install
	@echo "Setup complete!"

dev: ## Start development servers
	@echo "Starting development servers..."
	@make -j2 dev-backend dev-frontend

dev-backend: ## Start backend development server
	cd $(BACKEND_DIR) && air

dev-frontend: ## Start frontend development server
	cd $(FRONTEND_DIR) && npm run dev

dev-mock: ## Start the frontend on the fake API (no backend needed)
	cd $(FRONTEND_DIR) && npm run dev:mock

build: ## Build the application for production
	@echo "Building application..."
	cd $(FRONTEND_DIR) && npm run build
	cd $(BACKEND_DIR) && go build -o ../bin/auth-server ./cmd/server

test: ## Run tests
	cd $(BACKEND_DIR) && go test ./...
	cd $(FRONTEND_DIR) && npm run typecheck && npm test

image: ## Build the deployed image (Go server + frontend)
	docker build -t auth-go:local .

clean: ## Clean build artifacts
	rm -rf bin/
	cd $(FRONTEND_DIR) && rm -rf dist/
	cd $(BACKEND_DIR) && go clean

docker-up: ## Start Docker services
	$(DOCKER_COMPOSE) up -d

docker-down: ## Stop Docker services
	$(DOCKER_COMPOSE) down

docker-logs: ## View Docker logs
	$(DOCKER_COMPOSE) logs -f

migrate: ## Apply database migrations (uses DB_PG_* or DATABASE_URL)
	cd $(BACKEND_DIR) && go run ./cmd/server migrate

test-integration: ## Run integration tests (migrations, repositories, secrets kept out of logs) against PostgreSQL (requires Docker)
	cd $(BACKEND_DIR) && go test -tags integration ./...

lint: ## Run linters
	cd $(BACKEND_DIR) && go fmt ./... && go vet ./... && go run github.com/raeperd/recvcheck/cmd/recvcheck@v0.3.2 ./...
	cd $(FRONTEND_DIR) && npm run lint

install-tools: ## Install development tools
	go install github.com/cosmtrek/air@latest
	go install github.com/swaggo/swag/cmd/swag@latest

swagger: ## Generate Swagger documentation
	cd $(BACKEND_DIR) && swag init -g cmd/server/main.go