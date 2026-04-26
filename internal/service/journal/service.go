package journal

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ovasabi/ai-and-i/internal/cwf"
	"github.com/ovasabi/ai-and-i/internal/service/ai"
	"github.com/ovasabi/ai-and-i/internal/service/arena"
	contextSvc "github.com/ovasabi/ai-and-i/internal/service/context"
	"github.com/ovasabi/ai-and-i/internal/service/embedding"
)

// Service handles journal business logic
type Service struct {
	repo             *Repository
	arenaManager     *arena.Manager
	embeddingService *embedding.Service
	aiService        *ai.Service
	contextService   *contextSvc.Service
	logger           *slog.Logger
}

// ServiceConfig holds optional service dependencies
type ServiceConfig struct {
	ArenaManager     *arena.Manager
	EmbeddingService *embedding.Service
	AIService        *ai.Service
	ContextService   *contextSvc.Service
}

// NewService creates a new journal service
func NewService(pool *pgxpool.Pool, logger *slog.Logger) *Service {
	return &Service{
		repo:   NewRepository(pool),
		logger: logger,
	}
}

// NewServiceWithConfig creates a new journal service with optional dependencies
func NewServiceWithConfig(pool *pgxpool.Pool, logger *slog.Logger, cfg *ServiceConfig) *Service {
	s := &Service{
		repo:   NewRepository(pool),
		logger: logger,
	}
	if cfg != nil {
		s.arenaManager = cfg.ArenaManager
		s.embeddingService = cfg.EmbeddingService
		s.aiService = cfg.AIService
		s.contextService = cfg.ContextService
	}
	return s
}

// ═══════════════════════════════════════════════════════════════════════════════
// SESSION OPERATIONS
// ═══════════════════════════════════════════════════════════════════════════════

// CreateSession creates a new journal session
func (s *Service) CreateSession(ctx context.Context, userID int64, req *CreateSessionRequest) (*Session, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	session, err := s.repo.CreateSession(ctx, userID, req)
	if err != nil {
		s.logger.Error("failed to create session",
			"user_id", userID,
			"error", err,
		)
		return nil, err
	}

	// Initialize arena for zero-copy session memory
	if s.arenaManager != nil {
		_ = s.arenaManager.GetOrCreate(ctx, session.ID, userID, session.Title, session.SessionType, session.Purpose)
	}

	s.logger.Info("session created",
		"session_id", session.ID,
		"public_id", session.PublicID,
		"user_id", userID,
		"title", session.Title,
	)

	return session, nil
}

// GetSession retrieves a session by public ID
func (s *Service) GetSession(ctx context.Context, publicID uuid.UUID) (*Session, error) {
	return s.repo.GetSession(ctx, publicID)
}

// GetSessionByID retrieves a session by internal ID
func (s *Service) GetSessionByID(ctx context.Context, id int64) (*Session, error) {
	return s.repo.GetSessionByID(ctx, id)
}

// ListUserSessions lists sessions for a user
func (s *Service) ListUserSessions(ctx context.Context, userID int64, status string, limit, offset int) ([]Session, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return s.repo.ListUserSessions(ctx, userID, status, limit, offset)
}

