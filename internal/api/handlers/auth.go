package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/ovasabi/ai-and-i/internal/api"
	"github.com/ovasabi/ai-and-i/internal/service/user"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	userService *user.Service
	logger      *slog.Logger
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(userService *user.Service, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		logger:      logger,
	}
}

// Register handles user registration
// POST /api/v1/auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req user.RegisterRequest
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	resp, err := h.userService.Register(r.Context(), &req)
	if err != nil {
		status := h.mapUserError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusCreated, resp)
}

// Login handles user login
// POST /api/v1/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req user.LoginRequest
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	resp, err := h.userService.Login(r.Context(), &req)
	if err != nil {
		status := h.mapUserError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, resp)
}

// RefreshToken handles token refresh
// POST /api/v1/auth/refresh
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if req.RefreshToken == "" {
		api.WriteErrorMessage(w, http.StatusBadRequest, "refresh_token is required")
		return
	}

	resp, err := h.userService.RefreshToken(r.Context(), req.RefreshToken)
	if err != nil {
		status := h.mapUserError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, resp)
}

// GetMe returns current user profile
// GET /api/v1/auth/me
func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := api.GetUserID(r.Context())
	if userID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	userProfile, err := h.userService.GetUser(r.Context(), userID)
	if err != nil {
		status := h.mapUserError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, userProfile)
}

// RequestPasswordReset initiates password reset
// POST /api/v1/auth/password-reset
func (h *AuthHandler) RequestPasswordReset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	// Always return success to not reveal if email exists
	_, _ = h.userService.TriggerPasswordReset(r.Context(), req.Email)

	api.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "If the email exists, a password reset link will be sent",
	})
}

// ResetPassword completes password reset
// POST /api/v1/auth/password-reset/confirm
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if req.Token == "" || req.NewPassword == "" {
		api.WriteErrorMessage(w, http.StatusBadRequest, "token and new_password are required")
		return
	}

	if err := h.userService.ResetPassword(r.Context(), req.Token, req.NewPassword); err != nil {
		status := h.mapUserError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Password reset successful",
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// API KEY ENDPOINTS
// ═══════════════════════════════════════════════════════════════════════════════

// ListAPIKeys returns user's API keys
// GET /api/v1/auth/api-keys
func (h *AuthHandler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	userID := api.GetUserID(r.Context())
	if userID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	keys, err := h.userService.ListAPIKeys(r.Context(), userID)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]any{
		"api_keys": keys,
	})
}

// AddAPIKey adds a new API key
// POST /api/v1/auth/api-keys
func (h *AuthHandler) AddAPIKey(w http.ResponseWriter, r *http.Request) {
	userID := api.GetUserID(r.Context())
	if userID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	var req user.AddAPIKeyRequest
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	keyInfo, err := h.userService.AddAPIKey(r.Context(), userID, &req)
	if err != nil {
		status := h.mapUserError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusCreated, keyInfo)
}

// DeleteAPIKey removes an API key
// DELETE /api/v1/auth/api-keys/{id}
func (h *AuthHandler) DeleteAPIKey(w http.ResponseWriter, r *http.Request) {
	userID := api.GetUserID(r.Context())
	if userID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	keyID := api.QueryParamInt64(r, "id", 0)
	if keyID == 0 {
		// Try path parameter
		keyID = api.QueryParamInt64(r, "", 0)
	}

	// Parse from path
	idStr := api.PathParam(r, "id")
	if idStr != "" {
		var err error
		keyID, err = parseID(idStr)
		if err != nil {
			api.WriteError(w, http.StatusBadRequest, err)
			return
		}
	}

	if keyID == 0 {
		api.WriteErrorMessage(w, http.StatusBadRequest, "key id is required")
		return
	}

	if err := h.userService.DeleteAPIKey(r.Context(), userID, keyID); err != nil {
		status := h.mapUserError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "API key deleted",
	})
}

// mapUserError maps user service errors to HTTP status codes
func (h *AuthHandler) mapUserError(err error) int {
	switch {
	case errors.Is(err, user.ErrInvalidCredentials),
		errors.Is(err, user.ErrInvalidToken),
		errors.Is(err, user.ErrInvalidResetToken):
		return http.StatusUnauthorized
	case errors.Is(err, user.ErrAccountSuspended),
		errors.Is(err, user.ErrInvalidProvider):
		return http.StatusForbidden
	case errors.Is(err, user.ErrUserNotFound),
		errors.Is(err, user.ErrAPIKeyNotFound):
		return http.StatusNotFound
	case errors.Is(err, user.ErrEmailAlreadyExists):
		return http.StatusConflict
	case errors.Is(err, user.ErrMissingEmail),
		errors.Is(err, user.ErrMissingPassword),
		errors.Is(err, user.ErrPasswordTooShort),
		errors.Is(err, user.ErrMissingAPIKey):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// parseID parses an int64 ID from string
func parseID(s string) (int64, error) {
	if s == "" {
		return 0, errors.New("id is required")
	}
	var id int64
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errors.New("invalid id")
		}
		id = id*10 + int64(c-'0')
	}
	return id, nil
}
