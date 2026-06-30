.PHONY: help build collector api test vet tidy lambda up down web

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

build: ## Build collector + api binaries into ./bin
	go build -o bin/databased-collector ./cmd/collector
	go build -o bin/databased-api ./cmd/api

collector: ## Run the collector once (uses env: CENTRAL_DB_URL, SOURCES_CONFIG_PATH)
	go run ./cmd/collector

api: ## Run the API server (uses env: CENTRAL_DB_URL, API_ADDR)
	go run ./cmd/api

test: ## Run Go tests
	go test ./...

vet: ## go vet
	go vet ./...

tidy: ## go mod tidy
	go mod tidy

lambda: ## Build the Lambda deployment zip
	./deploy/lambda/build.sh

up: ## Start the full local stack (central + sources + api + collector + web)
	docker compose up --build

down: ## Stop the local stack and remove volumes
	docker compose down -v

web: ## Run the dashboard dev server
	cd web && npm install && npm run dev
