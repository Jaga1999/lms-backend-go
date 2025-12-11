# Test Scripts and Payloads

This directory contains PowerShell verification scripts and JSON payload files for manual API testing.

## PowerShell Scripts

### `verify_all.ps1`
Comprehensive verification script that tests all API endpoints including:
- Authentication (register, login)
- Course management (create, update, delete, list)
- Enrollment operations
- RBAC enforcement

**Usage:**
```powershell
.\verify_all.ps1
```

### `verify_full_coverage.ps1`
Full coverage test script that mirrors the automated integration tests, covering:
- Student and instructor registration
- Login flows
- Course CRUD operations
- Enrollment scenarios
- Email verification (Mailhog)

**Usage:**
```powershell
.\verify_full_coverage.ps1
```

### `verify_instructor.ps1`
Instructor-specific verification script for testing instructor-only features:
- Course creation
- Course publishing
- Viewing instructor courses

**Usage:**
```powershell
.\verify_instructor.ps1
```

## JSON Payload Files

### Authentication Payloads
- `register_user.json` - Student registration payload
- `register_instructor.json` - Instructor registration payload
- `login_user.json` - Student login payload
- `login_instructor.json` - Instructor login payload

### Usage with curl/Invoke-RestMethod
```powershell
# Register a student
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/register" `
  -Method POST `
  -ContentType "application/json" `
  -InFile "register_user.json"

# Login
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/login" `
  -Method POST `
  -ContentType "application/json" `
  -InFile "login_user.json"
```

## Prerequisites

1. **Start the application:**
   ```bash
   docker-compose -f docker/docker-compose.yml up -d
   ```

2. **Ensure services are running:**
   - API: `http://localhost:8080`
   - PostgreSQL: `localhost:5432`
   - Redis: `localhost:6379`
   - Mailhog: `http://localhost:8025` (for email verification)

## Notes

- These scripts are for **manual testing** and **verification** purposes
- Automated tests are located in `tests/unit` and `tests/integration`
- PowerShell scripts require PowerShell 5.1+ or PowerShell Core 7+
- JSON files can be used with any HTTP client (curl, Postman, Insomnia, etc.)
