# Test Files

This directory contains test media files for integration testing.

## Generated Test Files

The test files are **generated in-memory** during test execution:

### 1. Test Video (`createTestVideo()`)
- **Format**: MP4
- **Size**: 52 bytes
- **Type**: Minimal valid MP4 with ftyp and mdat atoms
- **Usage**: Video upload testing

### 2. Test Image (`createTestImage()`)
- **Format**: PNG
- **Size**: 67 bytes  
- **Type**: 1x1 red pixel PNG
- **Usage**: Image upload testing

## Why In-Memory?

Test files are generated programmatically in the test code rather than stored as files because:

1. **Portability** - No need to commit binary files to git
2. **Minimal Size** - Smallest possible valid files for fast tests
3. **Self-Contained** - Tests don't depend on external files
4. **Cloudinary Testing** - Real uploads to test the full pipeline

## File Generation Functions

Located in:
- `tests/integration/media_integration_test.go`
- `tests/integration/media_crud_test.go`

```go
// Creates minimal valid MP4
func createTestVideo() []byte

// Creates 1x1 red pixel PNG  
func createTestImage() []byte
```

## Running Tests

```bash
# Set Cloudinary credentials
$env:CLOUDINARY_CLOUD_NAME="your-cloud"
$env:CLOUDINARY_API_KEY="your-key"
$env:CLOUDINARY_API_SECRET="your-secret"

# Run integration tests
go test -v ./tests/integration/media_integration_test.go -timeout 2m
go test -v ./tests/integration/media_crud_test.go -timeout 5m
```

Tests will skip if Cloudinary credentials are not set.
