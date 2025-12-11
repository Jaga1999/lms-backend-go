# Environment Configuration Guide

This document explains all environment variables used in the LMS Backend application.

---

## Environment Files

- `.env.example` - Template with all available variables
- `.env` - Development environment (git-ignored)
- `.env.prod` - Production environment (git-ignored)

**⚠️ Never commit `.env` or `.env.prod` files to version control!**

---

## Quick Start

```bash
# Copy example file
cp .env.example .env

# Edit with your values
# Update JWT_SECRET for production!
```

---

## Environment Variables

### Application Settings

#### `APP_ENV`
**Description:** Application environment mode

**Values:**
- `development` - Development mode with debug logging
- `production` - Production mode with optimized settings
- `test` - Test mode for automated testing

**Default:** `development`

**Example:**
```env
APP_ENV=development
```

#### `APP_PORT`
**Description:** Port the application listens on

**Default:** `8080`

**Example:**
```env
APP_PORT=8080
```

#### `APP_NAME`
**Description:** Application name for logging and monitoring

**Default:** `lms-backend`

**Example:**
```env
APP_NAME=lms-backend
```

---

### Database Configuration

#### `DB_HOST`
**Description:** PostgreSQL database host

**Development:** `localhost` or `postgres-dev` (Docker)
**Production:** Your database server hostname

**Example:**
```env
DB_HOST=postgres-dev
```

#### `DB_PORT`
**Description:** PostgreSQL database port

**Default:** `5432`

**Example:**
```env
DB_PORT=5432
```

#### `DB_USER`
**Description:** PostgreSQL database username

**Default:** `lmsuser`

**Example:**
```env
DB_USER=lmsuser
```

#### `DB_PASSWORD`
**Description:** PostgreSQL database password

**⚠️ Use strong password in production!**

**Example:**
```env
DB_PASSWORD=lmspassword
```

#### `DB_NAME`
**Description:** PostgreSQL database name

**Default:** `lmsdb`

**Example:**
```env
DB_NAME=lmsdb
```

#### `DB_SSLMODE`
**Description:** PostgreSQL SSL mode

**Values:**
- `disable` - No SSL (development only)
- `require` - Require SSL
- `verify-ca` - Verify CA certificate
- `verify-full` - Full verification

**Default:** `disable`

**Example:**
```env
DB_SSLMODE=disable
```

#### `DB_MAX_CONNECTIONS`
**Description:** Maximum number of database connections in pool

**Default:** `100`

**Recommendation:** Set based on your database server capacity

**Example:**
```env
DB_MAX_CONNECTIONS=100
```

#### `DB_MAX_IDLE_CONNECTIONS`
**Description:** Maximum number of idle connections

**Default:** `10`

**Example:**
```env
DB_MAX_IDLE_CONNECTIONS=10
```

#### `DB_CONNECTION_MAX_LIFETIME`
**Description:** Maximum lifetime of a connection (in minutes)

**Default:** `60`

**Example:**
```env
DB_CONNECTION_MAX_LIFETIME=60
```

---

### Redis Configuration

#### `REDIS_HOST`
**Description:** Redis server host

**Development:** `localhost` or `redis-dev` (Docker)

**Example:**
```env
REDIS_HOST=redis-dev
```

#### `REDIS_PORT`
**Description:** Redis server port

**Default:** `6379`

**Example:**
```env
REDIS_PORT=6379
```

#### `REDIS_PASSWORD`
**Description:** Redis password (if authentication enabled)

**Default:** Empty (no password)

**Example:**
```env
REDIS_PASSWORD=
```

#### `REDIS_DB`
**Description:** Redis database number

**Default:** `0`

**Example:**
```env
REDIS_DB=0
```

#### `REDIS_POOL_SIZE`
**Description:** Redis connection pool size

**Default:** `10`

**Example:**
```env
REDIS_POOL_SIZE=10
```

---

### JWT Authentication

#### `JWT_SECRET`
**Description:** Secret key for signing JWT tokens

**⚠️ CRITICAL:** Must be changed in production!
**⚠️ Keep this secret and never commit to version control!**

**Recommendation:** Use a strong random string (at least 32 characters)

**Generate:**
```bash
# Linux/Mac
openssl rand -base64 32

# Windows PowerShell
[Convert]::ToBase64String((1..32 | ForEach-Object { Get-Random -Minimum 0 -Maximum 256 }))
```

**Example:**
```env
JWT_SECRET=your-super-secret-key-change-this-in-production
```

#### `JWT_EXPIRATION`
**Description:** JWT access token expiration time (in hours)

**Default:** `1` (1 hour)

**Recommendation:** 1-24 hours for access tokens

**Example:**
```env
JWT_EXPIRATION=1
```

#### `JWT_REFRESH_EXPIRATION`
**Description:** JWT refresh token expiration time (in hours)

**Default:** `168` (7 days)

**Recommendation:** 7-30 days for refresh tokens

**Example:**
```env
JWT_REFRESH_EXPIRATION=168
```

---

### Email Configuration

#### `SMTP_HOST`
**Description:** SMTP server hostname

