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

// EntryHandler handles entry endpoints
type EntryHandler struct {
	journalService *journal.Service
	pool           *pgxpool.Pool
	logger         *slog.Logger
}

// NewEntryHandler creates a new entry handler
func NewEntryHandler(journalService *journal.Service, pool *pgxpool.Pool, logger *slog.Logger) *EntryHandler {
	return &EntryHandler{
		journalService: journalService,
		pool:           pool,
		logger:         logger,
	}
}

// Create creates a new entry
// POST /api/v1/entries
func (h *EntryHandler) Create(w http.ResponseWriter, r *http.Request) {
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

	var req journal.CreateEntryRequest
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	entry, err := h.journalService.CreateEntry(r.Context(), userID, &req)
	if err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusCreated, entry)
}

// CreateInSession creates a new entry in a specific session
// POST /api/v1/sessions/{id}/entries
func (h *EntryHandler) CreateInSession(w http.ResponseWriter, r *http.Request) {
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

	sessionIDStr := api.PathParam(r, "id")
	sessionUUID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid session id")
		return
	}

	var req journal.CreateEntryRequest
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	// Override session ID from path
	req.SessionID = sessionUUID

	entry, err := h.journalService.CreateEntry(r.Context(), userID, &req)
	if err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusCreated, entry)
}

// Get retrieves an entry by ID
// GET /api/v1/entries/{id}
func (h *EntryHandler) Get(w http.ResponseWriter, r *http.Request) {
	userPublicID := api.GetUserID(r.Context())
	if userPublicID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	idStr := api.PathParam(r, "id")
	entryUUID, err := uuid.Parse(idStr)
	if err != nil {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid entry id")
		return
	}

	entry, err := h.journalService.GetEntry(r.Context(), entryUUID)
	if err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	// Verify ownership
	userID, _ := h.getUserID(r, userPublicID)
	if entry.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	api.WriteJSON(w, http.StatusOK, entry)
}

// ListBySession lists entries for a session
// GET /api/v1/sessions/{id}/entries
func (h *EntryHandler) ListBySession(w http.ResponseWriter, r *http.Request) {
	userPublicID := api.GetUserID(r.Context())
	if userPublicID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	sessionIDStr := api.PathParam(r, "id")
	sessionUUID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid session id")
		return
	}

	// Get session to verify ownership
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

	entries, err := h.journalService.ListSessionEntries(r.Context(), session.ID)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]any{
		"entries": entries,
	})
}

// UpdateAssumption updates an assumption's status
// PATCH /api/v1/entries/{id}/assumption
func (h *EntryHandler) UpdateAssumption(w http.ResponseWriter, r *http.Request) {
	userPublicID := api.GetUserID(r.Context())
	if userPublicID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	idStr := api.PathParam(r, "id")
	entryUUID, err := uuid.Parse(idStr)
	if err != nil {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid entry id")
		return
	}

	// Get entry to verify ownership
	entry, err := h.journalService.GetEntry(r.Context(), entryUUID)
	if err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	userID, _ := h.getUserID(r, userPublicID)
	if entry.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	// Verify it's an assumption
	if entry.EntryType != "assumption" {
		api.WriteErrorMessage(w, http.StatusBadRequest, "entry is not an assumption")
		return
	}

	var req journal.UpdateAssumptionRequest
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err := h.journalService.UpdateAssumptionStatus(r.Context(), entry.ID, &req); err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Assumption status updated",
	})
}

// Challenge challenges an assumption
// POST /api/v1/entries/{id}/challenge
func (h *EntryHandler) Challenge(w http.ResponseWriter, r *http.Request) {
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

	idStr := api.PathParam(r, "id")
	entryUUID, err := uuid.Parse(idStr)
	if err != nil {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid entry id")
		return
	}

	// Get entry to verify ownership
	entry, err := h.journalService.GetEntry(r.Context(), entryUUID)
	if err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	if entry.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	// Get session ID
	session, err := h.journalService.GetSessionByID(r.Context(), entry.SessionID)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	var req struct {
		Challenge string `json:"challenge"`
	}
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if req.Challenge == "" {
		api.WriteErrorMessage(w, http.StatusBadRequest, "challenge content is required")
		return
	}

	challengeEntry, err := h.journalService.ChallengeAssumption(r.Context(), userID, session.ID, entry.ID, req.Challenge)
	if err != nil {
		status := h.mapJournalError(err)
		api.WriteError(w, status, err)
		return
	}

	api.WriteJSON(w, http.StatusCreated, challengeEntry)
}

// SearchSimilar finds semantically similar entries
// POST /api/v1/entries/search
func (h *EntryHandler) SearchSimilar(w http.ResponseWriter, r *http.Request) {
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

	var req struct {
		Query         string   `json:"query"`
		Embedding     []float32 `json:"embedding"`
		TopK          int      `json:"top_k"`
		MinSimilarity float64  `json:"min_similarity"`
	}
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if len(req.Embedding) == 0 {
		api.WriteErrorMessage(w, http.StatusBadRequest, "embedding is required for semantic search")
		return
	}

	results, err := h.journalService.SearchSimilarEntries(r.Context(), userID, req.Embedding, &journal.SearchSimilarRequest{
		Query:         req.Query,
		TopK:          req.TopK,
		MinSimilarity: req.MinSimilarity,
	})
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]any{
		"results": results,
	})
}

// getUserID gets internal user ID from public ID
func (h *EntryHandler) getUserID(r *http.Request, publicID string) (int64, error) {
	var userID int64
	err := h.pool.QueryRow(r.Context(), `
		SELECT id FROM journal_users WHERE public_id = $1
	`, publicID).Scan(&userID)
	return userID, err
}

// mapJournalError maps journal service errors to HTTP status codes
func (h *EntryHandler) mapJournalError(err error) int {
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

// parseEntryID parses entry ID from string
func parseEntryID(s string) (int64, uuid.UUID, error) {
	// Try UUID first
	if uid, err := uuid.Parse(s); err == nil {
		return 0, uid, nil
	}
	// Try int64
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, uuid.Nil, errors.New("invalid entry id")
	}
	return id, uuid.Nil, nil
}
