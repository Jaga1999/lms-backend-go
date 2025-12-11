# Media Module Documentation

This document provides a comprehensive technical overview of the Media module in the LMS Backend, including routes, internal logic, storage integration, and function details.

## Overview

The Media module handles all file uploads (video, images, documents), processing, storage, and streaming logic. It is built on top of **Cloudinary** for scalable cloud storage and CDNs, and uses **PostgreSQL** for metadata persistence.

---

## 🏗️ Architecture

The module follows the clean architecture pattern:
1. **Handler Layer** (`internal/handler/media_handler.go`): Handles HTTP requests, validation, and responses.
2. **Service Layer** (`internal/service/media_service.go`): Contains business logic, coordinates storage and DB.
3. **Repository Layer** (`internal/repository/postgres/media_repo.go`): SQL database interactions.
4. **Storage Layer** (`pkg/storage/cloudinary.go`): Interface with Cloudinary SDK.

---

## 🛣️ API Routes & Endpoints

All media routes are grouped under `/api/v1`.

### 1. Upload Media
**Endpoint:** `POST /api/v1/lessons/:id/media`  
**Access:** Instructor Only  
**Purpose:** Upload media files attached to a specific lesson.

- **Request:**
  - `MultipartForm` with key `file`.
  - Form field `type`: `video`, `image`, or `raw` (for documents).
- **Handler Function:** `UploadLessonMedia`
- **What it does:**
  1. Validates file presence and type.
  2. Calls `mediaService.UploadVideo/UploadImage/UploadDocument` based on type.
  3. **Video:** Uploads async to Cloudinary with eager transformations (HLS/DASH), saves metadata to DB.
  4. **Image/Doc:** Uploads directly, saves metadata.
- **Response:**
  ```json
  {
    "status": "success",
    "data": {
      "id": 12,
      "public_id": "videos/lesson_1_video...",
      "url": "http://res.cloudinary...",
      "type": "video"
    }
  }
  ```

### 2. Get Media Details
**Endpoint:** `GET /api/v1/media/:id`  
**Access:** Authenticated Users (Students enrolled / Instructors)  
**Purpose:** Retrieve metadata for a specific media file.

- **Handler Function:** `GetMedia`
- **What it does:**
  1. Checks if user has access to the course/lesson.
  2. Calls `mediaService.GetMedia(id)`.
  3. Returns DB record details.
- **Response:** Media object (ID, URL, Type, Size, Duration).

### 3. Get Streaming URLs
**Endpoint:** `GET /api/v1/media/:id/stream`  
**Access:** Authenticated Users  
**Purpose:** Get adaptive streaming links (HLS/DASH) for video playback.

- **Handler Function:** `GetStreamingURLs`
- **What it does:**
  1. Validates media exists and is of type `video`.
  2. Calls `mediaService.GetStreamingURLs(id)`.
  3. Constructs HLS (`.m3u8`) and DASH (`.mpd`) URLs using the stored `PublicID`.
- **Response:**
  ```json
  {
    "status": "success",
    "data": {
      "hls": "https://.../upload/sp_hd/v1.../video.m3u8",
      "dash": "https://.../upload/sp_hd/v1.../video.mpd",
      "mp4": "https://.../video.mp4"
    }
  }
  ```

### 4. Track Progress
**Endpoint:** `POST /api/v1/media/:id/track`  
**Access:** Authenticated Students  
**Purpose:** Record video watch progress.

- **Request Body:**
  ```json
  {
    "watch_time": 120, // seconds watched
    "completion_rate": 45.5 // percentage
  }
  ```
- **Handler Function:** `TrackProgress`
- **What it does:**
  1. Updates `user_media_progress` table via `mediaRepo.UpsertProgress`.
  2. Can trigger lesson completion logic if rate = 100%.
- **Response:** Success status.

### 5. Delete Media
**Endpoint:** `DELETE /api/v1/media/:id`  
**Access:** Instructor Only (Owner)  
**Purpose:** Permanently remove media from System and Cloud.

- **Handler Function:** `DeleteMedia`
- **What it does:**
  1. Fetches media to get `PublicID`.
  2. Calls `storage.DeleteFile` to remove from Cloudinary.
  3. Calls `mediaRepo.Delete` to remove from DB.
- **Response:** Success message.

---

## 🛠️ Internal Implementation Details

### Cloudinary Storage Service (`pkg/storage/cloudinary.go`)

This service wraps the `cloudinary-go` SDK v2.

#### `UploadVideo(ctx, file, filename, folder)`
- **Transforms:** Applies `q_auto`, `f_auto`.
- **Eager Transforms:** Generates `sp_hd` (streaming profile) for HLS/DASH manifest creation.
- **Returns:** `UploadResult` with PublicID, SecureURL, Duration, etc.

#### `UploadImage(ctx, file, filename, folder)`
- **Transforms:** `q_auto`, `f_auto` (Automatic quality and format optimization).
- **Optimization:** Ensures images are WebP/AVIF when supported by the browser.

#### `GetStreamingURLs(publicID)`
- **Logic:** Manually constructs URLs because Cloudinary SDK URL builder can be complex for manifests.
- **Format:**
  - **HLS:** `.../upload/sp_hd/v{version}/{public_id}.m3u8`
  - **DASH:** `.../upload/sp_hd/v{version}/{public_id}.mpd`

---

## 📦 Database Schema

**Table: `media`**
| Column | Type | Description |
|--------|------|-------------|
| `id` | SERIAL | Primary Key |
| `lesson_id` | INT | FK to Lessons |
| `type` | VARCHAR | 'video', 'image', 'raw' |
| `public_id` | VARCHAR | Cloudinary ID (critical for deletion/streaming) |
| `secure_url` | TEXT | Direct HTTPs link |
| `duration` | INT | Duration in seconds (video only) |
| `format` | VARCHAR | File extension (mp4, png) |

**Table: `user_media_progress`**
| Column | Type | Description |
|--------|------|-------------|
| `user_id` | INT | FK to Users |
| `media_id` | INT | FK to Media |
| `watch_time` | INT | Seconds watched |
| `completion_rate`| FLOAT | 0.0 to 100.0 |
| `is_completed` | BOOLEAN | Logic flag |

---

## 🧪 Testing Strategy

1. **Unit Tests:** `tests/unit/cloudinary_test.go`
   - Mocks Cloudinary calls.
   - Verifies URL generation logic.

2. **Integration Tests:** `tests/integration/real_file_upload_test.go`
   - **Real-World Test:** Uploads actual physical files (`tests/testdata/files/test_image.png`) to Cloudinary.
   - **Verification:** Downloads the uploaded file back from the CDN to verify integrity.
   - Supports automated cleanup.

---

## ⚠️ Key Considerations

- **Auto-Format:** Cloudinary `f_auto` may convert uploaded PNGs to JPG/WebP. The system handles this gracefully.
- **Async Processing:** Large videos are uploaded synchronously in this implementation, but Cloudinary processes eager transformations (HLS) asynchronously. Streaming URLs might return 404 for a few seconds immediately after upload until processing finishes.
- **Security:** Signed URLs can be generated for private assets using `GetSignedURL`.
