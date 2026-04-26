package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration
type Config struct {
	App      AppConfig
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	AI       AIConfig
	Arena    ArenaConfig
	JWT      JWTConfig
}

type AppConfig struct {
	Name     string
	Env      string
	LogLevel string
}

type ServerConfig struct {
	Host    string
	Port    int
	MCPPort int
}

type DatabaseConfig struct {
	URL          string
	Host         string
	Port         int
	User         string
	Password     string
	Name         string
	SSLMode      string
	PoolMaxConns int
	PoolMinConns int
}

type RedisConfig struct {
	URL      string
	Host     string
	Port     int
	Password string
	DB       int
}

type AIConfig struct {
	AnthropicAPIKey    string
	AnthropicModel     string
	OpenAIAPIKey       string
	OpenAIEmbeddingModel string
}

type ArenaConfig struct {
	DefaultSizeMB   int
	MaxEntries      int
	CWFCacheSizeKB  int
	EmbeddingDim    int
}

type JWTConfig struct {
	Secret      string
	ExpiryHours int
}

// Load reads configuration from environment variables
func Load() *Config {
	return &Config{
		App: AppConfig{
			Name:     getEnv("APP_NAME", "ai-and-i"),
			Env:      getEnv("APP_ENV", "development"),
			LogLevel: getEnv("LOG_LEVEL", "debug"),
		},
		Server: ServerConfig{
			Host:    getEnv("SERVER_HOST", "0.0.0.0"),
			Port:    getEnvInt("SERVER_PORT", 8080),
			MCPPort: getEnvInt("MCP_PORT", 8081),
		},
		Database: DatabaseConfig{
			URL:          getEnv("DATABASE_URL", ""),
			Host:         getEnv("DB_HOST", "localhost"),
			Port:         getEnvInt("DB_PORT", 5432),
			User:         getEnv("DB_USER", "aiandi"),
			Password:     getEnv("DB_PASSWORD", "aiandi_secret"),
			Name:         getEnv("DB_NAME", "aiandi"),
			SSLMode:      getEnv("DB_SSLMODE", "disable"),
			PoolMaxConns: getEnvInt("DB_POOL_MAX_CONNS", 20),
			PoolMinConns: getEnvInt("DB_POOL_MIN_CONNS", 2),
		},
		Redis: RedisConfig{
			URL:      getEnv("REDIS_URL", ""),
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		AI: AIConfig{
			AnthropicAPIKey:      getEnv("ANTHROPIC_API_KEY", ""),
			AnthropicModel:       getEnv("ANTHROPIC_MODEL", "claude-sonnet-4-20250514"),
			OpenAIAPIKey:         getEnv("OPENAI_API_KEY", ""),
			OpenAIEmbeddingModel: getEnv("OPENAI_EMBEDDING_MODEL", "text-embedding-3-small"),
		},
		Arena: ArenaConfig{
			DefaultSizeMB:  getEnvInt("ARENA_DEFAULT_SIZE_MB", 8),
			MaxEntries:     getEnvInt("ARENA_MAX_ENTRIES", 256),
			CWFCacheSizeKB: getEnvInt("ARENA_CWF_CACHE_SIZE_KB", 64),
			EmbeddingDim:   getEnvInt("ARENA_EMBEDDING_DIM", 1536),
		},
		JWT: JWTConfig{
			Secret:      getEnv("JWT_SECRET", "change-me-in-production-min-32-chars"),
			ExpiryHours: getEnvInt("JWT_EXPIRY_HOURS", 24),
		},
	}
}

// GetDatabaseURL returns the database connection string
func (c *Config) GetDatabaseURL() string {
	if c.Database.URL != "" {
		return c.Database.URL
	}
	return "postgres://" + c.Database.User + ":" + c.Database.Password +
		"@" + c.Database.Host + ":" + strconv.Itoa(c.Database.Port) +
		"/" + c.Database.Name + "?sslmode=" + c.Database.SSLMode
}

// GetRedisURL returns the Redis connection string
func (c *Config) GetRedisURL() string {
	if c.Redis.URL != "" {
		return c.Redis.URL
	}
	if c.Redis.Password != "" {
		return "redis://:" + c.Redis.Password + "@" + c.Redis.Host + ":" +
			strconv.Itoa(c.Redis.Port) + "/" + strconv.Itoa(c.Redis.DB)
	}
	return "redis://" + c.Redis.Host + ":" + strconv.Itoa(c.Redis.Port) +
		"/" + strconv.Itoa(c.Redis.DB)
}

// IsDevelopment returns true if running in development mode
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "development" || c.App.Env == "dev"
}

// IsProduction returns true if running in production mode
func (c *Config) IsProduction() bool {
	return c.App.Env == "production" || c.App.Env == "prod"
}

// JWTExpiry returns the JWT token expiry duration
func (c *Config) JWTExpiry() time.Duration {
	return time.Duration(c.JWT.ExpiryHours) * time.Hour
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
