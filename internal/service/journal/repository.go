package journal

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

// Repository handles database operations for journal entities
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a new journal repository
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ═══════════════════════════════════════════════════════════════════════════════
// SESSION OPERATIONS
// ═══════════════════════════════════════════════════════════════════════════════

// CreateSession creates a new journal session
func (r *Repository) CreateSession(ctx context.Context, userID int64, req *CreateSessionRequest) (*Session, error) {
	sessionType := req.SessionType
	if sessionType == "" {
		sessionType = "exploration"
	}

	var session Session
	err := r.pool.QueryRow(ctx, `
		INSERT INTO journal_sessions (user_id, title, purpose, session_type)
		VALUES ($1, $2, $3, $4)
		RETURNING id, public_id, user_id, title, purpose, session_type, status,
		          baseline_captured, challenge_count, reflection_count,
		          acceptance_rate, created_at, updated_at, closed_at
	`, userID, req.Title, req.Purpose, sessionType).Scan(
		&session.ID, &session.PublicID, &session.UserID,
		&session.Title, &session.Purpose, &session.SessionType, &session.Status,
		&session.BaselineCaptured, &session.ChallengeCount, &session.ReflectionCount,
		&session.AcceptanceRate, &session.CreatedAt, &session.UpdatedAt, &session.ClosedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return &session, nil
}

// GetSession retrieves a session by public ID
func (r *Repository) GetSession(ctx context.Context, publicID uuid.UUID) (*Session, error) {
	var session Session
	err := r.pool.QueryRow(ctx, `
		SELECT id, public_id, user_id, title, purpose, session_type, status,
		       baseline_captured, challenge_count, reflection_count,
		       acceptance_rate, created_at, updated_at, closed_at
		FROM journal_sessions
		WHERE public_id = $1
	`, publicID).Scan(
		&session.ID, &session.PublicID, &session.UserID,
		&session.Title, &session.Purpose, &session.SessionType, &session.Status,
		&session.BaselineCaptured, &session.ChallengeCount, &session.ReflectionCount,
		&session.AcceptanceRate, &session.CreatedAt, &session.UpdatedAt, &session.ClosedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}

	return &session, nil
}

// GetSessionByID retrieves a session by internal ID
func (r *Repository) GetSessionByID(ctx context.Context, id int64) (*Session, error) {
	var session Session
	err := r.pool.QueryRow(ctx, `
		SELECT id, public_id, user_id, title, purpose, session_type, status,
		       baseline_captured, challenge_count, reflection_count,
		       acceptance_rate, created_at, updated_at, closed_at
		FROM journal_sessions
		WHERE id = $1
	`, id).Scan(
		&session.ID, &session.PublicID, &session.UserID,
		&session.Title, &session.Purpose, &session.SessionType, &session.Status,
		&session.BaselineCaptured, &session.ChallengeCount, &session.ReflectionCount,
		&session.AcceptanceRate, &session.CreatedAt, &session.UpdatedAt, &session.ClosedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get session by id: %w", err)
	}

	return &session, nil
}

// ListUserSessions lists sessions for a user
func (r *Repository) ListUserSessions(ctx context.Context, userID int64, status string, limit, offset int) ([]Session, error) {
	query := `
		SELECT id, public_id, user_id, title, purpose, session_type, status,
		       baseline_captured, challenge_count, reflection_count,
		       acceptance_rate, created_at, updated_at, closed_at
		FROM journal_sessions
		WHERE user_id = $1
	`
	args := []any{userID}

	if status != "" {
		query += ` AND status = $2`
		args = append(args, status)
	}

	query += ` ORDER BY created_at DESC LIMIT $` + fmt.Sprint(len(args)+1) + ` OFFSET $` + fmt.Sprint(len(args)+2)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var s Session
		if err := rows.Scan(
			&s.ID, &s.PublicID, &s.UserID,
			&s.Title, &s.Purpose, &s.SessionType, &s.Status,
			&s.BaselineCaptured, &s.ChallengeCount, &s.ReflectionCount,
			&s.AcceptanceRate, &s.CreatedAt, &s.UpdatedAt, &s.ClosedAt,
		); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		sessions = append(sessions, s)
	}

	return sessions, nil
}

