# Makefile Usage Guide

This document explains all available `make` commands and their usage.

## Quick Reference

```bash
make help              # Show all available commands
make dev               # Start development environment
make docker-down       # Stop development environment
make test              # Run all tests
make verify-full       # Run comprehensive API tests
```

---

## Development Commands

### `make dev`
Start the complete development environment with Docker.

**What it does:**
- Builds and starts all Docker containers (PostgreSQL, Redis, MailHog, App)
- Runs database migrations automatically
- Starts the API server on `http://localhost:8080`

**Usage:**
```bash
make dev
```

**Stop the environment:**
```bash
make docker-down
```

### `make run`
Run the application locally (without Docker).

**Prerequisites:**
- PostgreSQL running locally
- Redis running locally
- Environment variables configured

**Usage:**
```bash
make run
```

### `make build`
Build the application binary.

**Output:** `bin/lms-backend`

**Usage:**
```bash
make build
./bin/lms-backend
```

---

## Docker Commands

### `make docker-up`
Start Docker development environment.

**Services started:**
- PostgreSQL (port 5432)
- Redis (port 6379)
- MailHog (port 8025 for UI, 1025 for SMTP)
- LMS Backend API (port 8080)

**Usage:**
```bash
make docker-up
```

### `make docker-down`
Stop and remove all Docker containers.

**Usage:**
```bash
make docker-down
```

### `make docker-test-up`
Start Docker test environment (separate from dev).

**Usage:**
```bash
make docker-test-up
```

### `make docker-test-down`
Stop Docker test environment.

**Usage:**
```bash
make docker-test-down
```

---

## Testing Commands

### `make test`
Run all tests (unit + integration).

**What it does:**
1. Runs all unit tests
2. Starts test Docker environment
3. Runs integration tests
4. Stops test environment

**Usage:**
```bash
make test
```

**Output:** Test results with pass/fail status

### `make test-unit`
Run only unit tests.

**Coverage:** Service layer, middleware, utilities

**Usage:**
```bash
make test-unit
```

### `make test-integration`
Run only integration tests.

**Coverage:** Full API endpoints with database

**Usage:**
```bash
make test-integration
```

### `make test-coverage`
Run tests with coverage report.

**Output:** `coverage.html`

**Usage:**
```bash
make test-coverage
# Open coverage.html in browser
```

---

## Verification Scripts

These are end-to-end API tests that verify the entire system.

### `make verify-all`
Basic verification test covering core functionality.

**Tests:**
- Student & instructor registration
- Authentication
- Course creation
- Enrollment
- Course deletion

**Output:** `tests/scripts/json/verify/verify_all_YYYYMMDD_HHMMSS.json`

**Usage:**
```bash
make verify-all
```

### `make verify-full`
Comprehensive test suite with 25 test cases.

**Tests:**
- Authentication (register, login, duplicates, errors)
- Course management (CRUD operations)
- Authorization (student vs instructor permissions)
- Enrollment operations
- Error handling (404, 403, 400)

**Output:** `tests/scripts/json/verify_full/verify_full_coverage_YYYYMMDD_HHMMSS.json`

**Usage:**
```bash
make verify-full
```

### `make verify-instructor`
Instructor-specific functionality tests.

**Tests:**
- Instructor registration & login
- Course creation and updates
- Listing instructor courses
- Viewing course enrollments
- Course deletion

**Output:** `tests/scripts/json/verify/verify_instructor_YYYYMMDD_HHMMSS.json`

**Usage:**
```bash
make verify-instructor
```

### `make verify`
Run all verification scripts.

**Usage:**
```bash
make verify
```

---

## Performance & Load Testing

### `make performance-test`
Run performance benchmarks.

**Tests:**
- Baseline response times (single requests)
- Concurrent user load (10, 50, 100 users)
- Cache effectiveness (cache miss vs hit)

**Metrics:**
- Average response time
- Requests per second
- Success rate
- Cache hit ratio

**Output:** `tests/scripts/json/performance/performance_test_YYYYMMDD_HHMMSS.json`

**Usage:**
```bash
make performance-test
```

### `make stress-test`
Run stress and load tests.

**Tests:**
- Gradual load increase (1 to 100 users)
- Sustained load (100 users for 60 seconds)
- Spike test (instant 200 users)
- Breaking point detection
- Recovery test

**Metrics:**
- Response times under load
- Error rates
- System breaking point
- Recovery time

**Output:** `tests/scripts/json/stress/stress_test_YYYYMMDD_HHMMSS.json`

**Usage:**
```bash
make stress-test
```

### `make load-test`
Run both performance and stress tests.

**Usage:**
```bash
make load-test
```

---

## Code Quality Commands

### `make lint`
Run code linters.

**Checks:**
- Code style
- Common mistakes
- Best practices

**Usage:**
```bash
make lint
```

### `make fmt`
Format all Go code.

**Usage:**
```bash
make fmt
```

---

## Database Commands

### `make migrate-down`
Rollback database migrations.

**⚠️ Warning:** This will delete data!

**Usage:**
```bash
make migrate-down
```

---

## Utility Commands

### `make clean`
Clean build artifacts.

**Removes:**
- `bin/` directory
- Build cache

**Usage:**
```bash
make clean
```

### `make deps`
Download Go dependencies.

**Usage:**
```bash
make deps
```

### `make help`
Show all available commands with descriptions.

**Usage:**
```bash
make help
```

---

## Common Workflows

### Starting Development
```bash
# Start everything
make dev

# API is now available at http://localhost:8080
# MailHog UI at http://localhost:8025
```

### Running Tests Before Commit
```bash
# Run all tests
make test

# Or run specific tests
make test-unit
make verify-full
```

### Performance Testing
```bash
# Start dev environment
make dev

# Run performance tests
make performance-test

# Check results in tests/scripts/json/performance/
```

### Stopping Everything
```bash
# Stop development environment
make docker-down

# Or stop test environment
make docker-test-down
```

---

## Troubleshooting

### Port Already in Use
If ports 8080, 5432, 6379, or 8025 are in use:
```bash
# Stop all containers
make docker-down

# Check for running containers
docker ps

# Kill specific port (Windows)
netstat -ano | findstr :8080
taskkill /PID <PID> /F
```

### Database Connection Issues
```bash
# Restart Docker environment
make docker-down
make docker-up
```

### Test Failures
```bash
# Clean and restart
make docker-test-down
make docker-down
make test
```

### Build Errors
```bash
# Clean and rebuild
make clean
make build
```
