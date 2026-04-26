package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ovasabi/ai-and-i/internal/api"
	"github.com/ovasabi/ai-and-i/internal/service/journal"
)

// SessionHandler handles session endpoints
type SessionHandler struct {
	journalService *journal.Service
	pool           *pgxpool.Pool
	logger         *slog.Logger
}

// NewSessionHandler creates a new session handler
func NewSessionHandler(journalService *journal.Service, pool *pgxpool.Pool, logger *slog.Logger) *SessionHandler {
	return &SessionHandler{
		journalService: journalService,
		pool:           pool,
		logger:         logger,
	}
}

// Create creates a new session
// POST /api/v1/sessions
func (h *SessionHandler) Create(w http.ResponseWriter, r *http.Request) {
	userPublicID := api.GetUserID(r.Context())
	if userPublicID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	// Get internal user ID
	userID, err := h.getUserID(r, userPublicID)
	if err != nil {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	var req journal.CreateSessionRequest
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	session, err := h.journalService.CreateSession(r.Context(), userID, &req)
	if err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusCreated, session)
}

// Get retrieves a session by ID
// GET /api/v1/sessions/{id}
func (h *SessionHandler) Get(w http.ResponseWriter, r *http.Request) {
	userPublicID := api.GetUserID(r.Context())
	if userPublicID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	idStr := api.PathParam(r, "id")
	sessionUUID, err := uuid.Parse(idStr)
	if err != nil {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid session id")
		return
	}

	session, err := h.journalService.GetSession(r.Context(), sessionUUID)
	if err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	// Verify ownership
	userID, _ := h.getUserID(r, userPublicID)
	if session.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	api.WriteJSON(w, http.StatusOK, session)
}

// List lists user's sessions
// GET /api/v1/sessions
func (h *SessionHandler) List(w http.ResponseWriter, r *http.Request) {
	userPublicID := api.GetUserID(r.Context())
	if userPublicID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	userID, err := h.getUserID(r, userPublicID)
	if err != nil {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	status := api.QueryParam(r, "status")
	limit := api.QueryParamInt(r, "limit", 20)
	offset := api.QueryParamInt(r, "offset", 0)

	sessions, err := h.journalService.ListUserSessions(r.Context(), userID, status, limit, offset)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]any{
		"sessions": sessions,
		"limit":    limit,
		"offset":   offset,
	})
}

// Close closes a session
// POST /api/v1/sessions/{id}/close
func (h *SessionHandler) Close(w http.ResponseWriter, r *http.Request) {
	userPublicID := api.GetUserID(r.Context())
	if userPublicID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	idStr := api.PathParam(r, "id")
	sessionUUID, err := uuid.Parse(idStr)
	if err != nil {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid session id")
		return
	}

	// Get session and verify ownership
	session, err := h.journalService.GetSession(r.Context(), sessionUUID)
	if err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	userID, _ := h.getUserID(r, userPublicID)
	if session.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	if err := h.journalService.CloseSession(r.Context(), session.ID); err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Session closed",
	})
}

// GetContext retrieves the CWF context for a session
// GET /api/v1/sessions/{id}/context
func (h *SessionHandler) GetContext(w http.ResponseWriter, r *http.Request) {
	userPublicID := api.GetUserID(r.Context())
	if userPublicID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	idStr := api.PathParam(r, "id")
	sessionUUID, err := uuid.Parse(idStr)
	if err != nil {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid session id")
		return
	}

	// Get session and verify ownership
	session, err := h.journalService.GetSession(r.Context(), sessionUUID)
	if err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	userID, _ := h.getUserID(r, userPublicID)
	if session.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	ctx, err := h.journalService.GetSessionContext(r.Context(), session.ID)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, ctx)
}

// GetAssumptions retrieves all assumptions for a session
// GET /api/v1/sessions/{id}/assumptions
func (h *SessionHandler) GetAssumptions(w http.ResponseWriter, r *http.Request) {
	userPublicID := api.GetUserID(r.Context())
	if userPublicID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	idStr := api.PathParam(r, "id")
	sessionUUID, err := uuid.Parse(idStr)
	if err != nil {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid session id")
		return
	}

	session, err := h.journalService.GetSession(r.Context(), sessionUUID)
	if err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	userID, _ := h.getUserID(r, userPublicID)
	if session.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	assumptions, err := h.journalService.GetSessionAssumptions(r.Context(), session.ID)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]any{
		"assumptions": assumptions,
	})
}

// getUserID gets internal user ID from public ID
func (h *SessionHandler) getUserID(r *http.Request, publicID string) (int64, error) {
	var userID int64
	err := h.pool.QueryRow(r.Context(), `
		SELECT id FROM journal_users WHERE public_id = $1
	`, publicID).Scan(&userID)
	return userID, err
}

// mapJournalError maps journal service errors to HTTP status codes
func (h *SessionHandler) mapJournalError(err error) int {
	switch {
	case errors.Is(err, journal.ErrSessionNotFound),
		errors.Is(err, journal.ErrEntryNotFound):
		return http.StatusNotFound
	case errors.Is(err, journal.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, journal.ErrSessionClosed),
		errors.Is(err, journal.ErrBaselineRequired):
		return http.StatusConflict
	case errors.Is(err, journal.ErrMissingTitle),
		errors.Is(err, journal.ErrMissingContent),
		errors.Is(err, journal.ErrMissingSessionID),
		errors.Is(err, journal.ErrInvalidSessionType),
		errors.Is(err, journal.ErrInvalidEntryType),
		errors.Is(err, journal.ErrInvalidAssumptionStatus),
		errors.Is(err, journal.ErrInvalidChallengeType):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// parseSessionID parses session ID from string (UUID or int64)
func parseSessionID(s string) (int64, uuid.UUID, error) {
	// Try UUID first
	if uid, err := uuid.Parse(s); err == nil {
		return 0, uid, nil
	}
	// Try int64
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, uuid.Nil, errors.New("invalid session id")
	}
	return id, uuid.Nil, nil
}
