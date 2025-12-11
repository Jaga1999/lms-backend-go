# LMS Backend API Documentation

## Base URL
```
Development: http://localhost:8080/api/v1
Production: https://your-domain.com/api/v1
```

## Authentication

All authenticated endpoints require a Bearer token in the Authorization header:
```
Authorization: Bearer <access_token>
```

---

## Authentication Endpoints

### Register User
**POST** `/auth/register`

Register a new user (student or instructor).

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "securePassword123",
  "name": "John Doe",
  "role": "student"  // or "instructor"
}
```

**Response (201 Created):**
```json
{
  "status": "success",
  "data": {
    "id": 1,
    "email": "user@example.com",
    "name": "John Doe",
    "role": "student",
    "is_active": true,
    "created_at": "2025-12-11T10:00:00Z"
  }
}
```

### Login
**POST** `/auth/login`

Authenticate and receive access token.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "securePassword123"
}
```

**Response (200 OK):**
```json
{
  "status": "success",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "dGhpc2lzYXJlZnJlc2h0b2tlbg==",
    "token_type": "Bearer",
    "expires_in": 3600,
    "user": {
      "id": 1,
      "email": "user@example.com",
      "name": "John Doe",
      "role": "student"
    }
  }
}
```

---

## Course Endpoints

### List Courses
**GET** `/courses`

Get paginated list of published courses.

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `limit` (optional): Items per page (default: 10, max: 100)
- `level` (optional): Filter by level (beginner, intermediate, advanced)
- `category` (optional): Filter by category

**Response (200 OK):**
```json
{
  "status": "success",
  "data": {
    "courses": [
      {
        "id": 1,
        "title": "Introduction to Go",
        "description": "Learn Go programming from scratch",
        "instructor_id": 2,
        "instructor_name": "Jane Smith",
        "level": "beginner",
        "category": "Programming",
        "duration": 120,
        "is_published": true,
        "created_at": "2025-12-01T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 10,
      "total": 50,
      "total_pages": 5
    }
  }
}
```

### Get Course
**GET** `/courses/:id`

Get details of a specific course.

**Response (200 OK):**
```json
{
  "status": "success",
  "data": {
    "id": 1,
    "title": "Introduction to Go",
    "description": "Learn Go programming from scratch",
    "instructor_id": 2,
    "instructor_name": "Jane Smith",
    "level": "beginner",
    "category": "Programming",
    "duration": 120,
    "is_published": true,
    "created_at": "2025-12-01T10:00:00Z",
    "updated_at": "2025-12-01T10:00:00Z"
  }
}
```

### Create Course
**POST** `/courses`

Create a new course (Instructor/Admin only).

**Authentication:** Required (Instructor or Admin)

**Request Body:**
```json
{
  "title": "Advanced Go Patterns",
  "description": "Master advanced Go programming patterns",
  "level": "advanced",
  "category": "Programming",
  "duration": 180,
  "is_published": true
}
```

**Response (201 Created):**
```json
{
  "status": "success",
  "data": {
    "id": 5,
    "title": "Advanced Go Patterns",
    "description": "Master advanced Go programming patterns",
    "instructor_id": 2,
    "level": "advanced",
    "category": "Programming",
    "duration": 180,
    "is_published": true,
    "created_at": "2025-12-11T10:00:00Z"
  }
}
```

### Update Course
**PUT** `/courses/:id`

Update an existing course (Instructor/Admin only).

**Authentication:** Required (Course owner or Admin)

**Request Body:**
```json
{
  "title": "Updated Course Title",
  "description": "Updated description",
  "is_published": true
}
```

**Response (200 OK):**
```json
{
  "status": "success",
  "data": {
    "id": 5,
    "title": "Updated Course Title",
    "description": "Updated description",
    "updated_at": "2025-12-11T11:00:00Z"
  }
}
```

### Delete Course
**DELETE** `/courses/:id`

Delete a course (Instructor/Admin only).

**Authentication:** Required (Course owner or Admin)

