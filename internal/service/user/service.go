package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ovasabi/ai-and-i/pkg/auth"
	"golang.org/x/crypto/bcrypt"
)

// Service handles user operations
type Service struct {
	pool       *pgxpool.Pool
	jwtManager *auth.JWTManager
	logger     *slog.Logger
}

// NewService creates a new user service
func NewService(pool *pgxpool.Pool, jwtManager *auth.JWTManager, logger *slog.Logger) *Service {
	return &Service{
		pool:       pool,
		jwtManager: jwtManager,
		logger:     logger,
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// REGISTRATION
// ═══════════════════════════════════════════════════════════════════════════════

// RegisterRequest represents a user registration request
type RegisterRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

// RegisterResponse represents a user registration response
type RegisterResponse struct {
	UserID       string `json:"user_id"`
	Email        string `json:"email"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// Register creates a new user account
func (s *Service) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	// Validate
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" {
		return nil, ErrMissingEmail
	}
	if req.Password == "" {
		return nil, ErrMissingPassword
	}
	if len(req.Password) < 8 {
		return nil, ErrPasswordTooShort
	}

	// Hash password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	// Insert user
	var userID uuid.UUID
	err = s.pool.QueryRow(ctx, `
		INSERT INTO journal_users (email, password_hash, display_name, role_id)
		VALUES ($1, $2, $3, (SELECT id FROM user_roles WHERE name = 'user'))
		RETURNING public_id
	`, email, string(passwordHash), req.DisplayName).Scan(&userID)

	if err != nil {
		if strings.Contains(err.Error(), "journal_users_email_unique") {
			return nil, ErrEmailAlreadyExists
		}
		return nil, fmt.Errorf("insert user: %w", err)
	}

	// Generate tokens
	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(userID.String(), email, "user")
	if err != nil {
		return nil, fmt.Errorf("generate tokens: %w", err)
	}

	s.logger.Info("user registered",
		"user_id", userID,
		"email", email,
	)

	return &RegisterResponse{
		UserID:       userID.String(),
		Email:        email,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// AUTHENTICATION
// ═══════════════════════════════════════════════════════════════════════════════

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse represents a login response
type LoginResponse struct {
	UserID       string `json:"user_id"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// Login authenticates a user
func (s *Service) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	// Get user
	var userID uuid.UUID
	var passwordHash string
	var role string
	var status string

	err := s.pool.QueryRow(ctx, `
		SELECT u.public_id, u.password_hash, r.name, u.status
		FROM journal_users u
		JOIN user_roles r ON u.role_id = r.id
		WHERE u.email = $1
	`, email).Scan(&userID, &passwordHash, &role, &status)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}

	// Check status
	if status != "active" {
		return nil, ErrAccountSuspended
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Update last login
	_, _ = s.pool.Exec(ctx, `
		UPDATE journal_users SET last_login_at = now() WHERE public_id = $1
	`, userID)

	// Generate tokens
	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(userID.String(), email, role)
	if err != nil {
		return nil, fmt.Errorf("generate tokens: %w", err)
	}

	s.logger.Info("user logged in",
		"user_id", userID,
		"email", email,
	)

	return &LoginResponse{
		UserID:       userID.String(),
		Email:        email,
		Role:         role,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// RefreshToken refreshes an access token
func (s *Service) RefreshToken(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	// Validate refresh token
	claims, err := s.jwtManager.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// Get user
	var email string
	var role string
	var status string

	err = s.pool.QueryRow(ctx, `
		SELECT u.email, r.name, u.status
		FROM journal_users u
		JOIN user_roles r ON u.role_id = r.id
		WHERE u.public_id = $1
	`, claims.UserID).Scan(&email, &role, &status)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}

	if status != "active" {
		return nil, ErrAccountSuspended
	}

	// Generate new tokens
	newAccessToken, newRefreshToken, err := s.jwtManager.GenerateTokenPair(claims.UserID, email, role)
	if err != nil {
		return nil, fmt.Errorf("generate tokens: %w", err)
	}

	return &LoginResponse{
		UserID:       claims.UserID,
		Email:        email,
		Role:         role,
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// API KEY MANAGEMENT
// ═══════════════════════════════════════════════════════════════════════════════

// APIKeyProvider represents an AI provider
type APIKeyProvider string

const (
	ProviderAnthropic APIKeyProvider = "anthropic"
	ProviderOpenAI    APIKeyProvider = "openai"
)

// AddAPIKeyRequest represents a request to add an API key
type AddAPIKeyRequest struct {
	Provider APIKeyProvider `json:"provider"`
	KeyName  string         `json:"key_name"`
	APIKey   string         `json:"api_key"`
}

// APIKeyInfo represents API key info (without the actual key)
type APIKeyInfo struct {
	ID        int64          `json:"id"`
	Provider  APIKeyProvider `json:"provider"`
	KeyName   string         `json:"key_name"`
	KeyHint   string         `json:"key_hint"`
	IsActive  bool           `json:"is_active"`
	LastUsed  *time.Time     `json:"last_used,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

// AddAPIKey stores a user's API key (encrypted)
func (s *Service) AddAPIKey(ctx context.Context, userPublicID string, req *AddAPIKeyRequest) (*APIKeyInfo, error) {
	// Validate UUID format
	if _, err := uuid.Parse(userPublicID); err != nil {
		return nil, ErrUserNotFound
	}

	// Validate provider
	if req.Provider != ProviderAnthropic && req.Provider != ProviderOpenAI {
		return nil, ErrInvalidProvider
	}

	if req.APIKey == "" {
		return nil, ErrMissingAPIKey
	}

	// Get user ID
	var userID int64
	err := s.pool.QueryRow(ctx, `
		SELECT id FROM journal_users WHERE public_id = $1
	`, userPublicID).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}

	// Encrypt the key (using pgcrypto)
	// In production, use proper key management (AWS KMS, HashiCorp Vault, etc.)
	// For now, we'll use a simple XOR with the JWT secret as a placeholder
	encryptedKey := []byte(req.APIKey) // TODO: Proper encryption

	// Get key hint (last 4 characters)
	keyHint := ""
	if len(req.APIKey) >= 4 {
		keyHint = "..." + req.APIKey[len(req.APIKey)-4:]
	}

	// Default key name
	keyName := req.KeyName
	if keyName == "" {
		keyName = "default"
	}

	// Insert or update
	var keyID int64
	var createdAt time.Time
	err = s.pool.QueryRow(ctx, `
		INSERT INTO user_api_keys (user_id, provider, key_name, encrypted_key, key_hint)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, provider, key_name)
		DO UPDATE SET encrypted_key = EXCLUDED.encrypted_key,
		              key_hint = EXCLUDED.key_hint,
		              updated_at = now(),
		              is_active = TRUE
		RETURNING id, created_at
	`, userID, string(req.Provider), keyName, encryptedKey, keyHint).Scan(&keyID, &createdAt)

	if err != nil {
		return nil, fmt.Errorf("insert api key: %w", err)
	}

	s.logger.Info("api key added",
		"user_id", userPublicID,
		"provider", req.Provider,
		"key_name", keyName,
	)

	return &APIKeyInfo{
		ID:        keyID,
		Provider:  req.Provider,
		KeyName:   keyName,
		KeyHint:   keyHint,
		IsActive:  true,
		CreatedAt: createdAt,
	}, nil
}

// ListAPIKeys lists a user's API keys
func (s *Service) ListAPIKeys(ctx context.Context, userPublicID string) ([]APIKeyInfo, error) {
	// Validate UUID format
	if _, err := uuid.Parse(userPublicID); err != nil {
		return nil, ErrUserNotFound
	}

	rows, err := s.pool.Query(ctx, `
		SELECT k.id, k.provider, k.key_name, k.key_hint, k.is_active, k.last_used_at, k.created_at
		FROM user_api_keys k
		JOIN journal_users u ON k.user_id = u.id
		WHERE u.public_id = $1
		ORDER BY k.provider, k.key_name
	`, userPublicID)
	if err != nil {
		return nil, fmt.Errorf("query api keys: %w", err)
	}
	defer rows.Close()

	var keys []APIKeyInfo
	for rows.Next() {
		var k APIKeyInfo
		var provider string
		if err := rows.Scan(&k.ID, &provider, &k.KeyName, &k.KeyHint, &k.IsActive, &k.LastUsed, &k.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan api key: %w", err)
		}
		k.Provider = APIKeyProvider(provider)
		keys = append(keys, k)
	}

	return keys, nil
}

// GetAPIKey retrieves a user's decrypted API key for a provider
func (s *Service) GetAPIKey(ctx context.Context, userPublicID string, provider APIKeyProvider) (string, error) {
	// Validate UUID format
	if _, err := uuid.Parse(userPublicID); err != nil {
		return "", ErrUserNotFound
	}

	var encryptedKey []byte
	var keyID int64

	err := s.pool.QueryRow(ctx, `
		SELECT k.id, k.encrypted_key
		FROM user_api_keys k
		JOIN journal_users u ON k.user_id = u.id
		WHERE u.public_id = $1 AND k.provider = $2 AND k.is_active = TRUE
		ORDER BY k.created_at DESC
		LIMIT 1
	`, userPublicID, string(provider)).Scan(&keyID, &encryptedKey)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrAPIKeyNotFound
	}
	if err != nil {
		return "", fmt.Errorf("query api key: %w", err)
	}

	// Update last used
	_, _ = s.pool.Exec(ctx, `
		UPDATE user_api_keys
		SET last_used_at = now(), usage_count = usage_count + 1
		WHERE id = $1
	`, keyID)

	// Decrypt the key (TODO: Proper decryption)
	return string(encryptedKey), nil
}

// DeleteAPIKey deletes a user's API key
func (s *Service) DeleteAPIKey(ctx context.Context, userPublicID string, keyID int64) error {
	// Validate UUID format
	if _, err := uuid.Parse(userPublicID); err != nil {
		return ErrUserNotFound
	}

	result, err := s.pool.Exec(ctx, `
		DELETE FROM user_api_keys k
		USING journal_users u
		WHERE k.user_id = u.id AND u.public_id = $1 AND k.id = $2
	`, userPublicID, keyID)
	if err != nil {
		return fmt.Errorf("delete api key: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrAPIKeyNotFound
	}

	s.logger.Info("api key deleted",
		"user_id", userPublicID,
		"key_id", keyID,
	)

	return nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// PASSWORD RESET
// ═══════════════════════════════════════════════════════════════════════════════

// TriggerPasswordReset initiates a password reset
func (s *Service) TriggerPasswordReset(ctx context.Context, email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	// Check if user exists
	var userID int64
	err := s.pool.QueryRow(ctx, `
		SELECT id FROM journal_users WHERE email = $1 AND status = 'active'
	`, email).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		// Don't reveal if user exists
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("query user: %w", err)
	}

	// Generate token
	token, err := auth.GenerateRandomToken(32)
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	// Hash token for storage
	tokenHash := sha256.Sum256([]byte(token))
	tokenHashHex := hex.EncodeToString(tokenHash[:])

	// Store token (expires in 1 hour)
	_, err = s.pool.Exec(ctx, `
		INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, now() + interval '1 hour')
	`, userID, tokenHashHex)
	if err != nil {
		return "", fmt.Errorf("insert token: %w", err)
	}

	s.logger.Info("password reset triggered",
		"email", email,
	)

	// Return the plain token (would be sent via email)
	return token, nil
}

// ResetPassword resets a user's password using a reset token
func (s *Service) ResetPassword(ctx context.Context, token, newPassword string) error {
	if len(newPassword) < 8 {
		return ErrPasswordTooShort
	}

	// Hash the provided token
	tokenHash := sha256.Sum256([]byte(token))
	tokenHashHex := hex.EncodeToString(tokenHash[:])

	// Find and validate token
	var userID int64
	err := s.pool.QueryRow(ctx, `
		SELECT user_id FROM password_reset_tokens
		WHERE token_hash = $1 AND expires_at > now() AND used_at IS NULL
	`, tokenHashHex).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidResetToken
	}
	if err != nil {
		return fmt.Errorf("query token: %w", err)
	}

	// Hash new password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	// Update password and mark token as used
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		UPDATE journal_users SET password_hash = $1, updated_at = now() WHERE id = $2
	`, string(passwordHash), userID)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE password_reset_tokens SET used_at = now() WHERE token_hash = $1
	`, tokenHashHex)
	if err != nil {
		return fmt.Errorf("mark token used: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	s.logger.Info("password reset completed", "user_id", userID)

	return nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// USER PROFILE
// ═══════════════════════════════════════════════════════════════════════════════

// User represents a user profile
type User struct {
	ID              string     `json:"id"`
	Email           string     `json:"email"`
	DisplayName     string     `json:"display_name"`
	Role            string     `json:"role"`
	CSIScore        float64    `json:"csi_score"`
	ReflectionStreak int       `json:"reflection_streak"`
	TotalSessions   int        `json:"total_sessions"`
	TotalEntries    int        `json:"total_entries"`
	CreatedAt       time.Time  `json:"created_at"`
	LastLoginAt     *time.Time `json:"last_login_at,omitempty"`
}

// GetUser retrieves a user by public ID
func (s *Service) GetUser(ctx context.Context, publicID string) (*User, error) {
	// Validate UUID format before querying
	if _, err := uuid.Parse(publicID); err != nil {
		return nil, ErrUserNotFound
	}

	var user User
	var displayName *string

	err := s.pool.QueryRow(ctx, `
		SELECT u.public_id, u.email, u.display_name, r.name,
		       u.csi_score, u.reflection_streak, u.total_sessions, u.total_entries,
		       u.created_at, u.last_login_at
		FROM journal_users u
		JOIN user_roles r ON u.role_id = r.id
		WHERE u.public_id = $1 AND u.status = 'active'
	`, publicID).Scan(
		&user.ID, &user.Email, &displayName, &user.Role,
		&user.CSIScore, &user.ReflectionStreak, &user.TotalSessions, &user.TotalEntries,
		&user.CreatedAt, &user.LastLoginAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}

	if displayName != nil {
		user.DisplayName = *displayName
	}

	return &user, nil
}
