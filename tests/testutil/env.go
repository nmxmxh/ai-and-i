// Package testutil provides test environment setup and utilities
package testutil

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/ovasabi/ai-and-i/internal/service/user"
	"github.com/ovasabi/ai-and-i/pkg/auth"
)

// ═══════════════════════════════════════════════════════════════════════════════
// TEST ENVIRONMENT
// ═══════════════════════════════════════════════════════════════════════════════

// RealTestEnv holds all test dependencies
type RealTestEnv struct {
	DB          *pgxpool.Pool
	Redis       *redis.Client
	JWTManager  *auth.JWTManager
	UserService *user.Service

	// Track created entities for cleanup
	CreatedUserIDs []string

	mu sync.Mutex
}

var (
	testEnv  *RealTestEnv
	initOnce sync.Once
	initErr  error
)

// SetupRealTestEnv initializes the test environment
func SetupRealTestEnv(t *testing.T) *RealTestEnv {
	t.Helper()

	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	initOnce.Do(func() {
		testEnv, initErr = initTestEnv()
	})

	if initErr != nil {
		t.Fatalf("Failed to initialize test environment: %v", initErr)
	}

	// Register cleanup
	t.Cleanup(func() {
		testEnv.Cleanup(t)
	})

	return testEnv
}

func initTestEnv() (*RealTestEnv, error) {
	ctx := context.Background()

	// Initialize database
	dbPool, err := initDB(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to init db: %w", err)
	}

	// Initialize Redis
	redisClient := initRedis()

	// Initialize JWT manager
	jwtSecret := getEnv("JWT_SECRET", "test-jwt-secret-key-must-be-32-chars-minimum")
	jwtManager, err := auth.NewJWTManager(jwtSecret, 15*time.Minute, 7*24*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("failed to create JWT manager: %w", err)
	}

	// Initialize services
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	userService := user.NewService(dbPool, jwtManager, logger)

	return &RealTestEnv{
		DB:             dbPool,
		Redis:          redisClient,
		JWTManager:     jwtManager,
		UserService:    userService,
		CreatedUserIDs: make([]string, 0),
	}, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func initDB(ctx context.Context) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getEnv("TEST_DB_HOST", "localhost"),
		getEnv("TEST_DB_PORT", "5432"),
		getEnv("TEST_DB_USER", "aiandi"),
		getEnv("TEST_DB_PASSWORD", "aiandi_dev_2026"),
		getEnv("TEST_DB_NAME", "aiandi_test"),
		getEnv("TEST_DB_SSLMODE", "disable"),
	)

	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	poolCfg.MaxConns = 5

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("db ping failed: %w", err)
	}

	return pool, nil
}

func initRedis() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", getEnv("TEST_REDIS_HOST", "localhost"), getEnv("TEST_REDIS_PORT", "6379")),
		Password: getEnv("TEST_REDIS_PASSWORD", ""),
		DB:       1, // Use DB 1 for tests
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// CLEANUP
// ═══════════════════════════════════════════════════════════════════════════════

// Cleanup removes test data
func (e *RealTestEnv) Cleanup(t *testing.T) {
	t.Helper()
	e.mu.Lock()
	defer e.mu.Unlock()

	ctx := context.Background()

	// Delete created users (cascades to sessions, entries, etc.)
	for _, userID := range e.CreatedUserIDs {
		_, err := e.DB.Exec(ctx, "DELETE FROM journal_users WHERE public_id = $1", userID)
		if err != nil {
			t.Logf("Warning: failed to cleanup user %s: %v", userID, err)
		}
	}

	// Clear Redis test keys
	e.Redis.FlushDB(ctx)

	// Reset tracking
	e.CreatedUserIDs = make([]string, 0)
}

// TrackUser adds a user ID to cleanup list
func (e *RealTestEnv) TrackUser(publicID string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.CreatedUserIDs = append(e.CreatedUserIDs, publicID)
}

// ═══════════════════════════════════════════════════════════════════════════════
// TEST HELPERS
// ═══════════════════════════════════════════════════════════════════════════════

// CreateTestUser creates a user for testing
func (e *RealTestEnv) CreateTestUser(t *testing.T, email, password string) *user.RegisterResponse {
	t.Helper()

	ctx := context.Background()
	resp, err := e.UserService.Register(ctx, &user.RegisterRequest{
		Email:       email,
		Password:    password,
		DisplayName: "Test User",
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	e.TrackUser(resp.UserID)
	return resp
}

// UniqueEmail generates a unique email for testing
func UniqueEmail(prefix string) string {
	return fmt.Sprintf("%s_%d@test.aiandi.local", prefix, uniqueCounter())
}

var (
	counter   int64
	counterMu sync.Mutex
)

func uniqueCounter() int64 {
	counterMu.Lock()
	defer counterMu.Unlock()
	counter++
	return counter
}
