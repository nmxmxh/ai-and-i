// Package context implements progressive context loading for AI interactions
// Following the 4-layer context architecture from the technical appendix
package context

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ovasabi/ai-and-i/internal/cwf"
	"github.com/ovasabi/ai-and-i/internal/service/arena"
	"github.com/ovasabi/ai-and-i/internal/service/embedding"
	"github.com/redis/go-redis/v9"
)

// ═══════════════════════════════════════════════════════════════════════════════
// CONTEXT LAYERS
// ═══════════════════════════════════════════════════════════════════════════════

// The context is built in 4 progressive layers:
//
// Layer 1: Active Session (~2K tokens)
//   - Session header, current baseline/hypothesis
//   - Active assumptions, last 3-5 exchanges
//   - Always included, zero-copy from arena
//
// Layer 2: Relevant Memory (~1K tokens)
//   - Top 3 semantically similar past entries
//   - Related assumptions from other sessions
//   - Loaded on-demand via embedding search
//
// Layer 3: User Profile (~500 tokens)
//   - Cognitive patterns summary
//   - Common assumption types
//   - CSI trend indicator
//   - Cached in Redis (TTL: 5 minutes)
//
// Layer 4: On-Demand Expansion
//   - Full entry content when needed
//   - Complete AI response text
//   - Historical session context
//   - Only loaded when explicitly requested

const (
	Layer1MaxTokens = 2000
	Layer2MaxTokens = 1000
	Layer3MaxTokens = 500
	Layer4MaxTokens = 4000

	ProfileCacheTTL = 5 * time.Minute
)

// ═══════════════════════════════════════════════════════════════════════════════
// TYPES
// ═══════════════════════════════════════════════════════════════════════════════

// Context represents the full progressive context
type Context struct {
	Layer1      string `json:"layer1"`       // Active session CWF
	Layer2      string `json:"layer2"`       // Relevant memory
	Layer3      string `json:"layer3"`       // User profile
	TotalTokens int    `json:"total_tokens"`
}

// UserProfile represents the cached user profile context
type UserProfile struct {
	UserID            int64     `json:"user_id"`
	DisplayName       string    `json:"display_name"`
	CSIScore          float64   `json:"csi_score"`
	CSITrend          string    `json:"csi_trend"`
	TotalSessions     int       `json:"total_sessions"`
	TopAssumptionTypes []string `json:"top_assumption_types"`
	CognitivePatterns string    `json:"cognitive_patterns"`
	LastUpdated       time.Time `json:"last_updated"`
}

// MemoryEntry represents a relevant past entry
type MemoryEntry struct {
	Content      string    `json:"content"`
	EntryType    string    `json:"entry_type"`
	SessionTitle string    `json:"session_title"`
	Similarity   float64   `json:"similarity"`
	CreatedAt    time.Time `json:"created_at"`
}

// ═══════════════════════════════════════════════════════════════════════════════
// SERVICE
// ═══════════════════════════════════════════════════════════════════════════════

// Service handles progressive context loading
type Service struct {
	pool             *pgxpool.Pool
	redis            *redis.Client
	arenaManager     *arena.Manager
	embeddingService *embedding.Service
	logger           *slog.Logger
}

