GOCACHE ?= /tmp/go-build
GOLANGCI_LINT ?= golangci-lint
COURSE_DIR ?= $(HOME)/.cache/go-courses/course
SWAG ?= go run github.com/swaggo/swag/cmd/swag@v1.8.1

.PHONY: fmt fmt-check lint grade vet build run ci swagger
.PHONY: databases-up databases-stop postgres-up postgres-stop redis-up redis-stop

fmt: ## Format Go files
	gofmt -w .

fmt-check: ## Check Go formatting
	test -z "$$(gofmt -l .)"

lint: ## Run golangci-lint
	GOCACHE=$(GOCACHE) $(GOLANGCI_LINT) run ./...

grade: ## Run course acceptance tests for the homework specified by TASK
	@test -n "$(TASK)" || { echo "Usage: make grade TASK=<number>"; exit 1; }
	@if [ ! -f "$(COURSE_DIR)/autotests/scripts/ci.py" ]; then \
		mkdir -p "$$(dirname "$(COURSE_DIR)")" && \
		git clone --depth 1 --branch main https://github.com/vacmannnn/go-courses.git "$(COURSE_DIR)"; \
	fi
	GOFLAGS="$(GOFLAGS) -buildvcs=false" GOCACHE=$(GOCACHE) python3 "$(COURSE_DIR)/autotests/scripts/ci.py" --repo "$(CURDIR)" --task "$(TASK)"

vet: ## Run go vet
	GOCACHE=$(GOCACHE) go vet ./...

build: ## Build all packages
	GOCACHE=$(GOCACHE) go build ./...

run: databases-up ## Start PostgreSQL and Redis, then run the application
	GOCACHE=$(GOCACHE) go run ./cmd

databases-up: ## Start PostgreSQL and Redis and wait until both are healthy
	docker compose up --wait postgres redis

databases-stop: ## Stop PostgreSQL and Redis
	docker compose stop postgres redis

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
