# Docker Configuration Guide

This document explains the Docker setup, images, and compose files used in the LMS Backend project.

---

## Docker Files Overview

```
docker/
├── Dockerfile              # Multi-stage build for production
├── docker-compose.yml      # Development environment
├── docker-compose.test.yml # Test environment
├── docker-compose.prod.yml # Production environment
└── migrate.sh              # Database migration script
```

---

## Dockerfile

**Location:** `docker/Dockerfile`

### Multi-Stage Build

The Dockerfile uses a multi-stage build to create optimized production images:

#### Stage 1: Builder
```dockerfile
FROM golang:1.25-alpine AS builder
```

**Purpose:** Compile the Go application

**Steps:**
1. Install build dependencies (git)
2. Copy Go modules and download dependencies
3. Copy source code
4. Build static binary with CGO disabled

**Output:** `/app/main` executable

#### Stage 2: Production
```dockerfile
FROM alpine:latest
```

**Purpose:** Create minimal runtime image

**Steps:**
1. Install runtime dependencies (ca-certificates, postgresql-client)
2. Copy compiled binary from builder
3. Copy migrations and scripts
4. Set executable permissions
5. Expose port 8080

**Final Image Size:** ~20MB (compared to ~800MB with full Go image)

### Key Features

- **Static Binary:** CGO disabled for portability
- **Minimal Base:** Alpine Linux for small image size
- **Security:** Non-root user, minimal attack surface
- **Migrations:** Included in image for deployment
- **Health Checks:** Built-in health endpoint

---

## Docker Compose Files

### 1. Development Environment

**File:** `docker/docker-compose.yml`

**Services:**

#### PostgreSQL Database
```yaml
postgres-dev:
  image: postgres:15-alpine
  ports: 5432:5432
  environment:
    - POSTGRES_USER=lmsuser
    - POSTGRES_PASSWORD=lmspassword
    - POSTGRES_DB=lmsdb
  volumes:
    - postgres_data_dev:/var/lib/postgresql/data
```

**Purpose:** Development database with persistent storage

**Access:**
- Host: `localhost:5432`
- User: `lmsuser`
- Password: `lmspassword`
- Database: `lmsdb`

#### Redis Cache
```yaml
redis-dev:
  image: redis:7-alpine
  ports: 6379:6379
  volumes:
    - redis_data_dev:/data
```

**Purpose:** Caching layer for improved performance

**Access:**
- Host: `localhost:6379`
- No password (development only)

#### MailHog
```yaml
mailhog-dev:
  image: mailhog/mailhog:latest
  ports:
    - "1025:1025"  # SMTP
    - "8025:8025"  # Web UI
```

**Purpose:** Email testing and debugging

**Access:**
- SMTP: `localhost:1025`
- Web UI: `http://localhost:8025`

#### Application
```yaml
app-dev:
  build:
    context: ..
    dockerfile: docker/Dockerfile
  ports: 8080:8080
  environment:
    - APP_ENV=development
    - DB_HOST=postgres-dev
    - REDIS_HOST=redis-dev
    - SMTP_HOST=mailhog-dev
  depends_on:
    postgres-dev:
      condition: service_healthy
    redis-dev:
      condition: service_healthy
```

**Purpose:** Main application container

**Features:**
- Auto-restart on failure
- Health checks
- Automatic migrations on startup
- Hot-reload (with volume mounts)

**Access:**
- API: `http://localhost:8080`
- Health: `http://localhost:8080/health`

### 2. Test Environment

**File:** `docker/docker-compose.test.yml`

**Differences from Development:**
- Separate network (`lms-network-test`)
- Separate volumes (`postgres-test-data`, `redis-test-data`)
- No port conflicts with dev environment
- Isolated for parallel testing

**Services:**
- `postgres-test` (port 5433)
- `redis-test` (port 6380)
- `mailhog-test` (ports 1026, 8026)

**Usage:**
```bash
# Start test environment
make docker-test-up

# Run tests
make test-integration

# Stop test environment
make docker-test-down
```

### 3. Production Environment

**File:** `docker/docker-compose.prod.yml`

**Production Optimizations:**

#### Resource Limits
```yaml
deploy:
  resources:
    limits:
      cpus: '2'
      memory: 2G
    reservations:
      cpus: '1'
      memory: 1G
```

#### Security
- No exposed ports (use reverse proxy)
- Environment variables from `.env.prod`
- Secrets management
- Read-only root filesystem

#### High Availability
- Restart policy: `always`
- Health checks with retries
- Graceful shutdown

**Usage:**
```bash
# Start production
make docker-prod-up

# Stop production
make docker-prod-down
```

---