// NewService creates a new context service
func NewService(
	pool *pgxpool.Pool,
	rdb *redis.Client,
	arenaManager *arena.Manager,
	embeddingService *embedding.Service,
	logger *slog.Logger,
) *Service {
	return &Service{
		pool:             pool,
		redis:            rdb,
		arenaManager:     arenaManager,
		embeddingService: embeddingService,
		logger:           logger,
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// CONTEXT BUILDING
// ═══════════════════════════════════════════════════════════════════════════════

// Build creates the full progressive context for AI interaction
func (s *Service) Build(ctx context.Context, sessionID, userID int64, queryText string) (*Context, error) {
	result := &Context{}

	// Layer 1: Active Session (from arena or database)
	layer1, err := s.buildLayer1(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("build layer 1: %w", err)
	}
	result.Layer1 = layer1

	// Layer 2: Relevant Memory (semantic search)
	if queryText != "" {
		layer2, err := s.buildLayer2(ctx, userID, sessionID, queryText)
		if err != nil {
			s.logger.Warn("failed to build layer 2", "error", err)
		} else {
			result.Layer2 = layer2
		}
	}

	// Layer 3: User Profile (from cache or compute)
	layer3, err := s.buildLayer3(ctx, userID)
	if err != nil {
		s.logger.Warn("failed to build layer 3", "error", err)
	} else {
		result.Layer3 = layer3
	}

	// Estimate tokens
	result.TotalTokens = estimateTokens(result.Layer1) +
		estimateTokens(result.Layer2) +
		estimateTokens(result.Layer3)

	return result, nil
}

// BuildLayer1Only returns just the active session context (zero-copy path)
func (s *Service) BuildLayer1Only(ctx context.Context, sessionID int64) (string, error) {
	return s.buildLayer1(ctx, sessionID)
}

// ═══════════════════════════════════════════════════════════════════════════════
// LAYER 1: ACTIVE SESSION
// ═══════════════════════════════════════════════════════════════════════════════

func (s *Service) buildLayer1(ctx context.Context, sessionID int64) (string, error) {
	// Try arena first (zero-copy)
	if a := s.arenaManager.Get(sessionID); a != nil {
		return a.GetCWFCache(), nil
	}

	// Fallback to database
	return s.buildCWFFromDatabase(ctx, sessionID)
}

func (s *Service) buildCWFFromDatabase(ctx context.Context, sessionID int64) (string, error) {
	// Get session
	var title, sessionType, purpose string
	err := s.pool.QueryRow(ctx, `
		SELECT title, session_type, COALESCE(purpose, '')
		FROM journal_sessions
		WHERE id = $1
	`, sessionID).Scan(&title, &sessionType, &purpose)
	if err != nil {
		return "", err
	}

	session := cwf.Session{
		Title:       title,
		SessionType: sessionType,
		Purpose:     purpose,
	}

	// Get entries
	rows, err := s.pool.Query(ctx, `
		SELECT entry_type, content, COALESCE(content_compact, ''),
			COALESCE(confidence_before, 0), COALESCE(assumption_status, 'unverified'),
			COALESCE(challenge_type, '')
		FROM journal_entries
		WHERE session_id = $1
		ORDER BY created_at ASC
	`, sessionID)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var entries []cwf.Entry
	for rows.Next() {
		var e cwf.Entry
		var entryType, status, challengeType string
		var confidence float64

		if err := rows.Scan(
			&entryType, &e.Content, &e.ContentCompact,
			&confidence, &status, &challengeType,
		); err != nil {
			continue
		}

		e.Type = cwf.EntryType(entryType)
		e.Confidence = confidence
		e.AssumptionStatus = cwf.AssumptionStatus(status)
		e.ChallengeType = challengeType
		entries = append(entries, e)
	}

	builder := cwf.NewBuilder(cwf.DefaultConfig())
	return builder.Build(session, entries), nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// LAYER 2: RELEVANT MEMORY
// ═══════════════════════════════════════════════════════════════════════════════

func (s *Service) buildLayer2(ctx context.Context, userID, currentSessionID int64, queryText string) (string, error) {
	if s.embeddingService == nil {
		return "", nil
	}

	// Generate embedding for query
	queryEmb, err := s.embeddingService.Generate(ctx, queryText)
	if err != nil {
		return "", err
	}

	// Search for similar entries (excluding current session)
	rows, err := s.pool.Query(ctx, `
		SELECT e.content, e.entry_type, s.title,
			1 - (e.embedding <=> $1) as similarity,
			e.created_at
		FROM journal_entries e
		JOIN journal_sessions s ON e.session_id = s.id
		WHERE e.user_id = $2
			AND e.session_id != $3
			AND e.embedding IS NOT NULL
		ORDER BY e.embedding <=> $1
		LIMIT 3
	`, queryEmb, userID, currentSessionID)

	if err != nil {
		return "", err
	}
	defer rows.Close()

	var memories []MemoryEntry
	for rows.Next() {
		var m MemoryEntry
		if err := rows.Scan(&m.Content, &m.EntryType, &m.SessionTitle,
			&m.Similarity, &m.CreatedAt); err != nil {
			continue
		}
		if m.Similarity > 0.5 { // Only include if reasonably similar
			memories = append(memories, m)
		}
	}

	if len(memories) == 0 {
		return "", nil
	}

	// Format as CWF-style memory section
	var sb strings.Builder
	sb.WriteString("§MEMORY\n")
	for _, m := range memories {
		line := fmt.Sprintf("SIMILAR|%.2f|%s|%s|%s\n",
			m.Similarity,
			m.SessionTitle,
			strings.ToUpper(m.EntryType[:4]),
			truncate(m.Content, 200))
		sb.WriteString(line)
	}

	return sb.String(), nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// LAYER 3: USER PROFILE
// ═══════════════════════════════════════════════════════════════════════════════

func (s *Service) buildLayer3(ctx context.Context, userID int64) (string, error) {
	// Try cache first
	profile, err := s.getCachedProfile(ctx, userID)
	if err != nil || profile == nil {
		// Compute and cache
		profile, err = s.computeUserProfile(ctx, userID)
		if err != nil {
			return "", err
		}
		_ = s.cacheProfile(ctx, profile)
	}

	// Format as CWF section
	return s.formatProfileAsCWF(profile), nil
}

func (s *Service) getCachedProfile(ctx context.Context, userID int64) (*UserProfile, error) {
	if s.redis == nil {
		return nil, nil
	}

	key := fmt.Sprintf("user:profile:%d", userID)
	data, err := s.redis.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}

	var profile UserProfile
	if err := json.Unmarshal(data, &profile); err != nil {
		return nil, err
	}

	return &profile, nil
}

func (s *Service) computeUserProfile(ctx context.Context, userID int64) (*UserProfile, error) {
	profile := &UserProfile{
		UserID:      userID,
		LastUpdated: time.Now(),
	}

	// Get basic info
	err := s.pool.QueryRow(ctx, `
		SELECT display_name, csi_score, COALESCE(csi_trend_direction, 'stable'),
			total_sessions
		FROM journal_users
		WHERE id = $1
	`, userID).Scan(
		&profile.DisplayName, &profile.CSIScore, &profile.CSITrend,
		&profile.TotalSessions,
	)
	if err != nil {
		return nil, err
	}

	// Get top assumption patterns
	rows, err := s.pool.Query(ctx, `
		SELECT assumption_status, COUNT(*) as cnt
		FROM journal_entries
		WHERE user_id = $1 AND entry_type = 'assumption'
		GROUP BY assumption_status
		ORDER BY cnt DESC
		LIMIT 3
	`, userID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var status string
			var cnt int
			if rows.Scan(&status, &cnt) == nil {
				profile.TopAssumptionTypes = append(profile.TopAssumptionTypes, status)
			}
		}
	}

	// Generate cognitive patterns summary
	profile.CognitivePatterns = s.summarizeCognitivePatterns(profile)

	return profile, nil
}

func (s *Service) summarizeCognitivePatterns(p *UserProfile) string {
	var patterns []string

	if p.CSIScore > 70 {
		patterns = append(patterns, "strong self-questioning")
	} else if p.CSIScore < 40 {
		patterns = append(patterns, "developing critical thinking")
	}

	if contains(p.TopAssumptionTypes, "supported") {
		patterns = append(patterns, "validates assumptions well")
	}
	if contains(p.TopAssumptionTypes, "questioned") {
		patterns = append(patterns, "actively questions beliefs")
	}

	if len(patterns) == 0 {
		return "building cognitive profile"
	}

	return strings.Join(patterns, "; ")
}

func (s *Service) cacheProfile(ctx context.Context, profile *UserProfile) error {
	if s.redis == nil {
		return nil
	}

	data, err := json.Marshal(profile)
	if err != nil {
		return err
	}

	key := fmt.Sprintf("user:profile:%d", profile.UserID)
	return s.redis.Set(ctx, key, data, ProfileCacheTTL).Err()
}

func (s *Service) formatProfileAsCWF(p *UserProfile) string {
	return fmt.Sprintf("§PROFILE|%s|CSI:%.0f|%s|sessions:%d|%s\n",
		p.DisplayName,
		p.CSIScore,
		p.CSITrend,
		p.TotalSessions,
		p.CognitivePatterns)
}

// ═══════════════════════════════════════════════════════════════════════════════
// LAYER 4: ON-DEMAND EXPANSION
// ═══════════════════════════════════════════════════════════════════════════════

// ExpandEntry retrieves the full content of an entry
func (s *Service) ExpandEntry(ctx context.Context, entryID int64) (string, error) {
	var content string
	err := s.pool.QueryRow(ctx, `
		SELECT content FROM journal_entries WHERE id = $1
	`, entryID).Scan(&content)
	return content, err
}

// ExpandSession retrieves full context for a past session
func (s *Service) ExpandSession(ctx context.Context, sessionID int64) (string, error) {
	return s.buildCWFFromDatabase(ctx, sessionID)
}

// ═══════════════════════════════════════════════════════════════════════════════
// HELPERS
// ═══════════════════════════════════════════════════════════════════════════════

func estimateTokens(text string) int {
	// ~4.3 chars per token average
	return (len(text) + 3) / 4
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
