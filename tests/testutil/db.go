package testutil

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/Jaga1999/lms-backend/internal/config"
	"github.com/Jaga1999/lms-backend/pkg/cache"
	"github.com/Jaga1999/lms-backend/pkg/database"
	"github.com/Jaga1999/lms-backend/pkg/logger"
	_ "github.com/lib/pq"
)

var migrationOnce sync.Once

// TestDB holds test database connection and utilities
type TestDB struct {
	DB     *sql.DB
	Config *config.Config
}

// SetupTestDB creates a test database connection and runs migrations
func SetupTestDB(t *testing.T) *TestDB {
	t.Helper()

	// Load test configuration
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Host:            "localhost",
			Port:            5433,
			User:            "lmsuser",
			Password:        "lmspassword",
			DBName:          "lms_test",
			SSLMode:         "disable",
			MaxOpenConns:    25,
			MaxIdleConns:    5,
			ConnMaxLifetime: "5m",
		},
	}

	// Initialize logger
	logger.Init("test")

	// Connect to database
	db, err := database.NewPostgresDB(&cfg.Database)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Run migrations (only once)
	migrationOnce.Do(func() {
		// Manual migration runner to avoid goose panic
		// Try to find migrations dir
		dirs := []string{"../../migrations", "../migrations", "migrations"}
		var migrationDir string
		for _, d := range dirs {
			if _, err := os.Stat(d); err == nil {
				migrationDir = d
				break
			}
		}

		if migrationDir == "" {
			panic("Could not find migrations directory")
		}

		files, err := os.ReadDir(migrationDir)
		if err != nil {
			panic(fmt.Sprintf("Failed to read migrations directory: %v", err))
		}

		// Filter up migrations
		var upMigrations []string
		for _, f := range files {
			if strings.HasSuffix(f.Name(), ".up.sql") {
				upMigrations = append(upMigrations, f.Name())
			}
		}
		sort.Strings(upMigrations)

		// Create migration table if not exists (simple tracking)
		_, err = db.Exec(`CREATE TABLE IF NOT EXISTS goose_db_version_manual (id serial primary key, version_id bigint, is_applied boolean, tstamp timestamp default now())`)
		if err != nil {
			panic(fmt.Sprintf("Failed to create version table: %v", err))
		}

		for _, m := range upMigrations {
			content, err := os.ReadFile(filepath.Join(migrationDir, m))
			if err != nil {
				panic(fmt.Sprintf("Failed to read migration %s: %v", m, err))
			}

			// Execute migration
			if _, err := db.Exec(string(content)); err != nil {
				// Ignore specific errors if table already exists (in case manual tracking failed)
				if !strings.Contains(err.Error(), "already exists") {
					panic(fmt.Sprintf("Failed to execute migration %s: %v", m, err))
				}
			}
			fmt.Printf("Applied migration: %s\n", m)
		}
	})

	return &TestDB{
		DB:     db,
		Config: cfg,
	}
}

// TeardownTestDB cleans up test database
func (tdb *TestDB) TeardownTestDB(t *testing.T) {
	t.Helper()
	// No explicit teardown of tables needed if we truncate in Setup/Cleanup

	// Close database connection
	if err := database.Close(tdb.DB); err != nil {
		t.Logf("Warning: Failed to close database: %v", err)
	}
}

// CleanupTables truncates all tables for test isolation
func (tdb *TestDB) CleanupTables(t *testing.T) {
	t.Helper()

	tables := []string{
		"progress",
		"enrollments",
		"lessons",
		"courses",
		"users",
	}

	for _, table := range tables {
		_, err := tdb.DB.Exec(fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
		if err != nil {
			t.Fatalf("Failed to truncate table %s: %v", table, err)
		}
	}
}

// SetupTestRedis creates a test Redis client
func SetupTestRedis(t *testing.T) *cache.RedisClient {
	t.Helper()

	cfg := &config.RedisConfig{
		Host:     "localhost",
		Port:     "6380",
		Password: "",
		DB:       0,
	}

	// Default pool size
	poolSize := 10

	client, err := cache.NewRedisClient(cfg.Host, cfg.Port, cfg.Password, cfg.DB, poolSize)
	if err != nil {
		t.Fatalf("Failed to connect to test Redis: %v", err)
	}

	// Flush test database
	if err := client.FlushDB(context.Background()); err != nil {
		t.Fatalf("Failed to flush test Redis: %v", err)
	}

	return client
}

// TeardownTestRedis cleans up test Redis
func TeardownTestRedis(t *testing.T, client *cache.RedisClient) {
	t.Helper()

	// Flush database
	if err := client.FlushDB(context.Background()); err != nil {
		t.Logf("Warning: Failed to flush Redis: %v", err)
	}

	// Close connection
	if err := client.Close(); err != nil {
		t.Logf("Warning: Failed to close Redis: %v", err)
	}
}
