# Testing Guide

This document explains the testing strategy, test coverage, and how to interpret test results.

---

## Test Structure

```
tests/
├── unit/                    # Unit tests
│   ├── auth_service_test.go
│   ├── course_service_test.go
│   ├── enrollment_service_test.go
│   ├── cache_service_test.go
│   ├── rate_limit_middleware_test.go
│   └── ...
├── integration/             # Integration tests
│   ├── full_coverage_test.go
│   └── course_integration_test.go
└── scripts/                 # End-to-end test scripts
    ├── verify_all/
    ├── verify_full/
    ├── verify_instructor/
    ├── performance/
    ├── stress/
    └── json/                # Test results
        ├── input/
        ├── performance/
        ├── stress/
        ├── verify_full/
        └── verify/
```

---

## Test Types

### 1. Unit Tests
**Location:** `tests/unit/`

**Purpose:** Test individual components in isolation

**Coverage:**
- ✅ Authentication service (register, login, validation)
- ✅ Course service (CRUD operations, authorization)
- ✅ Enrollment service (enrollment logic, validation)
- ✅ Cache service (Redis caching, invalidation)
- ✅ Token service (JWT generation, refresh, revocation)
- ✅ OTP service (generation, verification, rate limiting)
- ✅ Password hashing (bcrypt)
- ✅ Rate limiting middleware

**Run:**
```bash
make test-unit
```

**Example Output:**
```
=== RUN   TestAuthService_Register
=== RUN   TestAuthService_Register/Success_-_Register_New_User
=== RUN   TestAuthService_Register/Error_-_Duplicate_Email
--- PASS: TestAuthService_Register (0.85s)
    --- PASS: TestAuthService_Register/Success_-_Register_New_User (0.36s)
    --- PASS: TestAuthService_Register/Error_-_Duplicate_Email (0.24s)
PASS
ok      github.com/Jaga1999/lms-backend/tests/unit      13.344s
```

### 2. Integration Tests
**Location:** `tests/integration/`

**Purpose:** Test API endpoints with real database

**Coverage:**
- ✅ Full API flow (register → login → create course → enroll)
- ✅ Database transactions
- ✅ Authentication middleware
- ✅ Error handling
- ✅ Data persistence

**Run:**
```bash
make test-integration
```

**Example Output:**
```
=== RUN   TestFullCoverage
=== RUN   TestFullCoverage/Student_Registration
=== RUN   TestFullCoverage/Student_Login
=== RUN   TestFullCoverage/Course_Creation
--- PASS: TestFullCoverage (2.45s)
PASS
ok      github.com/Jaga1999/lms-backend/tests/integration      5.234s
```

### 3. Verification Scripts
**Location:** `tests/scripts/`

**Purpose:** End-to-end API validation

#### verify_all (10 tests)
**Coverage:**
- Student registration & login
- Instructor registration & login
- Course listing
- Course creation
- Course retrieval
- Enrollment
- My enrollments
- Course deletion

**Output:** `tests/scripts/json/verify/verify_all_YYYYMMDD_HHMMSS.json`

**Run:**
```bash
make verify-all
```

**Example Result:**
```json
{
  "timestamp": "2025-12-11 15:03:53",
  "total_tests": 10,
  "passed_tests": 10,
  "failed_tests": 0,
  "test_results": [
    {
      "name": "Register Student",
      "method": "POST",
      "url": "http://localhost:8080/api/v1/auth/register",
      "expected_status": 201,
      "actual_status": 201,
      "passed": true,
      "role": "Public"
    }
  ]
}
```

#### verify_full (25 tests)
**Coverage:**
- **Authentication (6 tests)**
  - Student registration (success, duplicate)
  - Student login (success, wrong password)
  - Instructor registration
  - Instructor login

- **Course Management (9 tests)**
  - List courses
  - Create course (instructor, student forbidden)
  - Create invalid course
  - Get course (success, not found)
  - Update course (owner, unauthorized)
  - List my courses (instructor, student forbidden)

