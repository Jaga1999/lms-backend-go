# Tests Directory Structure

This directory contains all tests for the LMS backend application.

## Structure

```
tests/
├── unit/                    # Unit tests for services, utilities
│   ├── otp_service_test.go
│   ├── token_service_test.go
│   ├── cache_service_test.go
│   ├── password_reset_service_test.go
│   ├── auth_service_test.go
│   ├── course_service_test.go
│   ├── enrollment_service_test.go
│   ├── cloudinary_service_test.go
│   ├── email_service_test.go
│   ├── jwt_test.go
│   ├── password_test.go
│   ├── response_test.go
│   └── validation_test.go
├── integration/             # Integration tests with database
│   ├── auth_integration_test.go
│   ├── course_integration_test.go
│   └── enrollment_integration_test.go
├── middleware/              # Middleware tests
│   ├── auth_test.go
│   ├── rbac_test.go
│   ├── rate_limit_test.go
│   └── recovery_test.go
├── handler/                 # Handler tests
│   ├── auth_handler_test.go
│   ├── course_handler_test.go
│   ├── enrollment_handler_test.go
│   └── password_reset_handler_test.go
└── testutil/                # Test utilities and helpers
    ├── db.go                # Database setup/teardown
    ├── fixtures.go          # Test data fixtures
    └── mocks.go             # Mock objects
```

## Running Tests

### All Tests
```bash
go test ./tests/...
```

### Unit Tests Only
```bash
go test ./tests/unit/...
```

### Integration Tests Only
```bash
# Start test database first
docker-compose -f docker-compose.test.yml up -d

# Run integration tests
go test ./tests/integration/...

# Stop test database
docker-compose -f docker-compose.test.yml down
```

### Specific Test
```bash
go test ./tests/unit -run TestOTPService_GenerateOTP
```

### With Coverage
```bash
go test ./tests/... -cover
go test ./tests/... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Verbose Output
```bash
go test ./tests/... -v
```

## Test Database Setup

Integration tests require a test database. Use the provided Docker Compose file:

```bash
# Start test database
docker-compose -f docker-compose.test.yml up -d

# Check health
docker-compose -f docker-compose.test.yml ps

# View logs
docker-compose -f docker-compose.test.yml logs

# Stop and clean
docker-compose -f docker-compose.test.yml down -v
```

## Writing Tests

### Unit Test Example
```go
func TestServiceMethod(t *testing.T) {
    // Setup
    service := NewService()
    
    t.Run("Success Case", func(t *testing.T) {
        result, err := service.Method()
        assert.NoError(t, err)
        assert.NotNil(t, result)
    })
    
    t.Run("Error Case", func(t *testing.T) {
        result, err := service.Method()
        assert.Error(t, err)
    })
}
```

### Integration Test Example
```go
func TestIntegration(t *testing.T) {
    // Setup test database
    testDB := testutil.SetupTestDB(t)
    defer testDB.TeardownTestDB(t)
    
    // Clean tables before test
    testDB.CleanupTables(t)
    
    // Run test
    // ...
}
```

## Test Coverage Goals

- **Unit Tests**: 80%+ coverage
- **Integration Tests**: All critical paths
- **Edge Cases**: All identified scenarios
- **Error Handling**: All error paths tested