// CloseSession closes an active session
func (s *Service) CloseSession(ctx context.Context, sessionID int64) error {
	if err := s.repo.CloseSession(ctx, sessionID); err != nil {
		s.logger.Error("failed to close session",
			"session_id", sessionID,
			"error", err,
		)
		return err
	}

	s.logger.Info("session closed", "session_id", sessionID)
	return nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// ENTRY OPERATIONS
// ═══════════════════════════════════════════════════════════════════════════════

// CreateEntry creates a new journal entry
func (s *Service) CreateEntry(ctx context.Context, userID int64, req *CreateEntryRequest) (*Entry, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Get session to verify it exists and is active
	session, err := s.repo.GetSession(ctx, req.SessionID)
	if err != nil {
		return nil, err
	}

	if session.Status != "active" {
		return nil, ErrSessionClosed
	}

	// Verify user owns the session
	if session.UserID != userID {
		return nil, ErrForbidden
	}

	// Check if baseline is required
	if !session.BaselineCaptured && req.EntryType != "baseline" {
		return nil, ErrBaselineRequired
	}

	entry, err := s.repo.CreateEntry(ctx, session.ID, userID, req)
	if err != nil {
		s.logger.Error("failed to create entry",
			"session_id", session.ID,
			"entry_type", req.EntryType,
			"error", err,
		)
		return nil, err
	}

	// Add entry to arena for zero-copy access
	if s.arenaManager != nil {
		if a := s.arenaManager.Get(session.ID); a != nil {
			arenaEntry := &arena.Entry{
				ID:        entry.ID,
				Type:      entry.EntryType,
				Content:   entry.Content,
				CreatedAt: entry.CreatedAt,
			}
			if entry.AssumptionStatus != nil {
				arenaEntry.AssumptionStatus = *entry.AssumptionStatus
			}
			if entry.ConfidenceBefore != nil {
				arenaEntry.Confidence = *entry.ConfidenceBefore
			}
			if _, err := a.AddEntry(arenaEntry); err != nil {
				s.logger.Warn("failed to add entry to arena",
					"entry_id", entry.ID,
					"error", err,
				)
			}
		}
	}

	// Generate embedding asynchronously if service is available
	if s.embeddingService != nil {
		go func() {
			emb, err := s.embeddingService.Generate(context.Background(), entry.Content)
			if err != nil {
				s.logger.Warn("failed to generate embedding", "entry_id", entry.ID, "error", err)
				return
			}
			if err := s.repo.UpdateEntryEmbedding(context.Background(), entry.ID, emb); err != nil {
				s.logger.Warn("failed to store embedding", "entry_id", entry.ID, "error", err)
			}
			// Also update arena if available
			if s.arenaManager != nil {
				if a := s.arenaManager.Get(session.ID); a != nil {
					_ = a.SetEmbedding(entry.ID, emb)
				}
			}
		}()
	}

	// Invalidate CWF cache
	if err := s.updateSessionCWFCache(ctx, session.ID); err != nil {
		s.logger.Warn("failed to update cwf cache",
			"session_id", session.ID,
			"error", err,
		)
	}

	s.logger.Info("entry created",
		"entry_id", entry.ID,
		"session_id", session.ID,
		"entry_type", req.EntryType,
	)

	return entry, nil
}

// GetEntry retrieves an entry by public ID
func (s *Service) GetEntry(ctx context.Context, publicID uuid.UUID) (*Entry, error) {
	return s.repo.GetEntry(ctx, publicID)
}

// ListSessionEntries lists all entries for a session
func (s *Service) ListSessionEntries(ctx context.Context, sessionID int64) ([]Entry, error) {
	return s.repo.ListSessionEntries(ctx, sessionID)
}

// UpdateAssumptionStatus updates the status of an assumption
func (s *Service) UpdateAssumptionStatus(ctx context.Context, entryID int64, req *UpdateAssumptionRequest) error {
	if !ValidAssumptionStatuses[req.Status] {
		return ErrInvalidAssumptionStatus
	}

	if err := s.repo.UpdateAssumptionStatus(ctx, entryID, req.Status, req.Evidence); err != nil {
		s.logger.Error("failed to update assumption status",
			"entry_id", entryID,
			"status", req.Status,
			"error", err,
		)
		return err
	}

	s.logger.Info("assumption status updated",
		"entry_id", entryID,
		"status", req.Status,
	)

	return nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// CONTEXT GENERATION
// ═══════════════════════════════════════════════════════════════════════════════

// GetSessionContext generates the CWF context for AI consumption
func (s *Service) GetSessionContext(ctx context.Context, sessionID int64) (*SessionContext, error) {
	session, err := s.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	entries, err := s.repo.ListSessionEntries(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// Build CWF
	builder := cwf.NewBuilder(cwf.DefaultConfig())

	cwfSession := session.ToCWF()
	cwfEntries := make([]cwf.Entry, 0, len(entries))
	for _, e := range entries {
		cwfEntries = append(cwfEntries, e.ToCWFEntry())
	}

	cwfText := builder.Build(cwfSession, cwfEntries)

	return &SessionContext{
		Session:    *session,
		CWF:        cwfText,
		TokenCount: estimateTokens(cwfText),
		EntryCount: len(entries),
	}, nil
}

// GetSessionContextWithMemory generates context with similar past entries
func (s *Service) GetSessionContextWithMemory(ctx context.Context, sessionID, userID int64, queryEmbedding []float32) (*SessionContext, error) {
	// Get base context
	sessionCtx, err := s.GetSessionContext(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// Search for similar past entries
	if len(queryEmbedding) > 0 {
		similar, err := s.repo.SearchSimilarEntries(ctx, userID, queryEmbedding, &SearchSimilarRequest{
			TopK:          3,
			MinSimilarity: 0.5,
		})
		if err != nil {
			s.logger.Warn("failed to search similar entries",
				"session_id", sessionID,
				"error", err,
			)
		} else {
			sessionCtx.SimilarPast = similar
		}
	}

	return sessionCtx, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// ASSUMPTIONS
// ═══════════════════════════════════════════════════════════════════════════════

// GetSessionAssumptions retrieves all assumptions for a session
func (s *Service) GetSessionAssumptions(ctx context.Context, sessionID int64) ([]Entry, error) {
	return s.repo.GetSessionAssumptions(ctx, sessionID)
}

// ChallengeAssumption marks an assumption as challenged
func (s *Service) ChallengeAssumption(ctx context.Context, userID int64, sessionID int64, assumptionID int64, challenge string) (*Entry, error) {
	// Create a challenge entry
	entry, err := s.repo.CreateEntry(ctx, sessionID, userID, &CreateEntryRequest{
		EntryType:     "challenge",
		Content:       challenge,
		ParentEntryID: &assumptionID,
	})
	if err != nil {
		return nil, err
	}

	// Mark the assumption as challenged
	// Note: This would update a 'was_challenged' flag
	// For now, we just return the challenge entry

	return entry, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// EMBEDDINGS
// ═══════════════════════════════════════════════════════════════════════════════

// UpdateEntryEmbedding stores the vector embedding for an entry
func (s *Service) UpdateEntryEmbedding(ctx context.Context, entryID int64, embedding []float32) error {
	return s.repo.UpdateEntryEmbedding(ctx, entryID, embedding)
}

// SearchSimilarEntries finds semantically similar entries
func (s *Service) SearchSimilarEntries(ctx context.Context, userID int64, embedding []float32, req *SearchSimilarRequest) ([]SimilarEntry, error) {
	if req.TopK <= 0 {
		req.TopK = 5
	}
	if req.TopK > 20 {
		req.TopK = 20
	}
	if req.MinSimilarity <= 0 {
		req.MinSimilarity = 0.5
	}

	return s.repo.SearchSimilarEntries(ctx, userID, embedding, req)
}

// ═══════════════════════════════════════════════════════════════════════════════
// INTERNAL HELPERS
// ═══════════════════════════════════════════════════════════════════════════════

func (s *Service) updateSessionCWFCache(ctx context.Context, sessionID int64) error {
	sessionCtx, err := s.GetSessionContext(ctx, sessionID)
	if err != nil {
		return err
	}
	return s.repo.UpdateSessionCWFCache(ctx, sessionID, sessionCtx.CWF)
}

func estimateTokens(text string) int {
	// Rough estimate: ~4 chars per token
	return (len(text) + 3) / 4
}
