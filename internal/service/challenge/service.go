// Package challenge implements the cognitive challenge system
// with multiple challenge modes to help users examine their thinking
package challenge

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ovasabi/ai-and-i/internal/service/ai"
)

// ═══════════════════════════════════════════════════════════════════════════════
// CHALLENGE TYPES
// ═══════════════════════════════════════════════════════════════════════════════

// Type represents the type of cognitive challenge
type Type string

const (
	// DevilsAdvocate challenges by presenting strongest counterarguments
	DevilsAdvocate Type = "devils_advocate"

	// BlindSpotExplorer identifies perspectives not considered
	BlindSpotExplorer Type = "blind_spot_explorer"

	// FeynmanTutor tests understanding through explanation
	FeynmanTutor Type = "feynman_tutor"

	// LogicAuditor examines logical structure of arguments
	LogicAuditor Type = "logic_auditor"
)

// ValidTypes returns all valid challenge types
var ValidTypes = map[Type]bool{
	DevilsAdvocate:    true,
	BlindSpotExplorer: true,
	FeynmanTutor:      true,
	LogicAuditor:      true,
}

// ═══════════════════════════════════════════════════════════════════════════════
// TYPES
// ═══════════════════════════════════════════════════════════════════════════════

// Challenge represents a cognitive challenge
type Challenge struct {
	ID            int64     `json:"id"`
	SessionID     int64     `json:"session_id"`
	EntryID       int64     `json:"entry_id"` // The entry being challenged
	Type          Type      `json:"type"`
	Question      string    `json:"question"`
	Context       string    `json:"context,omitempty"`
	Answered      bool      `json:"answered"`
	Response      string    `json:"response,omitempty"`
	EffectiveRating *int    `json:"effective_rating,omitempty"` // 1-5 user rating
	CreatedAt     time.Time `json:"created_at"`
	AnsweredAt    *time.Time `json:"answered_at,omitempty"`
}

// CreateRequest holds parameters for creating a challenge
type CreateRequest struct {
	SessionID   int64  `json:"session_id"`
	EntryID     int64  `json:"entry_id"`
	Type        Type   `json:"type"`
	CWFContext  string `json:"cwf_context"`
	EntryContent string `json:"entry_content"`
}

// AnswerRequest holds parameters for answering a challenge
type AnswerRequest struct {
	ChallengeID int64  `json:"challenge_id"`
	Response    string `json:"response"`
	Rating      *int   `json:"rating,omitempty"` // Optional effectiveness rating
}

// ═══════════════════════════════════════════════════════════════════════════════
// SERVICE
// ═══════════════════════════════════════════════════════════════════════════════

// Service handles cognitive challenges
type Service struct {
	pool      *pgxpool.Pool
	aiService *ai.Service
	logger    *slog.Logger
}

