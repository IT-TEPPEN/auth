.PHONY: setup dev build test clean docker-up docker-down migrate-up migrate-down help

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

build: ## Build the application for production
	@echo "Building application..."
	cd $(FRONTEND_DIR) && npm run build
	cd $(BACKEND_DIR) && go build -o ../bin/auth-server ./cmd/server

test: ## Run tests
	cd $(BACKEND_DIR) && go test ./...
	cd $(FRONTEND_DIR) && npm test -- --run && npm run type-check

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

migrate-up: ## Run database migrations up
	cd $(BACKEND_DIR) && migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down: ## Run database migrations down
	cd $(BACKEND_DIR) && migrate -path migrations -database "$(DATABASE_URL)" down

migrate-create: ## Create a new migration (usage: make migrate-create NAME=migration_name)
	cd $(BACKEND_DIR) && migrate create -ext sql -dir migrations $(NAME)

lint: ## Run linters
	cd $(BACKEND_DIR) && go fmt ./... && go vet ./...
	cd $(FRONTEND_DIR) && npm run lint

install-tools: ## Install development tools
	go install github.com/cosmtrek/air@latest
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	go install github.com/swaggo/swag/cmd/swag@latest

swagger: ## Generate Swagger documentation
	cd $(BACKEND_DIR) && swag init -g cmd/server/main.go