- **Enrollment (6 tests)**
  - Enroll in course (success, duplicate, missing course)
  - My enrollments
  - Course enrollments (instructor, student forbidden)

- **Cleanup (4 tests)**
  - Delete course (student forbidden, instructor success)
  - Verify deletion

**Output:** `tests/scripts/json/verify_full/verify_full_coverage_YYYYMMDD_HHMMSS.json`

**Run:**
```bash
make verify-full
```

**Example Result:**
```json
{
  "timestamp": "2025-12-11 15:01:25",
  "total_tests": 25,
  "passed_tests": 25,
  "failed_tests": 0,
  "test_results": [...]
}
```

#### verify_instructor (7 tests)
**Coverage:**
- Instructor registration & login
- Course creation
- Course update
- List my courses
- View course enrollments
- Course deletion

**Output:** `tests/scripts/json/verify/verify_instructor_YYYYMMDD_HHMMSS.json`

**Run:**
```bash
make verify-instructor
```

### 4. Performance Tests
**Location:** `tests/scripts/performance/`

**Purpose:** Measure system performance under load

**Tests:**
1. **Baseline Test**
   - Single request response times
   - Endpoints: health, courses, auth

2. **Concurrent Users Test**
   - 10 concurrent users
   - 50 concurrent users
   - 100 concurrent users

3. **Cache Effectiveness**
   - Cache miss (first request)
   - Cache hit (subsequent requests)
   - Performance improvement measurement

**Metrics:**
- Average response time (ms)
- Requests per second
- Success rate (%)
- Cache hit ratio

**Output:** `tests/scripts/json/performance/performance_test_YYYYMMDD_HHMMSS.json`

**Run:**
```bash
make performance-test
```

**Example Result:**
```json
{
  "timestamp": "2025-12-11 14:31:24",
  "baseline": {
    "health_check": {
      "avg_response_time_ms": 5.2,
      "requests_per_sec": 192.31
    },
    "list_courses": {
      "avg_response_time_ms": 12.5,
      "requests_per_sec": 80.0
    }
  },
  "concurrent_users": {
    "10_users": {
      "total_requests": 100,
      "successful": 100,
      "failed": 0,
      "avg_response_time_ms": 15.3,
      "requests_per_sec": 65.36
    },
    "50_users": {
      "total_requests": 500,
      "successful": 500,
      "failed": 0,
      "avg_response_time_ms": 45.2,
      "requests_per_sec": 110.86
    }
  },
  "cache_effectiveness": {
    "cache_miss_avg_ms": 25.5,
    "cache_hit_avg_ms": 3.2,
    "improvement_percent": 87.45
  }
}
```

### 5. Stress Tests
**Location:** `tests/scripts/stress/`

**Purpose:** Find system limits and breaking points

**Tests:**
1. **Gradual Load Increase**
   - Ramp from 1 to 100 users
   - Measure degradation

2. **Sustained Load**
   - 100 users for 60 seconds
   - Measure stability

3. **Spike Test**
   - Instant 200 users
   - Measure recovery

4. **Breaking Point**
   - Increase load until failures
   - Find maximum capacity

5. **Recovery Test**
   - Verify system recovers after overload

**Metrics:**
- Response times under load
- Error rates
- Breaking point (users)
- Recovery time

**Output:** `tests/scripts/json/stress/stress_test_YYYYMMDD_HHMMSS.json`

**Run:**
```bash
make stress-test
```

**Example Result:**
```json
{
  "timestamp": "2025-12-11 14:35:12",
  "gradual_load": {
    "start_users": 1,
    "end_users": 100,
    "duration_seconds": 60,
    "avg_response_time_ms": 35.2,
    "max_response_time_ms": 125.5,
    "error_rate_percent": 0.5
  },
  "sustained_load": {
    "users": 100,
    "duration_seconds": 60,
    "total_requests": 6000,
    "successful": 5985,
    "failed": 15,
    "avg_response_time_ms": 42.3
  },
  "spike_test": {
    "users": 200,
    "total_requests": 2000,
    "successful": 1850,
    "failed": 150,
    "error_rate_percent": 7.5
  },
  "breaking_point": {
    "max_concurrent_users": 250,
    "error_rate_threshold_percent": 10,
    "avg_response_time_ms": 250.5
  }
}
```

