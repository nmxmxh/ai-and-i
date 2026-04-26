package user

import "errors"

// User service errors
var (
	// Validation errors
	ErrMissingEmail     = errors.New("email is required")
	ErrMissingPassword  = errors.New("password is required")
	ErrPasswordTooShort = errors.New("password must be at least 8 characters")
	ErrMissingAPIKey    = errors.New("api key is required")
	ErrInvalidProvider  = errors.New("invalid api key provider")

	// Authentication errors
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid token")
	ErrInvalidResetToken  = errors.New("invalid or expired reset token")

	// User state errors
	ErrUserNotFound      = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already registered")
	ErrAccountSuspended  = errors.New("account is suspended")

	// API key errors
	ErrAPIKeyNotFound = errors.New("api key not found")
)
