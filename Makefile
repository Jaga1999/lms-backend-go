.PHONY: help run build test docker-up docker-down migrate-up migrate-down clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the application locally
	go run cmd/api/main.go

build: ## Build the application binary
	go build -o bin/lms-backend cmd/api/main.go

test: ## Run all tests (unit + integration)
	@echo "Running all tests..."
	@$(MAKE) test-unit
	@$(MAKE) test-integration

test-unit: ## Run unit tests only
	@echo "Running unit tests..."
	go test -v ./tests/unit/...

test-integration: ## Run integration tests (starts docker-compose.test.yml)
	@echo "Starting test services..."
	docker-compose -f docker/docker-compose.test.yml up -d
	@echo "Waiting for application to be healthy..."
	@timeout /t 10 /nobreak > nul
	@echo "Running integration tests..."
	go test -v ./tests/integration/...
	@echo "Stopping test services..."
	docker-compose -f docker/docker-compose.test.yml down

test-integration-keep: ## Run integration tests without stopping services
	@echo "Starting test services..."
	docker-compose -f docker/docker-compose.test.yml up -d
	@echo "Waiting for application to be healthy..."
	@timeout /t 10 /nobreak > nul
	@echo "Running integration tests..."
	go test -v ./tests/integration/...

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./tests/...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

docker-up: ## Start Docker development environment
	@echo "Building and starting services..."
	docker-compose -f docker/docker-compose.yml up -d --build
	@echo "Waiting for services to be healthy..."
	@timeout /t 10 /nobreak > nul
	@echo "Running migrations..."
	@docker-compose -f docker/docker-compose.yml exec -T app /root/migrate.sh
	@echo "Development environment ready!"

docker-down: ## Stop Docker development environment
	docker-compose -f docker/docker-compose.yml down

docker-prod-up: ## Start Docker production environment
	docker-compose -f docker/docker-compose.prod.yml up -d

docker-prod-down: ## Stop Docker production environment
	docker-compose -f docker/docker-compose.prod.yml down

# migrate-up: ## Run database migrations up (handled by docker-up)
# 	@echo "Migrations are automatically run by 'make docker-up'"

migrate-down: ## Run database migrations down
	@echo "Rolling back migrations..."
	@for file in $$(ls -r migrations/*down.sql); do \
		echo "Reverting $$file..."; \
		docker exec -i lms-postgres-dev psql -U lmsuser -d lmsdb < $$file; \
	done

clean: ## Clean build artifacts
	rm -rf bin/
	go clean

deps: ## Download dependencies
	go mod download
	go mod tidy

lint: ## Run linter
	golangci-lint run

fmt: ## Format code
	go fmt ./...

dev: docker-up ## Start development environment
	@echo "Development environment is running"
	@echo "API available at http://localhost:8080"

# === VERIFICATION SCRIPTS ===

verify-all: docker-up ## Run verify_all.ps1 script (requires docker-compose up)
	@echo "Waiting for application to be healthy..."
	@timeout /t 10 /nobreak > nul
	@echo "Running verify_all test..."
	@go run tests/scripts/verify_all/main.go

verify-full: docker-up ## Run verify_full_coverage.ps1 script (requires docker-compose up)
	@echo "Waiting for application to be healthy..."
	@timeout /t 10 /nobreak > nul
	@echo "Running verify_full_coverage test..."
	@go run tests/scripts/verify_full/main.go

verify-instructor: docker-up ## Run verify_instructor.ps1 script (requires docker-compose up)
	@echo "Waiting for application to be healthy..."
	@timeout /t 10 /nobreak > nul
	@echo "Running verify_instructor test..."
	@go run tests/scripts/verify_instructor/main.go

verify: verify-all verify-full verify-instructor ## Run all verification scripts
	@echo "All verification scripts completed"

# === PERFORMANCE & STRESS TESTS ===

performance-test: docker-up ## Run performance tests
	@echo "Waiting for application to be healthy..."
	@timeout /t 10 /nobreak > nul
	@echo "Running performance tests..."
	@go run tests/scripts/performance/main.go

stress-test: docker-up ## Run stress tests
	@echo "Waiting for application to be healthy..."
	@timeout /t 10 /nobreak > nul
	@echo "Running stress tests..."
	@go run tests/scripts/stress/main.go

load-test: performance-test stress-test ## Run both performance and stress tests
	@echo "All load tests completed"

# === TEST CLEANUP ===

test-clean: ## Stop and remove test containers
	docker-compose -f docker/docker-compose.test.yml down -v