## Volumes

### Development Volumes
- `postgres_data_dev` - PostgreSQL data persistence
- `redis_data_dev` - Redis data persistence

### Test Volumes
- `postgres_test_data` - Test database data
- `redis_test_data` - Test cache data

**Note:** Volumes persist data between container restarts

**Clean volumes:**
```bash
# Remove all volumes (⚠️ deletes data)
docker-compose -f docker/docker-compose.yml down -v
```

---

## Networks

### Development Network
- Name: `lms-network`
- Driver: `bridge`
- Enables service-to-service communication

### Service Discovery
Services can communicate using service names:
- `postgres-dev` → PostgreSQL
- `redis-dev` → Redis
- `mailhog-dev` → MailHog

Example connection string:
```
postgres://lmsuser:lmspassword@postgres-dev:5432/lmsdb
```

---

## Health Checks

### PostgreSQL
```yaml
healthcheck:
  test: ["CMD-SHELL", "pg_isready -U lmsuser"]
  interval: 10s
  timeout: 5s
  retries: 5
```

### Redis
```yaml
healthcheck:
  test: ["CMD", "redis-cli", "ping"]
  interval: 10s
  timeout: 5s
  retries: 5
```

### Application
```yaml
healthcheck:
  test: ["CMD", "wget", "--spider", "http://localhost:8080/health"]
  interval: 30s
  timeout: 10s
  retries: 3
```

---

## Migration Script

**File:** `docker/migrate.sh`

**Purpose:** Automatically run database migrations on container startup

**Process:**
1. Wait for PostgreSQL to be ready
2. Check for existing migrations table
3. Apply new migrations only
4. Skip already-applied migrations
5. Report success/failure

**Migrations Location:** `/root/migrations/` in container

---

## Common Commands

### Development
```bash
# Start all services
make dev

# View logs
docker-compose -f docker/docker-compose.yml logs -f

# View specific service logs
docker-compose -f docker/docker-compose.yml logs -f app

# Restart a service
docker-compose -f docker/docker-compose.yml restart app

# Execute command in container
docker-compose -f docker/docker-compose.yml exec app sh

# Access database
docker exec -it lms-postgres-dev psql -U lmsuser -d lmsdb
```

### Cleanup
```bash
# Stop all services
make docker-down

# Remove containers and networks
docker-compose -f docker/docker-compose.yml down

# Remove containers, networks, and volumes
docker-compose -f docker/docker-compose.yml down -v

# Remove images
docker-compose -f docker/docker-compose.yml down --rmi all
```

### Debugging
```bash
# Check container status
docker ps

# Inspect container
docker inspect lms-app-dev

# View container resource usage
docker stats

# Check networks
docker network ls
docker network inspect lms_backend_dev_lms-network
```

---

## Best Practices

### Development
1. **Use named volumes** for data persistence
2. **Mount source code** for hot-reload (if needed)
3. **Use health checks** to ensure services are ready
4. **Separate networks** for dev and test environments

### Production
1. **Use specific image tags** (not `latest`)
2. **Set resource limits** to prevent resource exhaustion
3. **Use secrets** for sensitive data
4. **Enable logging** to external service
5. **Use reverse proxy** (nginx, traefik) for SSL/TLS
6. **Regular backups** of volumes

### Security
1. **Don't expose unnecessary ports**
2. **Use non-root users** in containers
3. **Keep images updated** for security patches
4. **Scan images** for vulnerabilities
5. **Use `.dockerignore`** to exclude sensitive files

---

## Troubleshooting

### Container Won't Start
```bash
# Check logs
docker-compose -f docker/docker-compose.yml logs app

# Check if port is in use
netstat -ano | findstr :8080

# Rebuild image
docker-compose -f docker/docker-compose.yml build --no-cache app
```

### Database Connection Issues
```bash
# Verify PostgreSQL is running
docker ps | findstr postgres

# Check PostgreSQL logs
docker-compose -f docker/docker-compose.yml logs postgres-dev

# Test connection
docker exec -it lms-postgres-dev psql -U lmsuser -d lmsdb -c "SELECT 1;"
```

### Migration Failures
```bash
# Check migration logs
docker-compose -f docker/docker-compose.yml logs app | findstr migration

# Manually run migrations
docker exec -it lms-app-dev /root/migrate.sh

# Reset database (⚠️ deletes data)
docker-compose -f docker/docker-compose.yml down -v
docker-compose -f docker/docker-compose.yml up -d
```

### Performance Issues
```bash
# Check resource usage
docker stats

# Increase resource limits in docker-compose.yml
# Restart services
docker-compose -f docker/docker-compose.yml restart
```
