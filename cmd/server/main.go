package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ovasabi/ai-and-i/internal/api"
	"github.com/ovasabi/ai-and-i/internal/api/handlers"
	"github.com/ovasabi/ai-and-i/internal/config"
	"github.com/ovasabi/ai-and-i/internal/service/ai"
	"github.com/ovasabi/ai-and-i/internal/service/challenge"
	"github.com/ovasabi/ai-and-i/internal/service/journal"
	"github.com/ovasabi/ai-and-i/internal/service/user"
	"github.com/ovasabi/ai-and-i/pkg/auth"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Initialize structured logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	// Load configuration
	cfg := config.Load()
	slog.Info("Starting AI&I server",
		"app", cfg.App.Name,
		"env", cfg.App.Env,
		"port", cfg.Server.Port,
	)

	// Setup context with signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// ═══════════════════════════════════════════════════════════════════════════════
	// DATABASE CONNECTION
	// ═══════════════════════════════════════════════════════════════════════════════

	dbURL := cfg.GetDatabaseURL()
	poolConfig, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		slog.Error("Failed to parse database URL", "error", err)
		os.Exit(1)
	}

	// Configure pool
	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Verify connection
	if err := pool.Ping(ctx); err != nil {
		slog.Error("Failed to ping database", "error", err)
		os.Exit(1)
	}
	slog.Info("Connected to database")

	// ═══════════════════════════════════════════════════════════════════════════════
	// REDIS CONNECTION
	// ═══════════════════════════════════════════════════════════════════════════════

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Host + ":" + strconv.Itoa(cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer rdb.Close()

	// Verify Redis connection
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		slog.Warn("Failed to connect to Redis, caching disabled", "error", err)
		// Continue without Redis - it's optional for caching
	} else {
		slog.Info("Connected to Redis")
	}

	// ═══════════════════════════════════════════════════════════════════════════════
	// SERVICES
	// ═══════════════════════════════════════════════════════════════════════════════

	// Initialize JWT manager
	jwtManager, err := auth.NewJWTManager(
		cfg.JWT.Secret,
		cfg.JWTExpiry(),      // Access token expiry
		cfg.JWTExpiry()*24*7, // Refresh token expiry (7x longer)
	)
	if err != nil {
		slog.Error("Failed to create JWT manager", "error", err)
		os.Exit(1)
	}

	// Initialize services
	userService := user.NewService(pool, jwtManager, logger)
	journalService := journal.NewService(pool, logger)

	// Initialize AI service (requires API key)
	aiConfig := ai.Config{
		APIKey:      cfg.AI.AnthropicAPIKey,
		Model:       cfg.AI.AnthropicModel,
		MaxTokens:   4096,
		Temperature: 0.7,
	}
	aiService := ai.NewService(aiConfig, logger)
	challengeService := challenge.NewService(pool, aiService, logger)

	// ═══════════════════════════════════════════════════════════════════════════════
	// HANDLERS
	// ═══════════════════════════════════════════════════════════════════════════════

	authHandler := handlers.NewAuthHandler(userService, logger)
	sessionHandler := handlers.NewSessionHandler(journalService, pool, logger)
	entryHandler := handlers.NewEntryHandler(journalService, pool, logger)
	metricsHandler := handlers.NewMetricsHandler(pool, logger)
	aiHandler := handlers.NewAIHandler(aiService, challengeService, journalService, pool, logger)

	// ═══════════════════════════════════════════════════════════════════════════════
	// ROUTES
	// ═══════════════════════════════════════════════════════════════════════════════

	mux := http.NewServeMux()

	// Health check endpoints (no auth)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	})

	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		// Check database
		if err := pool.Ping(r.Context()); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"not ready","reason":"database unavailable"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ready"}`))
	})

	// API info (no auth)
	mux.HandleFunc("GET /api/v1/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(fmt.Sprintf(`{
			"name": "%s",
			"version": "0.1.0",
			"description": "Cognitive Journal for Human-AI Collaboration",
			"cwf_version": "1.0"
		}`, cfg.App.Name)))
	})

	// Auth routes (public)
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.RefreshToken)
	mux.HandleFunc("POST /api/v1/auth/password-reset", authHandler.RequestPasswordReset)
	mux.HandleFunc("POST /api/v1/auth/password-reset/confirm", authHandler.ResetPassword)

	// Protected auth routes
	mux.Handle("GET /api/v1/auth/me", api.Chain(
		http.HandlerFunc(authHandler.GetMe),
		api.Auth(jwtManager),
	))
	mux.Handle("GET /api/v1/auth/api-keys", api.Chain(
		http.HandlerFunc(authHandler.ListAPIKeys),
		api.Auth(jwtManager),
	))
	mux.Handle("POST /api/v1/auth/api-keys", api.Chain(
		http.HandlerFunc(authHandler.AddAPIKey),
		api.Auth(jwtManager),
	))
	mux.Handle("DELETE /api/v1/auth/api-keys/{id}", api.Chain(
		http.HandlerFunc(authHandler.DeleteAPIKey),
		api.Auth(jwtManager),
	))

	// Session routes (protected)
	mux.Handle("POST /api/v1/sessions", api.Chain(
		http.HandlerFunc(sessionHandler.Create),
		api.Auth(jwtManager),
	))
	mux.Handle("GET /api/v1/sessions", api.Chain(
		http.HandlerFunc(sessionHandler.List),
		api.Auth(jwtManager),
	))
	mux.Handle("GET /api/v1/sessions/{id}", api.Chain(
		http.HandlerFunc(sessionHandler.Get),
		api.Auth(jwtManager),
	))
	mux.Handle("POST /api/v1/sessions/{id}/close", api.Chain(
		http.HandlerFunc(sessionHandler.Close),
		api.Auth(jwtManager),
	))
	mux.Handle("GET /api/v1/sessions/{id}/context", api.Chain(
		http.HandlerFunc(sessionHandler.GetContext),
		api.Auth(jwtManager),
	))
	mux.Handle("GET /api/v1/sessions/{id}/assumptions", api.Chain(
		http.HandlerFunc(sessionHandler.GetAssumptions),
		api.Auth(jwtManager),
	))
	mux.Handle("GET /api/v1/sessions/{id}/entries", api.Chain(
		http.HandlerFunc(entryHandler.ListBySession),
		api.Auth(jwtManager),
	))
	mux.Handle("POST /api/v1/sessions/{id}/entries", api.Chain(
		http.HandlerFunc(entryHandler.CreateInSession),
		api.Auth(jwtManager),
	))

	// Entry routes (protected)
	mux.Handle("POST /api/v1/entries", api.Chain(
		http.HandlerFunc(entryHandler.Create),
		api.Auth(jwtManager),
	))
	mux.Handle("GET /api/v1/entries/{id}", api.Chain(
		http.HandlerFunc(entryHandler.Get),
		api.Auth(jwtManager),
	))
	mux.Handle("PATCH /api/v1/entries/{id}/assumption", api.Chain(
		http.HandlerFunc(entryHandler.UpdateAssumption),
		api.Auth(jwtManager),
	))
	mux.Handle("POST /api/v1/entries/{id}/challenge", api.Chain(
		http.HandlerFunc(entryHandler.Challenge),
		api.Auth(jwtManager),
	))
	mux.Handle("POST /api/v1/entries/search", api.Chain(
		http.HandlerFunc(entryHandler.SearchSimilar),
		api.Auth(jwtManager),
	))

	// Metrics routes (protected)
	mux.Handle("GET /api/v1/metrics/csi", api.Chain(
		http.HandlerFunc(metricsHandler.GetCSI),
		api.Auth(jwtManager),
	))
	mux.Handle("GET /api/v1/metrics/stats", api.Chain(
		http.HandlerFunc(metricsHandler.GetStats),
		api.Auth(jwtManager),
	))

	// AI routes (protected)
	mux.Handle("POST /api/v1/ai/chat", api.Chain(
		http.HandlerFunc(aiHandler.Chat),
		api.Auth(jwtManager),
	))
	mux.Handle("POST /api/v1/ai/challenge", api.Chain(
		http.HandlerFunc(aiHandler.CreateChallenge),
		api.Auth(jwtManager),
	))
	mux.Handle("GET /api/v1/sessions/{id}/challenges/suggested", api.Chain(
		http.HandlerFunc(aiHandler.GetSuggestedChallenges),
		api.Auth(jwtManager),
	))
	mux.Handle("POST /api/v1/sessions/{id}/reflection-prompt", api.Chain(
		http.HandlerFunc(aiHandler.GenerateReflectionPrompt),
		api.Auth(jwtManager),
	))
	mux.Handle("POST /api/v1/sessions/{id}/analyze-assumptions", api.Chain(
		http.HandlerFunc(aiHandler.AnalyzeAssumptions),
		api.Auth(jwtManager),
	))

	// ═══════════════════════════════════════════════════════════════════════════════
	// MIDDLEWARE STACK
	// ═══════════════════════════════════════════════════════════════════════════════

	// Apply global middleware
	handler := api.Chain(
		mux,
		api.Recovery(logger),
		api.Logging(logger),
		api.SecurityHeaders,
		api.CORS(api.DefaultCORSConfig()),
	)

	// ═══════════════════════════════════════════════════════════════════════════════
	// SERVER
	// ═══════════════════════════════════════════════════════════════════════════════

	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		slog.Info("HTTP server starting", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server error", "error", err)
			cancel()
		}
	}()

	// Wait for shutdown signal
	select {
	case sig := <-sigChan:
		slog.Info("Received shutdown signal", "signal", sig)
	case <-ctx.Done():
		slog.Info("Context cancelled")
	}

	// Graceful shutdown
	slog.Info("Shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server shutdown error", "error", err)
	}

	slog.Info("Server stopped")
}
