package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/gin-gonic/gin"
)

// MediaHandler handles HTTP requests for media operations
type MediaHandler struct {
	mediaService *service.MediaService
}

// NewMediaHandler creates a new media handler
func NewMediaHandler(mediaService *service.MediaService) *MediaHandler {
	return &MediaHandler{
		mediaService: mediaService,
	}
}

// UploadLessonMedia handles media upload for a lesson
// POST /api/v1/lessons/:id/media
func (h *MediaHandler) UploadLessonMedia(c *gin.Context) {
	lessonID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Invalid lesson ID",
		})
		return
	}

	// Get media type from form
	mediaType := c.PostForm("type")
	if mediaType == "" {
		mediaType = "video" // default
	}

	// Get uploaded file
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "No file uploaded",
		})
		return
	}
	defer file.Close()

	// Generate folder path
	folder := fmt.Sprintf("lessons/%d", lessonID)

	var media interface{}

	// Upload based on type
	switch mediaType {
	case "video":
		media, err = h.mediaService.UploadVideo(c.Request.Context(), file, header.Filename, lessonID, folder)
	case "document":
		media, err = h.mediaService.UploadDocument(c.Request.Context(), file, header.Filename, lessonID, folder)
	case "image":
		media, err = h.mediaService.UploadImage(c.Request.Context(), file, header.Filename, lessonID, folder)
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Invalid media type. Must be: video, document, or image",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
		"data":   media,
	})
}

// GetMedia retrieves media by ID
// GET /api/v1/media/:id
func (h *MediaHandler) GetMedia(c *gin.Context) {
	mediaID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Invalid media ID",
		})
		return
	}

	media, err := h.mediaService.GetMedia(c.Request.Context(), mediaID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"error":  "Media not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   media,
	})
}

// GetStreamingURLs returns streaming URLs for a video
// GET /api/v1/media/:id/stream
func (h *MediaHandler) GetStreamingURLs(c *gin.Context) {
	mediaID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Invalid media ID",
		})
		return
	}

	streamingInfo, err := h.mediaService.GetStreamingURLs(c.Request.Context(), mediaID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"media_id": mediaID,
			"streaming_urls": gin.H{
				"hls":        streamingInfo.HLS,
				"dash":       streamingInfo.DASH,
				"mp4":        streamingInfo.MP4,
				"player_url": streamingInfo.PlayerURL,
			},
		},
	})
}

// DeleteMedia deletes media
// DELETE /api/v1/media/:id
func (h *MediaHandler) DeleteMedia(c *gin.Context) {
	mediaID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Invalid media ID",
		})
		return
	}

	if err := h.mediaService.DeleteMedia(c.Request.Context(), mediaID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Media deleted successfully",
	})
}

// TrackProgress tracks user's watch progress
// POST /api/v1/media/:id/track
func (h *MediaHandler) TrackProgress(c *gin.Context) {
	mediaID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Invalid media ID",
		})
		return
	}

	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status": "error",
			"error":  "Unauthorized",
		})
		return
	}

	var req struct {
		WatchTime      int     `json:"watch_time" binding:"required"`
		CompletionRate float64 `json:"completion_rate" binding:"required,min=0,max=100"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	if err := h.mediaService.TrackProgress(c.Request.Context(), mediaID, userID.(int), req.WatchTime, req.CompletionRate); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Progress tracked successfully",
	})
}

// GetUserProgress gets user's progress for a media
// GET /api/v1/media/:id/progress
func (h *MediaHandler) GetUserProgress(c *gin.Context) {
	mediaID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Invalid media ID",
		})
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status": "error",
			"error":  "Unauthorized",
		})
		return
	}

	progress, err := h.mediaService.GetUserProgress(c.Request.Context(), mediaID, userID.(int))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"error":  "No progress found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   progress,
	})
}

// GetMediaAnalytics gets analytics for a media (instructor only)
// GET /api/v1/media/:id/analytics
func (h *MediaHandler) GetMediaAnalytics(c *gin.Context) {
	mediaID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Invalid media ID",
		})
		return
	}

	analytics, err := h.mediaService.GetMediaAnalytics(c.Request.Context(), mediaID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   analytics,
	})
}
