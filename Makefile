GOCACHE ?= /tmp/go-build
GOLANGCI_LINT ?= golangci-lint
SWAG ?= go run github.com/swaggo/swag/cmd/swag@v1.8.1

.PHONY: fmt fmt-check lint vet build test run logs down ci swagger
.PHONY: postgres-up postgres-stop redis-up redis-stop

fmt: ## Format Go files
	gofmt -w .

fmt-check: ## Check Go formatting
	test -z "$$(gofmt -l .)"

lint: ## Run golangci-lint
	GOCACHE=$(GOCACHE) $(GOLANGCI_LINT) run ./...

vet: ## Run go vet
	GOCACHE=$(GOCACHE) go vet ./...

build: ## Build all packages
	GOCACHE=$(GOCACHE) go build ./...

test: ## Run all Go tests
	GOCACHE=$(GOCACHE) go test ./...

run: ## Build the application image and start all Compose services in the background
	docker compose up --build -d

logs: ## Follow logs from all Compose services
	docker compose logs -f

down: ## Stop and remove Compose containers
	docker compose down

postgres-up: ## Start PostgreSQL and wait until it is healthy
	docker compose up --wait postgres

postgres-stop: ## Stop PostgreSQL
	docker compose stop postgres

redis-up: ## Start Redis and wait until it is healthy
	docker compose up --wait redis

redis-stop: ## Stop Redis
	docker compose stop redis

swagger: ## Regenerate Swagger documentation
	GOCACHE=$(GOCACHE) $(SWAG) init -g main.go -d ./cmd,./internal/handler/http,./internal/dto -o docs

ci: fmt-check lint vet build ## Run all CI checks locally
