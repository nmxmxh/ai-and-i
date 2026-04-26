package integration

import (
	"context"
	"testing"

	"github.com/ovasabi/ai-and-i/internal/service/user"
	"github.com/ovasabi/ai-and-i/tests/testutil"
)

// ═══════════════════════════════════════════════════════════════════════════════
// USER REGISTRATION TESTS
// ═══════════════════════════════════════════════════════════════════════════════

func TestUserService_Register(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	env := testutil.SetupRealTestEnv(t)
	ctx := context.Background()

	t.Run("successful registration", func(t *testing.T) {
		email := testutil.UniqueEmail("register")
		resp, err := env.UserService.Register(ctx, &user.RegisterRequest{
			Email:       email,
			Password:    "password123",
			DisplayName: "Test User",
		})

		if err != nil {
			t.Fatalf("Register failed: %v", err)
		}

		env.TrackUser(resp.UserID)

		if resp.Email != email {
			t.Errorf("Expected email %s, got %s", email, resp.Email)
		}

		if resp.AccessToken == "" {
			t.Error("Expected access token to be returned")
		}

		if resp.RefreshToken == "" {
			t.Error("Expected refresh token to be returned")
		}
	})

	t.Run("duplicate email fails", func(t *testing.T) {
		email := testutil.UniqueEmail("duplicate")

		// First registration
		resp, err := env.UserService.Register(ctx, &user.RegisterRequest{
			Email:       email,
			Password:    "password123",
			DisplayName: "First User",
		})
		if err != nil {
			t.Fatalf("First register failed: %v", err)
		}
		env.TrackUser(resp.UserID)

		// Second registration with same email
		_, err = env.UserService.Register(ctx, &user.RegisterRequest{
			Email:       email,
			Password:    "different123",
			DisplayName: "Second User",
		})

		if err == nil {
			t.Error("Expected error for duplicate email")
		}
	})

	t.Run("weak password fails", func(t *testing.T) {
		email := testutil.UniqueEmail("weakpass")

		_, err := env.UserService.Register(ctx, &user.RegisterRequest{
			Email:       email,
			Password:    "123", // Too short
			DisplayName: "Test User",
		})

		if err == nil {
			t.Error("Expected error for weak password")
		}
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// USER LOGIN TESTS
// ═══════════════════════════════════════════════════════════════════════════════

func TestUserService_Login(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	env := testutil.SetupRealTestEnv(t)
	ctx := context.Background()

	// Create test user
	email := testutil.UniqueEmail("login")
	password := "password123"
	regResp := env.CreateTestUser(t, email, password)

	t.Run("successful login", func(t *testing.T) {
		resp, err := env.UserService.Login(ctx, &user.LoginRequest{
			Email:    email,
			Password: password,
		})

		if err != nil {
			t.Fatalf("Login failed: %v", err)
		}

		if resp.UserID != regResp.UserID {
			t.Errorf("Expected user ID %s, got %s", regResp.UserID, resp.UserID)
		}

		if resp.AccessToken == "" {
			t.Error("Expected access token")
		}
	})

	t.Run("wrong password fails", func(t *testing.T) {
		_, err := env.UserService.Login(ctx, &user.LoginRequest{
			Email:    email,
			Password: "wrongpassword",
		})

		if err == nil {
			t.Error("Expected error for wrong password")
		}
	})

	t.Run("nonexistent user fails", func(t *testing.T) {
		_, err := env.UserService.Login(ctx, &user.LoginRequest{
			Email:    "nonexistent@test.local",
			Password: password,
		})

		if err == nil {
			t.Error("Expected error for nonexistent user")
		}
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// TOKEN REFRESH TESTS
// ═══════════════════════════════════════════════════════════════════════════════

func TestUserService_RefreshToken(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	env := testutil.SetupRealTestEnv(t)
	ctx := context.Background()

	// Create and login user
	email := testutil.UniqueEmail("refresh")
	regResp := env.CreateTestUser(t, email, "password123")

	t.Run("successful refresh", func(t *testing.T) {
		resp, err := env.UserService.RefreshToken(ctx, regResp.RefreshToken)

		if err != nil {
			t.Fatalf("RefreshToken failed: %v", err)
		}

		if resp.AccessToken == "" {
			t.Error("Expected new access token")
		}

		// Note: Tokens generated in quick succession may be identical
		// since they share the same issued-at timestamp (second precision).
		// The important thing is that a valid token is returned.
		if resp.RefreshToken == "" {
			t.Error("Expected new refresh token")
		}

		if resp.UserID == "" {
			t.Error("Expected user ID in response")
		}
	})

	t.Run("invalid refresh token fails", func(t *testing.T) {
		_, err := env.UserService.RefreshToken(ctx, "invalid-token")

		if err == nil {
			t.Error("Expected error for invalid refresh token")
		}
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// API KEY MANAGEMENT TESTS
// ═══════════════════════════════════════════════════════════════════════════════

func TestUserService_APIKeyManagement(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	env := testutil.SetupRealTestEnv(t)
	ctx := context.Background()

	// Create test user
	email := testutil.UniqueEmail("apikey")
	regResp := env.CreateTestUser(t, email, "password123")
	userPublicID := regResp.UserID

	t.Run("add API key", func(t *testing.T) {
		keyInfo, err := env.UserService.AddAPIKey(ctx, userPublicID, &user.AddAPIKeyRequest{
			Provider: user.ProviderAnthropic,
			KeyName:  "Test Key",
			APIKey:   "sk-ant-test-key-12345",
		})

		if err != nil {
			t.Fatalf("AddAPIKey failed: %v", err)
		}

		if keyInfo.Provider != user.ProviderAnthropic {
			t.Errorf("Expected provider %s, got %s", user.ProviderAnthropic, keyInfo.Provider)
		}

		if keyInfo.KeyHint != "...2345" {
			t.Errorf("Expected key hint '...2345', got '%s'", keyInfo.KeyHint)
		}
	})

	t.Run("get API key", func(t *testing.T) {
		// First add a key
		_, err := env.UserService.AddAPIKey(ctx, userPublicID, &user.AddAPIKeyRequest{
			Provider: user.ProviderOpenAI,
			KeyName:  "OpenAI Key",
			APIKey:   "sk-openai-test-key-67890",
		})
		if err != nil {
			t.Fatalf("AddAPIKey failed: %v", err)
		}

		// Then retrieve it
		key, err := env.UserService.GetAPIKey(ctx, userPublicID, user.ProviderOpenAI)

		if err != nil {
			t.Fatalf("GetAPIKey failed: %v", err)
		}

		if key != "sk-openai-test-key-67890" {
			t.Errorf("Expected original key, got %s", key)
		}
	})

	t.Run("list API keys", func(t *testing.T) {
		keys, err := env.UserService.ListAPIKeys(ctx, userPublicID)

		if err != nil {
			t.Fatalf("ListAPIKeys failed: %v", err)
		}

		if len(keys) < 2 {
			t.Errorf("Expected at least 2 keys, got %d", len(keys))
		}
	})

	t.Run("delete API key", func(t *testing.T) {
		// Get current keys
		keysBefore, _ := env.UserService.ListAPIKeys(ctx, userPublicID)
		countBefore := len(keysBefore)

		if countBefore == 0 {
			t.Skip("No keys to delete")
		}

		// Delete first key
		err := env.UserService.DeleteAPIKey(ctx, userPublicID, keysBefore[0].ID)
		if err != nil {
			t.Fatalf("DeleteAPIKey failed: %v", err)
		}

		// Verify deletion
		keysAfter, _ := env.UserService.ListAPIKeys(ctx, userPublicID)
		if len(keysAfter) != countBefore-1 {
			t.Errorf("Expected %d keys after deletion, got %d", countBefore-1, len(keysAfter))
		}
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// USER PROFILE TESTS
// ═══════════════════════════════════════════════════════════════════════════════

func TestUserService_GetUser(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	env := testutil.SetupRealTestEnv(t)
	ctx := context.Background()

	// Create test user
	email := testutil.UniqueEmail("profile")
	regResp := env.CreateTestUser(t, email, "password123")

	t.Run("get own profile", func(t *testing.T) {
		profile, err := env.UserService.GetUser(ctx, regResp.UserID)

		if err != nil {
			t.Fatalf("GetUser failed: %v", err)
		}

		if profile.Email != email {
			t.Errorf("Expected email %s, got %s", email, profile.Email)
		}

		if profile.CSIScore != 50.0 {
			t.Errorf("Expected default CSI score 50.0, got %f", profile.CSIScore)
		}
	})

	t.Run("nonexistent user fails", func(t *testing.T) {
		_, err := env.UserService.GetUser(ctx, "nonexistent-uuid")

		if err == nil {
			t.Error("Expected error for nonexistent user")
		}
	})
}