**Development:** `mailhog-dev` (Docker)
**Production:** Your SMTP server (e.g., smtp.gmail.com)

**Example:**
```env
SMTP_HOST=mailhog-dev
```

#### `SMTP_PORT`
**Description:** SMTP server port

**Common Ports:**
- `25` - Standard SMTP
- `587` - SMTP with STARTTLS
- `465` - SMTP with SSL
- `1025` - MailHog (development)

**Example:**
```env
SMTP_PORT=1025
```

#### `SMTP_USERNAME`
**Description:** SMTP authentication username

**Example:**
```env
SMTP_USERNAME=
```

#### `SMTP_PASSWORD`
**Description:** SMTP authentication password

**Example:**
```env
SMTP_PASSWORD=
```

#### `SMTP_FROM_EMAIL`
**Description:** Default "from" email address

**Example:**
```env
SMTP_FROM_EMAIL=noreply@lms.com
```

#### `SMTP_FROM_NAME`
**Description:** Default "from" name

**Example:**
```env
SMTP_FROM_NAME=LMS Platform
```

---

### CORS Configuration

#### `CORS_ALLOWED_ORIGINS`
**Description:** Comma-separated list of allowed origins for CORS

**Development:** `http://localhost:3000,http://localhost:8080`
**Production:** Your frontend domain(s)

**Example:**
```env
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8080
```

#### `CORS_ALLOWED_METHODS`
**Description:** Allowed HTTP methods

**Default:** `GET,POST,PUT,DELETE,OPTIONS`

**Example:**
```env
CORS_ALLOWED_METHODS=GET,POST,PUT,DELETE,OPTIONS
```

#### `CORS_ALLOWED_HEADERS`
**Description:** Allowed HTTP headers

**Default:** `Content-Type,Authorization`

**Example:**
```env
CORS_ALLOWED_HEADERS=Content-Type,Authorization
```

---

### Rate Limiting

#### `RATE_LIMIT_REQUESTS`
**Description:** Maximum requests per time window

**Default:** `100`

**Example:**
```env
RATE_LIMIT_REQUESTS=100
```

#### `RATE_LIMIT_WINDOW`
**Description:** Time window for rate limiting (in seconds)

**Default:** `60` (1 minute)

**Example:**
```env
RATE_LIMIT_WINDOW=60
```

---

### Logging

#### `LOG_LEVEL`
**Description:** Logging level

**Values:**
- `debug` - Detailed debugging information
- `info` - General information
- `warn` - Warning messages
- `error` - Error messages only

**Default:** `info`

**Example:**
```env
LOG_LEVEL=info
```

#### `LOG_FORMAT`
**Description:** Log output format

**Values:**
- `json` - JSON format (recommended for production)
- `console` - Human-readable format (development)

**Default:** `json`

**Example:**
```env
LOG_FORMAT=json
```

---

## Example Configurations

### Development (.env)
```env
# Application
APP_ENV=development
APP_PORT=8080
APP_NAME=lms-backend

# Database
DB_HOST=postgres-dev
DB_PORT=5432
DB_USER=lmsuser
DB_PASSWORD=lmspassword
DB_NAME=lmsdb
DB_SSLMODE=disable
DB_MAX_CONNECTIONS=100

# Redis
REDIS_HOST=redis-dev
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_POOL_SIZE=10

# JWT
JWT_SECRET=dev-secret-change-in-production
JWT_EXPIRATION=1
JWT_REFRESH_EXPIRATION=168

# Email (MailHog)
SMTP_HOST=mailhog-dev
SMTP_PORT=1025
SMTP_USERNAME=
SMTP_PASSWORD=
SMTP_FROM_EMAIL=noreply@lms.com
SMTP_FROM_NAME=LMS Platform

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8080
CORS_ALLOWED_METHODS=GET,POST,PUT,DELETE,OPTIONS
CORS_ALLOWED_HEADERS=Content-Type,Authorization

# Rate Limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=60

# Logging
LOG_LEVEL=debug
LOG_FORMAT=console
```

---

## Security Best Practices

1. **Never commit `.env` files** to version control
2. **Use strong passwords** for database and Redis
3. **Generate unique JWT_SECRET** for each environment
4. **Enable SSL/TLS** in production (`DB_SSLMODE=require`)
5. **Restrict CORS origins** to your actual domains
6. **Use environment-specific values** (don't reuse dev credentials)
7. **Rotate secrets regularly** (especially JWT_SECRET)
8. **Use secrets management** in production (AWS Secrets Manager, HashiCorp Vault, etc.)

---

## Troubleshooting

### Application Won't Start
- Check all required variables are set
- Verify database connection details
- Ensure ports are not in use

### Database Connection Failed
- Verify `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`
- Check database is running
- Verify network connectivity

### JWT Token Issues
- Ensure `JWT_SECRET` is set and consistent
- Check `JWT_EXPIRATION` is reasonable
- Verify tokens aren't expired

### Email Not Sending
- Verify SMTP settings
- Check SMTP server is accessible
- Test with MailHog in development