**Response (200 OK):**
```json
{
  "status": "success",
  "message": "Course deleted successfully"
}
```

### List Instructor Courses
**GET** `/courses/my`

Get all courses created by the authenticated instructor.

**Authentication:** Required (Instructor only)

**Response (200 OK):**
```json
{
  "status": "success",
  "data": [
    {
      "id": 1,
      "title": "Introduction to Go",
      "is_published": true,
      "enrollments_count": 25
    }
  ]
}
```

---

## Enrollment Endpoints

### Enroll in Course
**POST** `/enrollments`

Enroll in a published course (Student only).

**Authentication:** Required (Student)

**Request Body:**
```json
{
  "course_id": 1
}
```

**Response (201 Created):**
```json
{
  "status": "success",
  "data": {
    "id": 10,
    "student_id": 3,
    "course_id": 1,
    "enrolled_at": "2025-12-11T10:00:00Z",
    "status": "active"
  }
}
```

### My Enrollments
**GET** `/enrollments/my`

Get all enrollments for the authenticated student.

**Authentication:** Required (Student)

**Response (200 OK):**
```json
{
  "status": "success",
  "data": [
    {
      "id": 10,
      "course_id": 1,
      "course_title": "Introduction to Go",
      "instructor_name": "Jane Smith",
      "enrolled_at": "2025-12-11T10:00:00Z",
      "progress": 45
    }
  ]
}
```

### Course Enrollments
**GET** `/courses/:id/enrollments`

Get all enrollments for a specific course (Instructor/Admin only).

**Authentication:** Required (Course owner or Admin)

**Response (200 OK):**
```json
{
  "status": "success",
  "data": [
    {
      "id": 10,
      "student_id": 3,
      "student_name": "John Doe",
      "student_email": "john@example.com",
      "enrolled_at": "2025-12-11T10:00:00Z",
      "progress": 45
    }
  ]
}
```

---

## Health Check

### Health
**GET** `/health`

Check API health status.

**Response (200 OK):**
```json
{
  "status": "healthy",
  "timestamp": "2025-12-11T10:00:00Z"
}
```

---

## Error Responses

All error responses follow this format:

```json
{
  "status": "error",
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message",
    "details": "Additional error details"
  }
}
```

### Common Error Codes

| HTTP Status | Error Code | Description |
|------------|------------|-------------|
| 400 | `VALIDATION_ERROR` | Invalid request data |
| 401 | `UNAUTHORIZED` | Missing or invalid authentication |
| 403 | `FORBIDDEN` | Insufficient permissions |
| 404 | `NOT_FOUND` | Resource not found |
| 409 | `CONFLICT` | Resource conflict (e.g., duplicate email) |
| 429 | `RATE_LIMIT_EXCEEDED` | Too many requests |
| 500 | `INTERNAL_ERROR` | Server error |

---

## Rate Limiting

API endpoints are rate-limited to prevent abuse:
- **Default:** 100 requests per minute per IP
- **Authentication:** 10 requests per minute per IP

When rate limit is exceeded, you'll receive a `429 Too Many Requests` response.

---

## Pagination

List endpoints support pagination with these query parameters:
- `page`: Page number (default: 1)
- `limit`: Items per page (default: 10, max: 100)

Responses include pagination metadata:
```json
{
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 50,
    "total_pages": 5
  }
}
```

---

## Examples

### Complete Enrollment Flow

```bash
# 1. Register as student
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "student@example.com",
    "password": "password123",
    "name": "John Student",
    "role": "student"
  }'

# 2. Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "student@example.com",
    "password": "password123"
  }'

# Save the access_token from response

# 3. List available courses
curl -X GET http://localhost:8080/api/v1/courses

# 4. Enroll in a course
curl -X POST http://localhost:8080/api/v1/enrollments \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "course_id": 1
  }'

# 5. View my enrollments
curl -X GET http://localhost:8080/api/v1/enrollments/my \
  -H "Authorization: Bearer <access_token>"
```