// NewService creates a new challenge service
func NewService(pool *pgxpool.Pool, aiService *ai.Service, logger *slog.Logger) *Service {
	return &Service{
		pool:      pool,
		aiService: aiService,
		logger:    logger,
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// CHALLENGE GENERATION
// ═══════════════════════════════════════════════════════════════════════════════

// Create generates a new challenge using AI
func (s *Service) Create(ctx context.Context, req *CreateRequest) (*Challenge, error) {
	if !ValidTypes[req.Type] {
		return nil, errors.New("invalid challenge type")
	}

	// Generate challenge using AI
	result, err := s.aiService.GenerateChallenge(
		ctx,
		ai.ChallengeType(req.Type),
		req.EntryContent,
		req.CWFContext,
	)
	if err != nil {
		return nil, fmt.Errorf("generate challenge: %w", err)
	}

	// Store the challenge
	challenge := &Challenge{
		SessionID: req.SessionID,
		EntryID:   req.EntryID,
		Type:      req.Type,
		Question:  result.Text,
		Context:   req.CWFContext,
		CreatedAt: time.Now(),
	}

	err = s.pool.QueryRow(ctx, `
		INSERT INTO journal_entries (
			session_id, user_id, entry_type, content,
			challenge_type, parent_entry_id, created_at
		)
		SELECT $1, s.user_id, 'challenge', $2, $3, $4, now()
		FROM journal_sessions s WHERE s.id = $1
		RETURNING id
	`, req.SessionID, result.Text, string(req.Type), req.EntryID).Scan(&challenge.ID)

	if err != nil {
		return nil, fmt.Errorf("store challenge: %w", err)
	}

	// Update session challenge count
	_, _ = s.pool.Exec(ctx, `
		UPDATE journal_sessions
		SET challenge_count = challenge_count + 1,
			updated_at = now()
		WHERE id = $1
	`, req.SessionID)

	s.logger.Info("challenge created",
		"challenge_id", challenge.ID,
		"session_id", req.SessionID,
		"type", req.Type,
	)

	return challenge, nil
}

// Answer records a user's response to a challenge
func (s *Service) Answer(ctx context.Context, req *AnswerRequest) (*Challenge, error) {
	now := time.Now()

	result, err := s.pool.Exec(ctx, `
		UPDATE journal_entries
		SET challenge_answered = true,
			updated_at = now()
		WHERE id = $1 AND entry_type = 'challenge'
	`, req.ChallengeID)

	if err != nil {
		return nil, fmt.Errorf("update challenge: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil, errors.New("challenge not found")
	}

	// Get updated challenge
	var challenge Challenge
	err = s.pool.QueryRow(ctx, `
		SELECT id, session_id, parent_entry_id, challenge_type, content,
			challenge_answered, created_at
		FROM journal_entries
		WHERE id = $1
	`, req.ChallengeID).Scan(
		&challenge.ID, &challenge.SessionID, &challenge.EntryID,
		&challenge.Type, &challenge.Question,
		&challenge.Answered, &challenge.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	challenge.Response = req.Response
	challenge.AnsweredAt = &now
	challenge.EffectiveRating = req.Rating

	s.logger.Info("challenge answered",
		"challenge_id", challenge.ID,
		"session_id", challenge.SessionID,
	)

	return &challenge, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// CHALLENGE RETRIEVAL
// ═══════════════════════════════════════════════════════════════════════════════

// Get retrieves a challenge by ID
func (s *Service) Get(ctx context.Context, challengeID int64) (*Challenge, error) {
	var challenge Challenge
	var challengeType string

	err := s.pool.QueryRow(ctx, `
		SELECT id, session_id, parent_entry_id, challenge_type, content,
			challenge_answered, created_at
		FROM journal_entries
		WHERE id = $1 AND entry_type = 'challenge'
	`, challengeID).Scan(
		&challenge.ID, &challenge.SessionID, &challenge.EntryID,
		&challengeType, &challenge.Question,
		&challenge.Answered, &challenge.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	challenge.Type = Type(challengeType)
	return &challenge, nil
}

// ListForSession retrieves all challenges for a session
func (s *Service) ListForSession(ctx context.Context, sessionID int64) ([]*Challenge, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, session_id, parent_entry_id, challenge_type, content,
			challenge_answered, created_at
		FROM journal_entries
		WHERE session_id = $1 AND entry_type = 'challenge'
		ORDER BY created_at DESC
	`, sessionID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var challenges []*Challenge
	for rows.Next() {
		var c Challenge
		var challengeType string
		if err := rows.Scan(
			&c.ID, &c.SessionID, &c.EntryID,
			&challengeType, &c.Question,
			&c.Answered, &c.CreatedAt,
		); err != nil {
			continue
		}
		c.Type = Type(challengeType)
		challenges = append(challenges, &c)
	}

	return challenges, nil
}

// ListUnanswered retrieves unanswered challenges for a session
func (s *Service) ListUnanswered(ctx context.Context, sessionID int64) ([]*Challenge, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, session_id, parent_entry_id, challenge_type, content,
			challenge_answered, created_at
		FROM journal_entries
		WHERE session_id = $1 AND entry_type = 'challenge' AND challenge_answered = false
		ORDER BY created_at DESC
	`, sessionID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var challenges []*Challenge
	for rows.Next() {
		var c Challenge
		var challengeType string
		if err := rows.Scan(
			&c.ID, &c.SessionID, &c.EntryID,
			&challengeType, &c.Question,
			&c.Answered, &c.CreatedAt,
		); err != nil {
			continue
		}
		c.Type = Type(challengeType)
		challenges = append(challenges, &c)
	}

	return challenges, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// SUGGESTED CHALLENGES
// ═══════════════════════════════════════════════════════════════════════════════

// SuggestedChallenge represents a suggested challenge for an entry
type SuggestedChallenge struct {
	EntryID     int64  `json:"entry_id"`
	EntryType   string `json:"entry_type"`
	Content     string `json:"content"`
	SuggestedType Type `json:"suggested_type"`
	Reason      string `json:"reason"`
}

// SuggestForSession identifies entries that would benefit from challenges
func (s *Service) SuggestForSession(ctx context.Context, sessionID int64) ([]*SuggestedChallenge, error) {
	// Find assumptions that haven't been challenged
	rows, err := s.pool.Query(ctx, `
		SELECT e.id, e.entry_type, e.content
		FROM journal_entries e
		LEFT JOIN journal_entries c ON c.parent_entry_id = e.id AND c.entry_type = 'challenge'
		WHERE e.session_id = $1
			AND e.entry_type IN ('assumption', 'hypothesis', 'baseline')
			AND c.id IS NULL
		ORDER BY e.importance_score DESC NULLS LAST
		LIMIT 5
	`, sessionID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var suggestions []*SuggestedChallenge
	for rows.Next() {
		var s SuggestedChallenge
		if err := rows.Scan(&s.EntryID, &s.EntryType, &s.Content); err != nil {
			continue
		}

		// Suggest challenge type based on entry type
		switch s.EntryType {
		case "assumption":
			s.SuggestedType = LogicAuditor
			s.Reason = "This assumption could benefit from logical analysis"
		case "hypothesis":
			s.SuggestedType = DevilsAdvocate
			s.Reason = "Consider counterarguments to this hypothesis"
		case "baseline":
			s.SuggestedType = BlindSpotExplorer
			s.Reason = "Explore perspectives you might be missing"
		default:
			s.SuggestedType = FeynmanTutor
			s.Reason = "Deepen understanding through explanation"
		}

		suggestions = append(suggestions, &s)
	}

	return suggestions, nil
}
