package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/Jaga1999/lms-backend/internal/config"
	"github.com/Jaga1999/lms-backend/internal/handler"
	"github.com/Jaga1999/lms-backend/internal/middleware"
	"github.com/Jaga1999/lms-backend/internal/repository/postgres"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/pkg/cache"
	"github.com/Jaga1999/lms-backend/pkg/database"
	"github.com/Jaga1999/lms-backend/pkg/email"
	"github.com/Jaga1999/lms-backend/pkg/logger"
	"github.com/Jaga1999/lms-backend/pkg/storage"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	if err := logger.Init(cfg.App.Environment); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting LMS Backend", zap.String("environment", cfg.App.Environment))

	// Connect to database using database package with connection pooling
	db, err := database.NewPostgresDB(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer database.Close(db)

	logger.Info("Database connected successfully",
		zap.Int("max_open_conns", cfg.Database.MaxOpenConns),
		zap.Int("max_idle_conns", cfg.Database.MaxIdleConns),
	)

	// Initialize Redis client (with graceful degradation)
	var redisClient *cache.RedisClient
	var cacheService *service.CacheService

	redisClient, err = cache.NewRedisClient(
		cfg.Redis.Host,
		cfg.Redis.Port,
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.PoolSize,
	)
	if err != nil {
		logger.Warn("Failed to connect to Redis, continuing without cache",
			zap.Error(err),
			zap.String("host", cfg.Redis.Host),
			zap.String("port", cfg.Redis.Port),
		)
		redisClient = nil
		cacheService = nil
	} else {
		logger.Info("Redis connected successfully",
			zap.String("host", cfg.Redis.Host),
			zap.String("port", cfg.Redis.Port),
			zap.Int("pool_size", cfg.Redis.PoolSize),
		)
		cacheService = service.NewCacheService(redisClient)
		defer func() {
			if err := redisClient.Close(); err != nil {
				logger.Error("Failed to close Redis connection", zap.Error(err))
			}
		}()
	}

	// Initialize repositories
	userRepo := postgres.NewUserRepository(db)
	courseRepo := postgres.NewCourseRepository(db)
	enrollmentRepo := postgres.NewEnrollmentRepository(db)
	mediaRepo := postgres.NewMediaRepository(db)
	mediaAnalyticsRepo := postgres.NewMediaAnalyticsRepository(db)

	// Initialize services
	emailService := email.NewEmailService(
		cfg.Email.FromEmail,
		cfg.Email.FromName,
		cfg.Email.SMTPHost,
		cfg.Email.SMTPPort,
		cfg.Email.SMTPUser,
		cfg.Email.SMTPPassword,
		5, // 5 workers
	)
	authService := service.NewAuthService(userRepo, emailService, cfg.JWT.Secret, "15m", "168h")
	courseService := service.NewCourseService(courseRepo, userRepo, cacheService)
	enrollmentService := service.NewEnrollmentService(enrollmentRepo, courseRepo, userRepo)

	// Initialize Cloudinary service
	cloudinaryService, err := storage.NewCloudinaryService(
		os.Getenv("CLOUDINARY_CLOUD_NAME"),
		os.Getenv("CLOUDINARY_API_KEY"),
		os.Getenv("CLOUDINARY_API_SECRET"),
	)
	if err != nil {
		logger.Warn("Failed to initialize Cloudinary, media upload will not be available",
			zap.Error(err),
		)
		cloudinaryService = nil
	} else {
		logger.Info("Cloudinary initialized successfully")
	}

	// Initialize media service (only if Cloudinary is available)
	var mediaService *service.MediaService
	if cloudinaryService != nil {
		mediaService = service.NewMediaService(mediaRepo, mediaAnalyticsRepo, cloudinaryService)
	}

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	courseHandler := handler.NewCourseHandler(courseService)
	enrollmentHandler := handler.NewEnrollmentHandler(enrollmentService)

	// Initialize media handler (only if media service is available)
	var mediaHandler *handler.MediaHandler
	if mediaService != nil {
		mediaHandler = handler.NewMediaHandler(mediaService)
	}

	// Setup router
	router := setupRouter(cfg, authHandler, courseHandler, enrollmentHandler, mediaHandler)

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.App.Host, cfg.App.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Start server in goroutine
	go func() {
		logger.Info("Server starting", zap.String("address", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}

func setupRouter(cfg *config.Config, authHandler *handler.AuthHandler, courseHandler *handler.CourseHandler, enrollmentHandler *handler.EnrollmentHandler, mediaHandler *handler.MediaHandler) *gin.Engine {
	if cfg.App.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.RateLimitMiddleware(100, time.Minute))

	// CORS configuration
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Public course listing
		v1.GET("/courses", courseHandler.ListCourses)
		v1.GET("/courses/:id", courseHandler.GetCourse)

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			// Enrollment routes (students)
			protected.POST("/enrollments", enrollmentHandler.EnrollInCourse)
			protected.GET("/enrollments/my", enrollmentHandler.GetMyEnrollments)

			// Media routes (if available)
			if mediaHandler != nil {
				// Get media and streaming URLs (students)
				protected.GET("/media/:id", mediaHandler.GetMedia)
				protected.GET("/media/:id/stream", mediaHandler.GetStreamingURLs)
				protected.POST("/media/:id/track", mediaHandler.TrackProgress)
				protected.GET("/media/:id/progress", mediaHandler.GetUserProgress)
			}

			// Instructor routes
			instructor := protected.Group("")
			instructor.Use(middleware.RequireInstructor())
			{
				instructor.POST("/courses", courseHandler.CreateCourse)
				instructor.PUT("/courses/:id", courseHandler.UpdateCourse)
				instructor.DELETE("/courses/:id", courseHandler.DeleteCourse)
				instructor.GET("/courses/my", courseHandler.ListInstructorCourses)
				instructor.GET("/courses/:id/enrollments", enrollmentHandler.GetCourseEnrollments)

				// Media upload and management (instructors only)
				if mediaHandler != nil {
					instructor.POST("/lessons/:id/media", mediaHandler.UploadLessonMedia)
					instructor.DELETE("/media/:id", mediaHandler.DeleteMedia)
					instructor.GET("/media/:id/analytics", mediaHandler.GetMediaAnalytics)
				}
			}
		}
	}

	return router
}
