# Architecture Documentation

This document provides a comprehensive overview of the LMS Backend architecture, design decisions, and folder structure.

---

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Design Principles](#design-principles)
- [Folder Structure](#folder-structure)
- [Layer Responsibilities](#layer-responsibilities)
- [Data Flow](#data-flow)
- [Design Patterns](#design-patterns)
- [Database Schema](#database-schema)
- [Caching Strategy](#caching-strategy)
- [Security Architecture](#security-architecture)

---

## Architecture Overview

The LMS Backend follows **Clean Architecture** principles with clear separation of concerns across multiple layers.

```
┌─────────────────────────────────────────────────────────┐
│                    HTTP Layer (Gin)                      │
│                  Handlers & Middleware                   │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│                   Service Layer                          │
│              Business Logic & Validation                 │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│                 Repository Layer                         │
│              Data Access & Persistence                   │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│                   Database Layer                         │
│            PostgreSQL + Redis Cache                      │
└─────────────────────────────────────────────────────────┘
```

### Key Characteristics

- **Dependency Inversion**: Inner layers don't depend on outer layers
- **Testability**: Each layer can be tested independently
- **Maintainability**: Clear boundaries make changes easier
- **Scalability**: Layers can be scaled independently

---

## Design Principles

### 1. Clean Architecture
- **Domain-Centric**: Business logic is independent of frameworks
- **Dependency Rule**: Dependencies point inward
- **Interface Segregation**: Small, focused interfaces

### 2. SOLID Principles
- **S**ingle Responsibility: Each component has one reason to change
- **O**pen/Closed: Open for extension, closed for modification
- **L**iskov Substitution**: Interfaces are properly abstracted
- **I**nterface Segregation**: Clients don't depend on unused methods
- **D**ependency Inversion**: Depend on abstractions, not concretions

### 3. DRY (Don't Repeat Yourself)
- Shared utilities in `pkg/` and `internal/util/`
- Reusable middleware
- Common test utilities

### 4. KISS (Keep It Simple, Stupid)
- Clear, readable code
- Avoid over-engineering
- Pragmatic solutions

---

## Folder Structure

```
lms-backend/
│
├── cmd/                          # Application entry points
│   └── api/
│       └── main.go               # Main application entry
│
├── internal/                     # Private application code
│   ├── config/                   # Configuration management
│   │   └── config.go             # Environment config loader
│   │
│   ├── domain/                   # Domain models (entities)
│   │   ├── user.go               # User entity
│   │   ├── course.go             # Course entity
│   │   ├── enrollment.go         # Enrollment entity
│   │   ├── lesson.go             # Lesson entity
│   │   ├── progress.go           # Progress entity
│   │   └── errors.go             # Domain errors
│   │
│   ├── repository/               # Data access interfaces
│   │   ├── user_repository.go    # User data interface
│   │   ├── course_repository.go  # Course data interface
│   │   └── postgres/             # PostgreSQL implementations
│   │       ├── user_repo.go
│   │       ├── course_repo.go
│   │       ├── enrollment_repo.go
│   │       ├── lesson_repo.go
│   │       └── progress_repo.go
│   │
│   ├── service/                  # Business logic layer
│   │   ├── auth_service.go       # Authentication logic
│   │   ├── course_service.go     # Course business logic
│   │   ├── enrollment_service.go # Enrollment logic
│   │   ├── token_service.go      # JWT token management
│   │   ├── otp_service.go        # OTP generation/validation
│   │   └── email_service.go      # Email sending
│   │
│   ├── handler/                  # HTTP handlers (controllers)
│   │   ├── auth_handler.go       # Auth endpoints
│   │   ├── course_handler.go     # Course endpoints
│   │   ├── enrollment_handler.go # Enrollment endpoints
│   │   ├── user_handler.go       # User endpoints
│   │   └── health_handler.go     # Health check
│   │
│   ├── middleware/               # HTTP middleware
│   │   ├── auth.go               # JWT authentication
│   │   ├── cors.go               # CORS handling
│   │   ├── rate_limit.go         # Rate limiting
│   │   ├── logger.go             # Request logging
│   │   └── recovery.go           # Panic recovery
│   │
│   └── util/                     # Internal utilities
│       ├── response.go           # HTTP response helpers
│       ├── validator.go          # Input validation
│       └── pagination.go         # Pagination helpers
│
├── pkg/                          # Public libraries
│   ├── cache/                    # Caching utilities
│   │   └── redis.go              # Redis cache implementation
│   │
│   └── logger/                   # Logging package
│       └── logger.go             # Zap logger wrapper
│
├── tests/                        # Test files
│   ├── unit/                     # Unit tests
│   │   ├── auth_service_test.go
│   │   ├── course_service_test.go
│   │   ├── cache_service_test.go
│   │   └── rate_limit_middleware_test.go
│   │
│   ├── integration/              # Integration tests
│   │   ├── full_coverage_test.go
│   │   └── course_integration_test.go
│   │
│   └── scripts/                  # E2E test scripts
│       ├── verify_all/
│       ├── verify_full/
│       ├── verify_instructor/
│       ├── performance/
│       ├── stress/
│       └── testutil/             # Shared test utilities
│
├── migrations/                   # Database migrations
│   ├── 000001_create_users_table.up.sql
│   ├── 000001_create_users_table.down.sql
│   ├── 000002_create_courses_table.up.sql
│   └── ...
│
├── docker/                       # Docker configuration
│   ├── Dockerfile                # Multi-stage build
│   ├── docker-compose.yml        # Development environment
│   ├── docker-compose.test.yml   # Test environment
│   ├── docker-compose.prod.yml   # Production environment
│   └── migrate.sh                # Migration script
│
├── .env.example                  # Environment template
├── Makefile                      # Build commands
├── go.mod                        # Go modules
├── go.sum                        # Dependency checksums
│
└── docs/                         # Documentation
    ├── API.md                    # API documentation
    ├── MAKEFILE.md               # Makefile guide
    ├── TESTING.md                # Testing guide
    ├── ENV.md                    # Environment guide
    └── ARCHITECTURE.md           # This file
```

---

## Layer Responsibilities

### 1. Domain Layer (`internal/domain/`)

**Purpose**: Core business entities and rules

**Responsibilities**:
- Define business entities (User, Course, Enrollment, etc.)
- Define domain-specific errors
- No dependencies on other layers
- Pure Go structs with business rules

**Example**:
```go
type Course struct {
    ID          int
    Title       string
    Description string
    Level       string
    Category    string
    // ... other fields
}
```

### 2. Repository Layer (`internal/repository/`)

**Purpose**: Data access abstraction

**Responsibilities**:
- Define data access interfaces
- Implement database operations
- Handle database-specific logic
- Return domain entities

**Example**:
```go
type CourseRepository interface {
    Create(course *domain.Course) error
    GetByID(id int) (*domain.Course, error)
    Update(course *domain.Course) error
    Delete(id int) error
}
```

### 3. Service Layer (`internal/service/`)

**Purpose**: Business logic implementation

**Responsibilities**:
- Implement business rules
- Coordinate between repositories
- Handle transactions
- Validate business constraints
- Cache management

**Example**:
```go
type CourseService struct {
    repo  repository.CourseRepository
    cache cache.CacheService
}

func (s *CourseService) CreateCourse(req *CreateCourseRequest) error {
    // Business logic
    // Validation
    // Repository calls
    // Cache invalidation
}
```

### 4. Handler Layer (`internal/handler/`)

**Purpose**: HTTP request/response handling

**Responsibilities**:
- Parse HTTP requests
- Call service layer
- Format HTTP responses
- Handle HTTP-specific errors
- Request validation

**Example**:
```go
func (h *CourseHandler) CreateCourse(c *gin.Context) {
    var req CreateCourseRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        util.RespondError(c, 400, "VALIDATION_ERROR", err.Error())
        return
    }
    
    course, err := h.service.CreateCourse(&req)
    util.RespondSuccess(c, 201, course)
}
```

### 5. Middleware Layer (`internal/middleware/`)

**Purpose**: Cross-cutting concerns

**Responsibilities**:
- Authentication/Authorization
- Request logging
- Rate limiting
- CORS handling
- Panic recovery

---

## Data Flow

### Request Flow

```
1. HTTP Request
   ↓
2. Middleware Chain
   - CORS
   - Logging
   - Rate Limiting
   - Authentication (if required)
   ↓
3. Handler
   - Parse request
   - Validate input
   ↓
4. Service
   - Business logic
   - Validation
   - Check cache
   ↓
5. Repository
   - Database query
   ↓
6. Database
   - Execute query
   ↓
7. Response (reverse flow)
   - Repository → Service → Handler
   - Format response
   - Send to client
```

### Example: Create Course Flow

```
POST /api/v1/courses
↓
[Middleware] CORS → Logger → Rate Limit → Auth
↓
[Handler] CourseHandler.CreateCourse()
  - Parse JSON body
  - Validate request
↓
[Service] CourseService.CreateCourse()
  - Check user is instructor
  - Validate business rules
  - Create course entity
↓
[Repository] CourseRepository.Create()
  - Insert into database
↓
[Cache] Invalidate course lists
↓
[Response] 201 Created with course data
```

---

## Design Patterns

### 1. Repository Pattern
- Abstracts data access
- Allows easy testing with mocks
- Database-agnostic business logic

### 2. Dependency Injection
- Constructor injection for services
- Easier testing and flexibility
- Loose coupling

### 3. Middleware Pattern
- Chain of responsibility
- Cross-cutting concerns
- Reusable components

### 4. Factory Pattern
- Service creation
- Configuration initialization
- Database connection setup

### 5. Cache-Aside Pattern
- Check cache first
- On miss, load from database
- Update cache
- Invalidate on updates

---

## Database Schema

### Core Tables

#### users
```sql
- id (PK)
- email (unique)
- password_hash
- name
- role (student/instructor/admin)
- is_active
- created_at
- updated_at
```

#### courses
```sql
- id (PK)
- title
- description
- instructor_id (FK → users)
- level
- category
- duration
- is_published
- created_at
- updated_at
```

#### enrollments
```sql
- id (PK)
- student_id (FK → users)
- course_id (FK → courses)
- enrolled_at
- completed_at
- progress_percent
```

#### lessons
```sql
- id (PK)
- course_id (FK → courses)
- title
- content
- order_index
- duration
- created_at
```

#### progress
```sql
- id (PK)
- enrollment_id (FK → enrollments)
- lesson_id (FK → lessons)
- completed
- completed_at
```

### Indexes

- `users.email` - Unique index for login
- `courses.instructor_id` - For instructor queries
- `courses.is_published` - For public course lists
- `enrollments.student_id` - For student enrollments
- `enrollments.course_id` - For course enrollments
- `lessons.course_id` - For course lessons

---

## Caching Strategy

### What We Cache

1. **Course Details** - Individual course data
2. **Course Lists** - Paginated course lists
3. **User Sessions** - JWT refresh tokens
4. **OTP Codes** - Temporary verification codes

### Cache Keys

```
course:{id}                    # Individual course
courses:list:{page}:{limit}    # Course list
user:session:{user_id}         # User session
otp:{email}:{purpose}          # OTP code
```

### Cache Invalidation

- **On Update**: Invalidate specific item + related lists
- **On Delete**: Invalidate specific item + related lists
- **TTL**: 1 hour for most data, 5 minutes for OTPs

### Cache-Aside Pattern

```go
// 1. Check cache
if cached, err := cache.Get(key); err == nil {
    return cached
}

// 2. Load from database
data, err := repo.GetByID(id)

// 3. Update cache
cache.Set(key, data, ttl)

return data
```

---

## Security Architecture

### Authentication Flow

```
1. User registers → Password hashed with bcrypt
2. User logs in → Credentials verified
3. Generate JWT access token (1 hour)
4. Generate refresh token (7 days)
5. Store refresh token in Redis
6. Return both tokens to client
```

### Authorization

- **Role-Based Access Control (RBAC)**
- Roles: Admin, Instructor, Student
- Middleware checks JWT claims
- Service layer enforces business rules

### Security Measures

1. **Password Security**
   - Bcrypt hashing (cost 12)
   - Minimum length requirements
   - Complexity validation

2. **Token Security**
   - JWT with HS256
   - Short-lived access tokens
   - Refresh token rotation
   - Token revocation support

3. **API Security**
   - Rate limiting (100 req/min)
   - CORS configuration
   - Input validation
   - SQL injection prevention

4. **Data Security**
   - Encrypted connections (SSL/TLS)
   - Environment-based secrets
   - No sensitive data in logs

---

## Scalability Considerations

### Horizontal Scaling

- **Stateless API**: No session state in application
- **Load Balancer**: Distribute requests across instances
- **Shared Cache**: Redis for session storage
- **Database Pooling**: Reuse connections efficiently

### Performance Optimizations

1. **Database**
   - Connection pooling (100 connections)
   - Indexed queries
   - Pagination for large datasets

2. **Caching**
   - Redis for frequently accessed data
   - Cache-aside pattern
   - Intelligent invalidation

3. **Concurrency**
   - Goroutines for async operations
   - Non-blocking I/O
   - Efficient resource usage

4. **Monitoring**
   - Health check endpoints
   - Structured logging
   - Performance metrics

---

## Future Enhancements

### Planned Features

- [ ] GraphQL API support
- [ ] WebSocket for real-time updates
- [ ] File upload service (S3 integration)
- [ ] Advanced analytics and reporting
- [ ] Multi-tenancy support
- [ ] Microservices architecture

### Technical Improvements

- [ ] Distributed tracing (Jaeger)
- [ ] Metrics collection (Prometheus)
- [ ] API versioning strategy
- [ ] Event-driven architecture
- [ ] CQRS pattern for complex queries

---

## Conclusion

This architecture provides a solid foundation for a scalable, maintainable LMS backend. The clean separation of concerns, comprehensive testing, and production-ready features make it suitable for real-world deployment.

For specific implementation details, refer to the code and inline documentation.
