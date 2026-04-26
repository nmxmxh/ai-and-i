package handlers

import (
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ovasabi/ai-and-i/internal/api"
	"github.com/ovasabi/ai-and-i/internal/service/ai"
	"github.com/ovasabi/ai-and-i/internal/service/challenge"
	"github.com/ovasabi/ai-and-i/internal/service/journal"
)

// AIHandler handles AI-related endpoints
type AIHandler struct {
	aiService        *ai.Service
	challengeService *challenge.Service
	journalService   *journal.Service
	pool             *pgxpool.Pool
	logger           *slog.Logger
}

// NewAIHandler creates a new AI handler
func NewAIHandler(
	aiService *ai.Service,
	challengeService *challenge.Service,
	journalService *journal.Service,
	pool *pgxpool.Pool,
	logger *slog.Logger,
) *AIHandler {
	return &AIHandler{
		aiService:        aiService,
		challengeService: challengeService,
		journalService:   journalService,
		pool:             pool,
		logger:           logger,
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// CHALLENGE ENDPOINTS
// ═══════════════════════════════════════════════════════════════════════════════

// CreateChallengeRequest represents a request to create a challenge
type CreateChallengeRequest struct {
	EntryID       string `json:"entry_id"`
	ChallengeType string `json:"challenge_type"` // devils_advocate, blind_spot_explorer, etc.
}

// CreateChallenge generates an AI challenge for an entry
// POST /api/v1/ai/challenge
func (h *AIHandler) CreateChallenge(w http.ResponseWriter, r *http.Request) {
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

	var req CreateChallengeRequest
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	// Parse entry ID
	entryUUID, err := uuid.Parse(req.EntryID)
	if err != nil {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid entry id")
		return
	}

	// Get entry and verify ownership
	entry, err := h.journalService.GetEntry(r.Context(), entryUUID)
	if err != nil {
		api.WriteError(w, http.StatusNotFound, err)
		return
	}

	if entry.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	// Get session context
	sessionCtx, err := h.journalService.GetSessionContext(r.Context(), entry.SessionID)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	// Validate challenge type
	challengeType := challenge.Type(req.ChallengeType)
	if !challenge.ValidTypes[challengeType] {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid challenge type")
		return
	}

	// Create challenge
	ch, err := h.challengeService.Create(r.Context(), &challenge.CreateRequest{
		SessionID:    entry.SessionID,
		EntryID:      entry.ID,
		Type:         challengeType,
		CWFContext:   sessionCtx.CWF,
		EntryContent: entry.Content,
	})
	if err != nil {
		h.logger.Error("failed to create challenge",
			"entry_id", entry.ID,
			"type", req.ChallengeType,
			"error", err,
		)
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusCreated, ch)
}

// GetSuggestedChallenges returns suggested challenges for a session
// GET /api/v1/sessions/{id}/challenges/suggested
func (h *AIHandler) GetSuggestedChallenges(w http.ResponseWriter, r *http.Request) {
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

	// Get session and verify ownership
	session, err := h.journalService.GetSession(r.Context(), sessionUUID)
	if err != nil {
		api.WriteError(w, http.StatusNotFound, err)
		return
	}

	if session.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	// Get suggested challenges
	suggestions, err := h.challengeService.SuggestForSession(r.Context(), session.ID)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]any{
		"suggestions": suggestions,
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// AI INTERACTION ENDPOINTS
// ═══════════════════════════════════════════════════════════════════════════════

// ChatRequest represents a chat request
type ChatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
}

// ChatResponse represents a chat response
type ChatResponse struct {
	Response    string `json:"response"`
	InputTokens int    `json:"input_tokens"`
	OutputTokens int   `json:"output_tokens"`
}

// Chat sends a message to the AI with session context
// POST /api/v1/ai/chat
func (h *AIHandler) Chat(w http.ResponseWriter, r *http.Request) {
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

	var req ChatRequest
	if err := api.ReadJSON(r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if req.Message == "" {
		api.WriteErrorMessage(w, http.StatusBadRequest, "message is required")
		return
	}

	// Parse session ID
	sessionUUID, err := uuid.Parse(req.SessionID)
	if err != nil {
		api.WriteErrorMessage(w, http.StatusBadRequest, "invalid session id")
		return
	}

	// Get session and verify ownership
	session, err := h.journalService.GetSession(r.Context(), sessionUUID)
	if err != nil {
		api.WriteError(w, http.StatusNotFound, err)
		return
	}

	if session.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	// Get session context
	sessionCtx, err := h.journalService.GetSessionContext(r.Context(), session.ID)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	// Send to AI
	messages := []ai.Message{
		{Role: "user", Content: req.Message},
	}
	result, err := h.aiService.ChatWithContext(r.Context(), sessionCtx.CWF, messages)
	if err != nil {
		h.logger.Error("ai chat failed",
			"session_id", session.ID,
			"error", err,
		)
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, ChatResponse{
		Response:     result.Text,
		InputTokens:  result.InputTokens,
		OutputTokens: result.OutputTokens,
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// REFLECTION ENDPOINTS
// ═══════════════════════════════════════════════════════════════════════════════

// GenerateReflectionPrompt generates a reflection prompt for a session
// POST /api/v1/sessions/{id}/reflection-prompt
func (h *AIHandler) GenerateReflectionPrompt(w http.ResponseWriter, r *http.Request) {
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

	// Get session and verify ownership
	session, err := h.journalService.GetSession(r.Context(), sessionUUID)
	if err != nil {
		api.WriteError(w, http.StatusNotFound, err)
		return
	}

	if session.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	// Get session context
	sessionCtx, err := h.journalService.GetSessionContext(r.Context(), session.ID)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	// Generate reflection prompt
	result, err := h.aiService.GenerateReflectionPrompt(r.Context(), sessionCtx.CWF)
	if err != nil {
		h.logger.Error("failed to generate reflection prompt",
			"session_id", session.ID,
			"error", err,
		)
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]string{
		"prompt": result.Text,
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// ANALYSIS ENDPOINTS
// ═══════════════════════════════════════════════════════════════════════════════

// AnalyzeAssumptions analyzes assumptions in a session
// POST /api/v1/sessions/{id}/analyze-assumptions
func (h *AIHandler) AnalyzeAssumptions(w http.ResponseWriter, r *http.Request) {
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

	// Get session and verify ownership
	session, err := h.journalService.GetSession(r.Context(), sessionUUID)
	if err != nil {
		api.WriteError(w, http.StatusNotFound, err)
		return
	}

	if session.UserID != userID {
		api.WriteError(w, http.StatusForbidden, api.ErrForbidden)
		return
	}

	// Get session context
	sessionCtx, err := h.journalService.GetSessionContext(r.Context(), session.ID)
	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	// Analyze assumptions
	result, err := h.aiService.AnalyzeAssumptions(r.Context(), sessionCtx.CWF)
	if err != nil {
		h.logger.Error("failed to analyze assumptions",
			"session_id", session.ID,
			"error", err,
		)
		api.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	api.WriteJSON(w, http.StatusOK, map[string]string{
		"analysis": result.Text,
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// HELPERS
// ═══════════════════════════════════════════════════════════════════════════════

func (h *AIHandler) getUserID(r *http.Request, publicID string) (int64, error) {
	var userID int64
	err := h.pool.QueryRow(r.Context(), `
		SELECT id FROM journal_users WHERE public_id = $1
	`, publicID).Scan(&userID)
	return userID, err
}
