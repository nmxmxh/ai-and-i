package auth

import (
	"testing"
	"time"
)

func TestNewJWTManager(t *testing.T) {
	t.Run("valid secret", func(t *testing.T) {
		manager, err := NewJWTManager(
			"this-is-a-valid-32-character-key",
			15*time.Minute,
			7*24*time.Hour,
		)

		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if manager == nil {
			t.Fatal("Expected manager to be non-nil")
		}
	})

	t.Run("short secret fails", func(t *testing.T) {
		_, err := NewJWTManager(
			"short",
			15*time.Minute,
			7*24*time.Hour,
		)

		if err == nil {
			t.Error("Expected error for short secret")
		}
	})

	t.Run("default expiry values", func(t *testing.T) {
		manager, err := NewJWTManager(
			"this-is-a-valid-32-character-key",
			0, // Use default
			0, // Use default
		)

		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if manager.accessExpiry != DefaultAccessExpiry {
			t.Errorf("Expected default access expiry %v, got %v", DefaultAccessExpiry, manager.accessExpiry)
		}
		if manager.refreshExpiry != DefaultRefreshExpiry {
			t.Errorf("Expected default refresh expiry %v, got %v", DefaultRefreshExpiry, manager.refreshExpiry)
		}
	})
}

func TestJWTManager_GenerateAndValidate(t *testing.T) {
	manager, _ := NewJWTManager(
		"this-is-a-valid-32-character-key",
		15*time.Minute,
		7*24*time.Hour,
	)

	userID := "user-123"
	email := "test@example.com"
	role := "user"

	t.Run("access token roundtrip", func(t *testing.T) {
		token, err := manager.GenerateAccessToken(userID, email, role)
		if err != nil {
			t.Fatalf("GenerateAccessToken failed: %v", err)
		}
		if token == "" {
			t.Fatal("Expected non-empty token")
		}

		claims, err := manager.ValidateAccessToken(token)
		if err != nil {
			t.Fatalf("ValidateAccessToken failed: %v", err)
		}

		if claims.UserID != userID {
			t.Errorf("Expected userID %s, got %s", userID, claims.UserID)
		}
		if claims.Email != email {
			t.Errorf("Expected email %s, got %s", email, claims.Email)
		}
		if claims.Role != role {
			t.Errorf("Expected role %s, got %s", role, claims.Role)
		}
		if claims.TokenType != TokenTypeAccess {
			t.Errorf("Expected token type %s, got %s", TokenTypeAccess, claims.TokenType)
		}
	})

	t.Run("refresh token roundtrip", func(t *testing.T) {
		token, err := manager.GenerateRefreshToken(userID, email, role)
		if err != nil {
			t.Fatalf("GenerateRefreshToken failed: %v", err)
		}

		claims, err := manager.ValidateRefreshToken(token)
		if err != nil {
			t.Fatalf("ValidateRefreshToken failed: %v", err)
		}

		if claims.TokenType != TokenTypeRefresh {
			t.Errorf("Expected token type %s, got %s", TokenTypeRefresh, claims.TokenType)
		}
	})

	t.Run("token pair generation", func(t *testing.T) {
		accessToken, refreshToken, err := manager.GenerateTokenPair(userID, email, role)
		if err != nil {
			t.Fatalf("GenerateTokenPair failed: %v", err)
		}

		if accessToken == "" {
			t.Error("Expected non-empty access token")
		}
		if refreshToken == "" {
			t.Error("Expected non-empty refresh token")
		}
		if accessToken == refreshToken {
			t.Error("Access and refresh tokens should be different")
		}
	})

	t.Run("access token rejected as refresh", func(t *testing.T) {
		accessToken, _ := manager.GenerateAccessToken(userID, email, role)

		_, err := manager.ValidateRefreshToken(accessToken)
		if err == nil {
			t.Error("Expected error when validating access token as refresh token")
		}
		if err != ErrInvalidTokenType {
			t.Errorf("Expected ErrInvalidTokenType, got: %v", err)
		}
	})

	t.Run("refresh token rejected as access", func(t *testing.T) {
		refreshToken, _ := manager.GenerateRefreshToken(userID, email, role)

		_, err := manager.ValidateAccessToken(refreshToken)
		if err == nil {
			t.Error("Expected error when validating refresh token as access token")
		}
		if err != ErrInvalidTokenType {
			t.Errorf("Expected ErrInvalidTokenType, got: %v", err)
		}
	})

	t.Run("invalid token fails validation", func(t *testing.T) {
		_, err := manager.ValidateToken("invalid-token")
		if err == nil {
			t.Error("Expected error for invalid token")
		}
	})

	t.Run("token with wrong secret fails", func(t *testing.T) {
		otherManager, _ := NewJWTManager(
			"a-different-32-character-secret!",
			15*time.Minute,
			7*24*time.Hour,
		)

		token, _ := manager.GenerateAccessToken(userID, email, role)

		_, err := otherManager.ValidateAccessToken(token)
		if err == nil {
			t.Error("Expected error when validating with wrong secret")
		}
	})
}

func TestGenerateRandomToken(t *testing.T) {
	t.Run("generates correct length", func(t *testing.T) {
		token, err := GenerateRandomToken(32)
		if err != nil {
			t.Fatalf("GenerateRandomToken failed: %v", err)
		}

		// Hex encoding doubles the length
		if len(token) != 64 {
			t.Errorf("Expected token length 64, got %d", len(token))
		}
	})

	t.Run("generates unique tokens", func(t *testing.T) {
		token1, _ := GenerateRandomToken(32)
		token2, _ := GenerateRandomToken(32)

		if token1 == token2 {
			t.Error("Expected unique tokens")
		}
	})
}

func TestHashToken(t *testing.T) {
	token := "test-token-123"
	hash := HashToken(token)

	if hash == "" {
		t.Error("Hash should not be empty")
	}
	if hash == token {
		t.Error("Hash should be different from input")
	}
}
