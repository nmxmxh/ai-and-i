// Package csi implements the Cognitive Symbiosis Index calculation
// CSI measures the quality of human-AI collaboration in cognitive journaling
package csi

import (
	"context"
	"log/slog"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ═══════════════════════════════════════════════════════════════════════════════
// CSI COMPONENTS
// ═══════════════════════════════════════════════════════════════════════════════

// The CSI is composed of four main components, each weighted equally (25%):
//
// 1. Challenge Engagement (CE) - How actively the user engages with AI challenges
// 2. Reflection Frequency (RF) - How often the user reflects on their thinking
// 3. Assumption Tracking (AT) - How well the user tracks and tests assumptions
// 4. Belief Revision (BR) - How willing the user is to update beliefs based on evidence

const (
	// Component weights (must sum to 1.0)
	WeightChallengeEngagement = 0.25
	WeightReflectionFrequency = 0.25
	WeightAssumptionTracking  = 0.25
	WeightBeliefRevision      = 0.25

	// Normalization constants
	MaxChallengesPerSession = 10
	MaxReflectionsPerDay    = 5
	MaxAssumptionsPerSession = 20
	ExpectedRevisionRate    = 0.3 // 30% of assumptions should be revised

	// CSI scale
	MinCSI = 0.0
	MaxCSI = 100.0
)

// ═══════════════════════════════════════════════════════════════════════════════
// TYPES
// ═══════════════════════════════════════════════════════════════════════════════

// Score represents a complete CSI calculation
type Score struct {
	Total                float64   `json:"total"`
	ChallengeEngagement  float64   `json:"challenge_engagement"`
	ReflectionFrequency  float64   `json:"reflection_frequency"`
	AssumptionTracking   float64   `json:"assumption_tracking"`
	BeliefRevision       float64   `json:"belief_revision"`
	TrendDirection       string    `json:"trend_direction"` // up, down, stable
	TrendPercentage      float64   `json:"trend_percentage"`
	CalculatedAt         time.Time `json:"calculated_at"`
}

// SessionMetrics holds metrics for a single session
type SessionMetrics struct {
	SessionID          int64
	ChallengesIssued   int
	ChallengesEngaged  int
	ReflectionEntries  int
	AssumptionsCreated int
	AssumptionsTested  int
	BeliefsRevised     int
	AIResponsesTotal   int
	AIResponsesModified int
	ConfidenceChanges  []float64
}

// UserMetrics holds aggregated metrics for a user
type UserMetrics struct {
	UserID              int64
	TotalSessions       int
	ActiveDays          int
	TotalChallenges     int
	TotalReflections    int
	TotalAssumptions    int
	TestedAssumptions   int
	RevisedBeliefs      int
	AverageConfidenceDelta float64
}

// ═══════════════════════════════════════════════════════════════════════════════
// CALCULATOR SERVICE
// ═══════════════════════════════════════════════════════════════════════════════

// Calculator computes CSI scores
type Calculator struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

// NewCalculator creates a new CSI calculator
func NewCalculator(pool *pgxpool.Pool, logger *slog.Logger) *Calculator {
	return &Calculator{
		pool:   pool,
		logger: logger,
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// CSI CALCULATION
// ═══════════════════════════════════════════════════════════════════════════════

// Calculate computes the CSI for a user over a time period
func (c *Calculator) Calculate(ctx context.Context, userID int64, days int) (*Score, error) {
	if days <= 0 {
		days = 30 // Default to 30 days
	}

	metrics, err := c.getUserMetrics(ctx, userID, days)
	if err != nil {
		return nil, err
	}

	score := c.computeScore(metrics)

	// Calculate trend
	previousScore, err := c.getPreviousScore(ctx, userID)
	if err == nil && previousScore > 0 {
		diff := score.Total - previousScore
		score.TrendPercentage = (diff / previousScore) * 100
		if diff > 1 {
			score.TrendDirection = "up"
		} else if diff < -1 {
			score.TrendDirection = "down"
		} else {
			score.TrendDirection = "stable"
		}
	} else {
		score.TrendDirection = "stable"
	}

	// Store the score
	if err := c.storeScore(ctx, userID, score); err != nil {
		c.logger.Warn("failed to store CSI score", "error", err)
	}

	return score, nil
}

// CalculateForSession computes CSI contribution from a single session
func (c *Calculator) CalculateForSession(ctx context.Context, sessionID int64) (*SessionMetrics, error) {
	metrics := &SessionMetrics{SessionID: sessionID}

	// Get session data
	err := c.pool.QueryRow(ctx, `
		SELECT
			challenge_count,
			reflection_count,
			ai_response_count
		FROM journal_sessions
		WHERE id = $1
	`, sessionID).Scan(
		&metrics.ChallengesIssued,
		&metrics.ReflectionEntries,
		&metrics.AIResponsesTotal,
	)
	if err != nil {
		return nil, err
	}

	// Count assumptions
	err = c.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE entry_type = 'assumption'),
			COUNT(*) FILTER (WHERE entry_type = 'assumption' AND assumption_status != 'unverified'),
			COUNT(*) FILTER (WHERE entry_type = 'challenge' AND challenge_answered = true)
		FROM journal_entries
		WHERE session_id = $1
	`, sessionID).Scan(
		&metrics.AssumptionsCreated,
		&metrics.AssumptionsTested,
		&metrics.ChallengesEngaged,
	)
	if err != nil {
		return nil, err
	}

	// Get confidence changes
	rows, err := c.pool.Query(ctx, `
		SELECT confidence_before, confidence_after
		FROM journal_entries
		WHERE session_id = $1
			AND confidence_before IS NOT NULL
			AND confidence_after IS NOT NULL
	`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var before, after float64
		if err := rows.Scan(&before, &after); err == nil {
			metrics.ConfidenceChanges = append(metrics.ConfidenceChanges, math.Abs(after-before))
		}
	}

	// Count revisions
	metrics.BeliefsRevised = len(metrics.ConfidenceChanges)

	return metrics, nil
}

// getUserMetrics retrieves aggregated metrics for a user
func (c *Calculator) getUserMetrics(ctx context.Context, userID int64, days int) (*UserMetrics, error) {
	metrics := &UserMetrics{UserID: userID}

	since := time.Now().AddDate(0, 0, -days)

	// Get aggregate counts
	err := c.pool.QueryRow(ctx, `
		SELECT
			COUNT(DISTINCT s.id) as total_sessions,
			COUNT(DISTINCT DATE(s.created_at)) as active_days,
			COALESCE(SUM(s.challenge_count), 0) as total_challenges,
			COALESCE(SUM(s.reflection_count), 0) as total_reflections
		FROM journal_sessions s
		WHERE s.user_id = $1 AND s.created_at >= $2
	`, userID, since).Scan(
		&metrics.TotalSessions,
		&metrics.ActiveDays,
		&metrics.TotalChallenges,
		&metrics.TotalReflections,
	)
	if err != nil {
		return nil, err
	}

	// Get assumption stats
	err = c.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE entry_type = 'assumption') as total_assumptions,
			COUNT(*) FILTER (WHERE entry_type = 'assumption' AND assumption_status != 'unverified') as tested
		FROM journal_entries e
		JOIN journal_sessions s ON e.session_id = s.id
		WHERE e.user_id = $1 AND e.created_at >= $2
	`, userID, since).Scan(
		&metrics.TotalAssumptions,
		&metrics.TestedAssumptions,
	)
	if err != nil {
		return nil, err
	}

	// Get revision count and average confidence delta
	err = c.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) as revised,
			COALESCE(AVG(ABS(confidence_after - confidence_before)), 0) as avg_delta
		FROM journal_entries e
		JOIN journal_sessions s ON e.session_id = s.id
		WHERE e.user_id = $1
			AND e.created_at >= $2
			AND e.confidence_before IS NOT NULL
			AND e.confidence_after IS NOT NULL
			AND ABS(e.confidence_after - e.confidence_before) > 0.1
	`, userID, since).Scan(
		&metrics.RevisedBeliefs,
		&metrics.AverageConfidenceDelta,
	)
	if err != nil {
		return nil, err
	}

	return metrics, nil
}

// computeScore calculates the CSI from user metrics
func (c *Calculator) computeScore(m *UserMetrics) *Score {
	score := &Score{
		CalculatedAt: time.Now(),
	}

	// Challenge Engagement (0-100)
	// Based on ratio of sessions with engagement to total sessions
	if m.TotalSessions > 0 {
		engagementRate := float64(m.TotalChallenges) / float64(m.TotalSessions*MaxChallengesPerSession)
		score.ChallengeEngagement = math.Min(engagementRate*100, 100)
	}

	// Reflection Frequency (0-100)
	// Based on reflections per active day
	if m.ActiveDays > 0 {
		reflectionRate := float64(m.TotalReflections) / float64(m.ActiveDays*MaxReflectionsPerDay)
		score.ReflectionFrequency = math.Min(reflectionRate*100, 100)
	}

	// Assumption Tracking (0-100)
	// Based on ratio of tested to created assumptions
	if m.TotalAssumptions > 0 {
		testingRate := float64(m.TestedAssumptions) / float64(m.TotalAssumptions)
		score.AssumptionTracking = testingRate * 100
	}

	// Belief Revision (0-100)
	// Based on revision rate and confidence delta
	if m.TestedAssumptions > 0 {
		revisionRate := float64(m.RevisedBeliefs) / float64(m.TestedAssumptions)
		// Normalize against expected rate
		normalizedRate := revisionRate / ExpectedRevisionRate
		// Factor in confidence delta (bigger changes = more meaningful revision)
		deltaFactor := math.Min(m.AverageConfidenceDelta/0.3, 1.0) // 0.3 is a meaningful change
		score.BeliefRevision = math.Min(normalizedRate*deltaFactor*100, 100)
	}

	// Calculate total weighted score
	score.Total = (score.ChallengeEngagement * WeightChallengeEngagement +
		score.ReflectionFrequency * WeightReflectionFrequency +
		score.AssumptionTracking * WeightAssumptionTracking +
		score.BeliefRevision * WeightBeliefRevision)

	// Ensure bounds
	score.Total = math.Max(MinCSI, math.Min(MaxCSI, score.Total))

	return score
}

// getPreviousScore retrieves the most recent stored CSI score
func (c *Calculator) getPreviousScore(ctx context.Context, userID int64) (float64, error) {
	var score float64
	err := c.pool.QueryRow(ctx, `
		SELECT csi_score FROM journal_users WHERE id = $1
	`, userID).Scan(&score)
	return score, err
}

// storeScore persists the CSI score
func (c *Calculator) storeScore(ctx context.Context, userID int64, score *Score) error {
	_, err := c.pool.Exec(ctx, `
		UPDATE journal_users
		SET csi_score = $1,
			csi_trend_direction = $2,
			csi_trend_percentage = $3,
			updated_at = now()
		WHERE id = $1
	`, score.Total, score.TrendDirection, score.TrendPercentage, userID)

	if err != nil {
		return err
	}

	// Also store in metrics history
	_, err = c.pool.Exec(ctx, `
		INSERT INTO user_csi_metrics (
			user_id, csi_score,
			challenge_engagement, reflection_frequency,
			assumption_tracking, belief_revision,
			recorded_at
		) VALUES ($1, $2, $3, $4, $5, $6, now())
		ON CONFLICT (user_id, DATE(recorded_at))
		DO UPDATE SET
			csi_score = EXCLUDED.csi_score,
			challenge_engagement = EXCLUDED.challenge_engagement,
			reflection_frequency = EXCLUDED.reflection_frequency,
			assumption_tracking = EXCLUDED.assumption_tracking,
			belief_revision = EXCLUDED.belief_revision
	`, userID, score.Total,
		score.ChallengeEngagement, score.ReflectionFrequency,
		score.AssumptionTracking, score.BeliefRevision)

	return err
}

// ═══════════════════════════════════════════════════════════════════════════════
// HISTORY
// ═══════════════════════════════════════════════════════════════════════════════

// HistoryPoint represents a historical CSI value
type HistoryPoint struct {
	Date  time.Time `json:"date"`
	Score float64   `json:"score"`
}

// GetHistory retrieves CSI history for a user
func (c *Calculator) GetHistory(ctx context.Context, userID int64, days int) ([]HistoryPoint, error) {
	if days <= 0 {
		days = 30
	}

	rows, err := c.pool.Query(ctx, `
		SELECT DATE(recorded_at), csi_score
		FROM user_csi_metrics
		WHERE user_id = $1 AND recorded_at >= NOW() - INTERVAL '1 day' * $2
		ORDER BY recorded_at DESC
	`, userID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []HistoryPoint
	for rows.Next() {
		var point HistoryPoint
		if err := rows.Scan(&point.Date, &point.Score); err != nil {
			continue
		}
		history = append(history, point)
	}

	return history, nil
}