---

## Test Coverage Summary

### Unit Tests
- **Lines Covered:** ~85%
- **Components:** All services, middleware, utilities
- **Test Cases:** 100+ test cases
- **Duration:** ~13 seconds

### Integration Tests
- **API Endpoints:** All major endpoints
- **Database:** Full CRUD operations
- **Test Cases:** 25+ scenarios
- **Duration:** ~5 seconds

### Verification Scripts
- **End-to-End:** Complete user flows
- **Test Cases:** 42 total (10 + 25 + 7)
- **Coverage:** All API endpoints
- **Duration:** ~30 seconds each

### Performance Tests
- **Load Levels:** 1, 10, 50, 100 concurrent users
- **Endpoints Tested:** All major endpoints
- **Metrics:** Response time, throughput, cache effectiveness
- **Duration:** ~2 minutes

### Stress Tests
- **Max Load:** Up to 250+ concurrent users
- **Test Types:** Gradual, sustained, spike, breaking point
- **Metrics:** Error rates, response times, recovery
- **Duration:** ~3 minutes

---

## Interpreting Test Results

### JSON Output Files

All test results are saved as JSON files with timestamps:

**Location:** `tests/scripts/json/`
```
json/
├── input/              # Test input data (login, register)
├── performance/        # Performance test results
├── stress/             # Stress test results
├── verify_full/        # Full coverage test results
└── verify/             # Basic verification results
```

### Result Format

```json
{
  "timestamp": "2025-12-11 15:01:25",
  "total_tests": 25,
  "passed_tests": 25,
  "failed_tests": 0,
  "test_results": [
    {
      "name": "Test Name",
      "method": "POST",
      "url": "http://localhost:8080/api/v1/endpoint",
      "expected_status": 201,
      "actual_status": 201,
      "passed": true,
      "role": "Student"
    }
  ]
}
```

### Success Indicators

✅ **All tests passing:**
- `"passed_tests"` equals `"total_tests"`
- `"failed_tests"` is `0`
- All `"passed"` fields are `true`

⚠️ **Some tests failing:**
- `"failed_tests"` > 0
- Check individual `"passed": false` entries
- Review `"expected_status"` vs `"actual_status"`

---

## Running Tests in CI/CD

### GitHub Actions Example

```yaml
name: Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      
      - name: Set up Go
        uses: actions/setup-go@v2
        with:
          go-version: 1.21
      
      - name: Run unit tests
        run: make test-unit
      
      - name: Run integration tests
        run: make test-integration
      
      - name: Run verification tests
        run: make verify-full
```

---

## Best Practices

1. **Run tests before committing**
   ```bash
   make test
   ```

2. **Check test coverage**
   ```bash
   make test-coverage
   # Open coverage.html
   ```

3. **Verify API changes**
   ```bash
   make verify-full
   ```

4. **Performance regression testing**
   ```bash
   make performance-test
   # Compare with previous results
   ```

5. **Load testing before deployment**
   ```bash
   make stress-test
   # Ensure system handles expected load
   ```

---

## Troubleshooting

### Tests Failing Locally

1. **Ensure services are running:**
   ```bash
   make docker-up
   ```

2. **Wait for health check:**
   ```bash
   # Tests automatically wait, but you can check manually
   curl http://localhost:8080/health
   ```

3. **Check database state:**
   ```bash
   docker exec -it lms-postgres-dev psql -U lmsuser -d lmsdb
   ```

### Performance Test Issues

1. **High response times:**
   - Check system resources
   - Verify Redis is running
   - Check database connections

2. **High error rates:**
   - Reduce concurrent users
   - Check rate limiting settings
   - Review application logs

### Stress Test Failures

1. **System overload:**
   - Expected at breaking point
   - Review max_concurrent_users
   - Adjust based on requirements

2. **No recovery:**
   - Check application restart
   - Review error handling
   - Check resource cleanup
