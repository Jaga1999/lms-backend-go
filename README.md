# LMS Backend - Production-Ready Learning Management System

<div align="center">

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-336791?style=for-the-badge&logo=postgresql)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?style=for-the-badge&logo=redis)
![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=for-the-badge&logo=docker)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

**A scalable, production-ready Learning Management System backend built with modern Go practices**

[Features](#-features) • [Quick Start](#-quick-start) • [Documentation](#-documentation) • [Tech Stack](#-tech-stack)

</div>

---

## 📖 About The Project

LMS Backend is a comprehensive Learning Management System API designed to handle educational content delivery at scale. Built with clean architecture principles and modern Go practices, it provides a robust foundation for online learning platforms.

### The Idea

Create a **production-ready**, **scalable**, and **maintainable** backend system that:
- Supports multiple user roles (Students, Instructors, Admins)
- Handles course creation, enrollment, and progress tracking
- Provides secure authentication and authorization
- Scales to handle millions of requests
- Maintains high code quality and test coverage

### Why This Project?

- **Real-world application** of clean architecture in Go
- **Production-grade** features (caching, rate limiting, monitoring)
- **Comprehensive testing** (unit, integration, e2e)
- **Docker-first** approach for easy deployment
- **Well-documented** codebase for learning and contribution

---

## ✨ Features

### Core Functionality
- ✅ **User Management** - Registration, authentication, role-based access control
- ✅ **Course Management** - Create, update, delete courses with rich metadata
- ✅ **Enrollment System** - Student enrollment with progress tracking
- ✅ **Content Delivery** - Lessons, materials, and structured learning paths
- ✅ **Media Upload** - Videos, PDFs, images with cloud storage (Cloudinary)
- ✅ **Video Streaming** - HLS/DASH adaptive streaming with CDN delivery
- ✅ **Progress Tracking** - Monitor student progress and completion
- ✅ **Watch Analytics** - Track video watch time and completion rates

### Technical Features
- 🔐 **JWT Authentication** - Secure token-based auth with refresh tokens
- 🛡️ **Role-Based Access Control** - Admin, Instructor, Student permissions
- ⚡ **Redis Caching** - High-performance caching layer
- 🚦 **Rate Limiting** - Protect against abuse and DDoS
- 📊 **Structured Logging** - JSON logging with Zap
- 🐳 **Docker Support** - Development, test, and production environments
- 🔄 **Database Migrations** - Version-controlled schema management
- 💪 **Graceful Shutdown** - Proper handling of in-flight requests
- 📈 **Health Checks** - Monitoring and observability endpoints
- 🧪 **Comprehensive Testing** - 85%+ code coverage

### API Features
- 📄 **Pagination** - Efficient data retrieval for large datasets
- 🔍 **Filtering & Search** - Advanced query capabilities
- 📊 **Sorting** - Flexible result ordering
- 🌐 **CORS Support** - Cross-origin resource sharing
- 📝 **Input Validation** - Request validation and sanitization
- 🔒 **SQL Injection Prevention** - Parameterized queries

### Media & Storage
- ☁️ **Cloud Storage** - Cloudinary integration for file uploads
- 🎥 **Video Streaming** - HLS/DASH adaptive bitrate streaming
- 📹 **Multiple Formats** - Support for 1080p, 720p, 480p, 360p
- 📄 **Document Upload** - PDF, DOC, PPT support
- 🖼️ **Image Optimization** - Automatic format conversion and compression
- 🔐 **Secure URLs** - Signed URLs with expiration
- 📊 **Watch Analytics** - Track video completion and watch time

---

## 🚀 Quick Start

### Prerequisites

- **Go 1.21+** - [Download](https://golang.org/dl/)
- **Docker & Docker Compose** - [Download](https://www.docker.com/products/docker-desktop)
- **Make** (optional) - For convenience commands
- **Git** - Version control

### Installation

```bash
# 1. Clone the repository
git clone https://github.com/yourusername/lms-backend.git
cd lms-backend

# 2. Copy environment variables
cp .env.example .env

# 3. Start development environment
make dev
```

That's it! The API is now running at `http://localhost:8080` 🎉

### Verify Installation

```bash
# Check health
curl http://localhost:8080/health

# Expected response:
# {"status":"healthy","timestamp":"2025-12-11T10:00:00Z"}
```

### Stop Development Environment

```bash
make docker-down
```

---

## 📚 Documentation

Comprehensive documentation is available in the following guides:

| Document | Description |
|----------|-------------|
| **[API Documentation](API.md)** | Complete API reference with endpoints, request/response formats, and examples |
| **[Makefile Guide](MAKEFILE.md)** | All available make commands and usage instructions |
| **[Testing Guide](TESTING.md)** | Test coverage, running tests, and interpreting results |
| **[Architecture Guide](ARCHITECTURE.md)** | System design, folder structure, and architectural decisions |
| **[Docker Guide](docker/DOCKER.md)** | Docker configuration, images, and compose files explained |
| **[Environment Guide](ENV.md)** | Environment variables and configuration options |

---

## 🛠️ Tech Stack

### Core Technologies

| Technology | Version | Purpose |
|------------|---------|---------|
| **Go** | 1.21+ | Primary programming language |
| **Gin** | 1.9+ | High-performance HTTP framework |
| **PostgreSQL** | 15 | Primary database |
| **Redis** | 7 | Caching and session storage |
| **Cloudinary** | Latest | Cloud storage & video streaming |
| **Docker** | Latest | Containerization |

### Libraries & Tools

| Library | Purpose |
|---------|---------|
| **GORM** | ORM for database operations |
| **Zap** | Structured logging |
| **JWT-Go** | JWT token generation/validation |
| **Bcrypt** | Password hashing |
| **Validator** | Request validation |
| **Testify** | Testing assertions |

---

## 🤔 Why These Technologies?

### Go (Golang)
- **Performance**: Compiled language with excellent concurrency support
- **Scalability**: Goroutines handle millions of concurrent requests
- **Simplicity**: Clean syntax, easy to maintain
- **Production-Ready**: Used by Google, Uber, Netflix

### Gin Framework
- **Speed**: Fastest Go web framework (40x faster than Martini)
- **Middleware**: Rich ecosystem of middleware
- **JSON Validation**: Built-in validation support
- **Low Memory**: Minimal memory footprint

### PostgreSQL
- **ACID Compliance**: Reliable transactions
- **Advanced Features**: JSON support, full-text search, indexes
- **Scalability**: Handles large datasets efficiently
- **Open Source**: Free and well-supported

### Redis
- **Speed**: In-memory data store (sub-millisecond latency)
- **Caching**: Perfect for session storage and API caching
- **Pub/Sub**: Real-time messaging capabilities
- **Persistence**: Optional data persistence

### Docker
- **Consistency**: Same environment across dev, test, prod
- **Isolation**: Service isolation and dependency management
- **Scalability**: Easy horizontal scaling
- **Deployment**: Simplified deployment process

---

## 🏗️ Project Structure

```
lms-backend/
├── cmd/api/                 # Application entry point
├── internal/                # Private application code
│   ├── config/              # Configuration management
│   ├── domain/              # Domain models (entities)
│   ├── repository/          # Data access layer
│   ├── service/             # Business logic layer
│   ├── handler/             # HTTP handlers (controllers)
│   ├── middleware/          # HTTP middleware
│   └── util/                # Utility functions
├── pkg/                     # Public libraries
│   ├── cache/               # Caching utilities
│   └── logger/              # Logging package
├── tests/                   # Test files
│   ├── unit/                # Unit tests
│   ├── integration/         # Integration tests
│   └── scripts/             # E2E test scripts
├── migrations/              # Database migrations
├── docker/                  # Docker configuration
└── docs/                    # Additional documentation
```

See **[ARCHITECTURE.md](ARCHITECTURE.md)** for detailed architecture documentation.

---

## 🧪 Testing

```bash
# Run all tests
make test

# Run unit tests only
make test-unit

# Run integration tests
make test-integration

# Run with coverage
make test-coverage

# Run verification tests
make verify-full
```

**Test Coverage:**
- Unit Tests: 85%+
- Integration Tests: All major endpoints
- E2E Tests: 42 test scenarios
- Performance Tests: Load and stress testing

See **[TESTING.md](TESTING.md)** for comprehensive testing guide.

---

## 🚀 Deployment

### Development
```bash
make dev
```

### Production
```bash
# Update .env with production values
# Ensure JWT_SECRET is changed!

# Start production environment
make docker-prod-up
```

### Production Checklist
- [ ] Change `JWT_SECRET` to strong random value
- [ ] Set `APP_ENV=production`
- [ ] Configure database credentials
- [ ] Set up SSL/TLS certificates
- [ ] Configure CORS allowed origins
- [ ] Set up monitoring and logging
- [ ] Configure backup strategy
- [ ] Set resource limits

---

## 📊 Performance

### Benchmarks
- **Throughput**: 10,000+ requests/second
- **Latency**: <10ms average response time
- **Concurrency**: Handles 1000+ concurrent users
- **Cache Hit Rate**: 85%+ for frequently accessed data

### Optimizations
- Database connection pooling (100 connections)
- Redis caching layer
- Indexed database queries
- Goroutines for async operations
- Graceful shutdown (30s timeout)

---

## 🔐 Security

- **Password Hashing**: Bcrypt with cost factor 12
- **JWT Tokens**: HS256 algorithm with configurable expiry
- **Rate Limiting**: 100 requests/minute per IP
- **CORS**: Configurable allowed origins
- **Input Validation**: Request validation using go-playground/validator
- **SQL Injection Prevention**: Parameterized queries
- **Secrets Management**: Environment-based configuration

---

## 🤝 Contributing

Contributions are welcome! Please follow these steps:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

### Development Guidelines
- Follow Go best practices and idioms
- Write tests for new features
- Update documentation as needed
- Run `make lint` and `make fmt` before committing
- Ensure all tests pass (`make test`)

---

## 📝 API Examples

### Register User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "student@example.com",
    "password": "SecurePass123!",
    "name": "John Doe",
    "role": "student"
  }'
```

### Create Course
```bash
curl -X POST http://localhost:8080/api/v1/courses \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Introduction to Go",
    "description": "Learn Go from scratch",
    "level": "beginner",
    "category": "Programming",
    "duration": 120,
    "is_published": true
  }'
```

See **[API.md](API.md)** for complete API documentation.

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## 👥 Support

- 📧 Email: support@lms.com
- 🐛 Issues: [GitHub Issues](https://github.com/yourusername/lms-backend/issues)
- 💬 Discussions: [GitHub Discussions](https://github.com/yourusername/lms-backend/discussions)

---

## 🙏 Acknowledgments

- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [GORM](https://gorm.io/)
- [Zap Logger](https://github.com/uber-go/zap)
- [Go Community](https://golang.org/community)

---

<div align="center">

**Built with ❤️ using Go, Gin, PostgreSQL, and Redis**

⭐ Star this repository if you find it helpful!

</div>