// CloseSession closes an active session
func (r *Repository) CloseSession(ctx context.Context, sessionID int64) error {
	result, err := r.pool.Exec(ctx, `
		UPDATE journal_sessions
		SET status = 'closed', closed_at = now(), updated_at = now()
		WHERE id = $1 AND status = 'active'
	`, sessionID)
	if err != nil {
		return fmt.Errorf("close session: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrSessionNotFound
	}
	return nil
}

// UpdateSessionCWFCache updates the cached CWF text for a session
func (r *Repository) UpdateSessionCWFCache(ctx context.Context, sessionID int64, cwfCache string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE journal_sessions
		SET arena_cwf_cache = $2, updated_at = now()
		WHERE id = $1
	`, sessionID, cwfCache)
	if err != nil {
		return fmt.Errorf("update cwf cache: %w", err)
	}
	return nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// ENTRY OPERATIONS
// ═══════════════════════════════════════════════════════════════════════════════

// CreateEntry creates a new journal entry
func (r *Repository) CreateEntry(ctx context.Context, sessionID, userID int64, req *CreateEntryRequest) (*Entry, error) {
	var entry Entry
	err := r.pool.QueryRow(ctx, `
		INSERT INTO journal_entries (
			session_id, user_id, entry_type, content,
			parent_entry_id, assumption_status, confidence_before, challenge_type
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, public_id, session_id, user_id, entry_type, content,
		          content_compact, parent_entry_id, references_entry_ids,
		          assumption_status, importance_score, was_challenged, was_revised,
		          confidence_before, confidence_after, model_id, prompt_tokens,
		          completion_tokens, challenge_type, challenge_answered,
		          supporting_evidence, contradicting_evidence, created_at
	`, sessionID, userID, req.EntryType, req.Content,
		req.ParentEntryID, req.AssumptionStatus, req.Confidence, req.ChallengeType,
	).Scan(
		&entry.ID, &entry.PublicID, &entry.SessionID, &entry.UserID,
		&entry.EntryType, &entry.Content, &entry.ContentCompact,
		&entry.ParentEntryID, &entry.ReferencesEntryIDs,
		&entry.AssumptionStatus, &entry.ImportanceScore,
		&entry.WasChallenged, &entry.WasRevised,
		&entry.ConfidenceBefore, &entry.ConfidenceAfter,
		&entry.ModelID, &entry.PromptTokens, &entry.CompletionTokens,
		&entry.ChallengeType, &entry.ChallengeAnswered,
		&entry.SupportingEvidence, &entry.ContradictingEvidence,
		&entry.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create entry: %w", err)
	}

	return &entry, nil
}

// GetEntry retrieves an entry by public ID
func (r *Repository) GetEntry(ctx context.Context, publicID uuid.UUID) (*Entry, error) {
	var entry Entry
	err := r.pool.QueryRow(ctx, `
		SELECT id, public_id, session_id, user_id, entry_type, content,
		       content_compact, parent_entry_id, references_entry_ids,
		       assumption_status, importance_score, was_challenged, was_revised,
		       confidence_before, confidence_after, model_id, prompt_tokens,
		       completion_tokens, challenge_type, challenge_answered,
		       supporting_evidence, contradicting_evidence, created_at
		FROM journal_entries
		WHERE public_id = $1
	`, publicID).Scan(
		&entry.ID, &entry.PublicID, &entry.SessionID, &entry.UserID,
		&entry.EntryType, &entry.Content, &entry.ContentCompact,
		&entry.ParentEntryID, &entry.ReferencesEntryIDs,
		&entry.AssumptionStatus, &entry.ImportanceScore,
		&entry.WasChallenged, &entry.WasRevised,
		&entry.ConfidenceBefore, &entry.ConfidenceAfter,
		&entry.ModelID, &entry.PromptTokens, &entry.CompletionTokens,
		&entry.ChallengeType, &entry.ChallengeAnswered,
		&entry.SupportingEvidence, &entry.ContradictingEvidence,
		&entry.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrEntryNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get entry: %w", err)
	}

	return &entry, nil
}

// ListSessionEntries lists all entries for a session
func (r *Repository) ListSessionEntries(ctx context.Context, sessionID int64) ([]Entry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, public_id, session_id, user_id, entry_type, content,
		       content_compact, parent_entry_id, references_entry_ids,
		       assumption_status, importance_score, was_challenged, was_revised,
		       confidence_before, confidence_after, model_id, prompt_tokens,
		       completion_tokens, challenge_type, challenge_answered,
		       supporting_evidence, contradicting_evidence, created_at
		FROM journal_entries
		WHERE session_id = $1
		ORDER BY created_at ASC
	`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(
			&e.ID, &e.PublicID, &e.SessionID, &e.UserID,
			&e.EntryType, &e.Content, &e.ContentCompact,
			&e.ParentEntryID, &e.ReferencesEntryIDs,
			&e.AssumptionStatus, &e.ImportanceScore,
			&e.WasChallenged, &e.WasRevised,
			&e.ConfidenceBefore, &e.ConfidenceAfter,
			&e.ModelID, &e.PromptTokens, &e.CompletionTokens,
			&e.ChallengeType, &e.ChallengeAnswered,
			&e.SupportingEvidence, &e.ContradictingEvidence,
			&e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan entry: %w", err)
		}
		entries = append(entries, e)
	}

	return entries, nil
}

// UpdateEntryEmbedding stores the vector embedding for an entry
func (r *Repository) UpdateEntryEmbedding(ctx context.Context, entryID int64, embedding []float32) error {
	vec := pgvector.NewVector(embedding)
	_, err := r.pool.Exec(ctx, `
		UPDATE journal_entries
		SET embedding = $2
		WHERE id = $1
	`, entryID, vec)
	if err != nil {
		return fmt.Errorf("update embedding: %w", err)
	}
	return nil
}

// UpdateAssumptionStatus updates the status of an assumption entry
func (r *Repository) UpdateAssumptionStatus(ctx context.Context, entryID int64, status string, evidence *string) error {
	query := `
		UPDATE journal_entries
		SET assumption_status = $2
	`
	args := []any{entryID, status}

	if evidence != nil {
		if status == "supported" {
			query += `, supporting_evidence = array_append(COALESCE(supporting_evidence, '{}'), $3)`
		} else if status == "contradicted" {
			query += `, contradicting_evidence = array_append(COALESCE(contradicting_evidence, '{}'), $3)`
		}
		args = append(args, *evidence)
	}

	query += ` WHERE id = $1 AND entry_type = 'assumption'`

	result, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update assumption status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrEntryNotFound
	}
	return nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// SEMANTIC SEARCH
// ═══════════════════════════════════════════════════════════════════════════════

// SearchSimilarEntries finds semantically similar entries using vector similarity
func (r *Repository) SearchSimilarEntries(ctx context.Context, userID int64, embedding []float32, req *SearchSimilarRequest) ([]SimilarEntry, error) {
	vec := pgvector.NewVector(embedding)

	query := `
		SELECT
			e.id,
			e.public_id,
			1 - (e.embedding <=> $1) AS similarity,
			e.content,
			e.entry_type,
			s.title AS session_title,
			e.created_at
		FROM journal_entries e
		JOIN journal_sessions s ON e.session_id = s.id
		WHERE e.user_id = $2
		  AND e.embedding IS NOT NULL
		  AND 1 - (e.embedding <=> $1) >= $3
	`
	args := []any{vec, userID, req.MinSimilarity}

	if len(req.EntryTypeFilter) > 0 {
		placeholders := make([]string, len(req.EntryTypeFilter))
		for i, t := range req.EntryTypeFilter {
			placeholders[i] = fmt.Sprintf("$%d", len(args)+1)
			args = append(args, t)
		}
		query += ` AND e.entry_type IN (` + strings.Join(placeholders, ",") + `)`
	}

	query += ` ORDER BY e.embedding <=> $1 LIMIT $` + fmt.Sprint(len(args)+1)
	args = append(args, req.TopK)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search similar: %w", err)
	}
	defer rows.Close()

	var results []SimilarEntry
	for rows.Next() {
		var se SimilarEntry
		if err := rows.Scan(
			&se.EntryID, &se.PublicID, &se.Similarity,
			&se.Content, &se.EntryType, &se.SessionTitle, &se.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan similar entry: %w", err)
		}
		results = append(results, se)
	}

	return results, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// SESSION ASSUMPTIONS
// ═══════════════════════════════════════════════════════════════════════════════

// GetSessionAssumptions retrieves all assumptions for a session with their status
func (r *Repository) GetSessionAssumptions(ctx context.Context, sessionID int64) ([]Entry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, public_id, session_id, user_id, entry_type, content,
		       content_compact, parent_entry_id, references_entry_ids,
		       assumption_status, importance_score, was_challenged, was_revised,
		       confidence_before, confidence_after, model_id, prompt_tokens,
		       completion_tokens, challenge_type, challenge_answered,
		       supporting_evidence, contradicting_evidence, created_at
		FROM journal_entries
		WHERE session_id = $1 AND entry_type = 'assumption'
		ORDER BY created_at ASC
	`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("get assumptions: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(
			&e.ID, &e.PublicID, &e.SessionID, &e.UserID,
			&e.EntryType, &e.Content, &e.ContentCompact,
			&e.ParentEntryID, &e.ReferencesEntryIDs,
			&e.AssumptionStatus, &e.ImportanceScore,
			&e.WasChallenged, &e.WasRevised,
			&e.ConfidenceBefore, &e.ConfidenceAfter,
			&e.ModelID, &e.PromptTokens, &e.CompletionTokens,
			&e.ChallengeType, &e.ChallengeAnswered,
			&e.SupportingEvidence, &e.ContradictingEvidence,
			&e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan assumption: %w", err)
		}
		entries = append(entries, e)
	}

	return entries, nil
}
