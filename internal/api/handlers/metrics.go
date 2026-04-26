package handlers

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ovasabi/ai-and-i/internal/api"
)

// MetricsHandler handles metrics endpoints
type MetricsHandler struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

// NewMetricsHandler creates a new metrics handler
func NewMetricsHandler(pool *pgxpool.Pool, logger *slog.Logger) *MetricsHandler {
	return &MetricsHandler{
		pool:   pool,
		logger: logger,
	}
}

// CSIMetrics represents Cognitive Symbiosis Index metrics
type CSIMetrics struct {
	CurrentScore       float64 `json:"current_score"`
	TrendDirection     string  `json:"trend_direction"`
	TrendPercentage    float64 `json:"trend_percentage"`
	History            []CSIPoint `json:"history"`
	Components         CSIComponents `json:"components"`
}

// CSIPoint represents a point in CSI history
type CSIPoint struct {
	Date  string  `json:"date"`
	Score float64 `json:"score"`
}

// CSIComponents represents the components of CSI
type CSIComponents struct {
	ChallengeEngagement  float64 `json:"challenge_engagement"`
	ReflectionFrequency  float64 `json:"reflection_frequency"`
	AssumptionTracking   float64 `json:"assumption_tracking"`
	BeliefRevision       float64 `json:"belief_revision"`
}

// GetCSI retrieves CSI metrics for the current user
// GET /api/v1/metrics/csi
func (h *MetricsHandler) GetCSI(w http.ResponseWriter, r *http.Request) {
	userPublicID := api.GetUserID(r.Context())
	if userPublicID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	// Get user metrics
	var metrics CSIMetrics
	err := h.pool.QueryRow(r.Context(), `
		SELECT
			csi_score,
			COALESCE(csi_trend_direction, 'stable'),
			COALESCE(csi_trend_percentage, 0)
		FROM journal_users
		WHERE public_id = $1
	`, userPublicID).Scan(
		&metrics.CurrentScore,
		&metrics.TrendDirection,
		&metrics.TrendPercentage,
	)
	if err != nil {
		// Return default metrics for new users
		metrics = CSIMetrics{
			CurrentScore:    50.0,
			TrendDirection:  "stable",
			TrendPercentage: 0,
			History:         []CSIPoint{},
			Components: CSIComponents{
				ChallengeEngagement: 50.0,
				ReflectionFrequency: 50.0,
				AssumptionTracking:  50.0,
				BeliefRevision:      50.0,
			},
		}
	}

	// Get CSI history from metrics table
	rows, err := h.pool.Query(r.Context(), `
		SELECT DATE(recorded_at), csi_score
		FROM user_csi_metrics m
		JOIN journal_users u ON m.user_id = u.id
		WHERE u.public_id = $1
		ORDER BY recorded_at DESC
		LIMIT 30
	`, userPublicID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var point CSIPoint
			if err := rows.Scan(&point.Date, &point.Score); err == nil {
				metrics.History = append(metrics.History, point)
			}
		}
	}

	// Get components
	err = h.pool.QueryRow(r.Context(), `
		SELECT
			COALESCE(challenge_engagement, 50),
			COALESCE(reflection_frequency, 50),
			COALESCE(assumption_tracking, 50),
			COALESCE(belief_revision, 50)
		FROM user_csi_metrics m
		JOIN journal_users u ON m.user_id = u.id
		WHERE u.public_id = $1
		ORDER BY m.recorded_at DESC
		LIMIT 1
	`, userPublicID).Scan(
		&metrics.Components.ChallengeEngagement,
		&metrics.Components.ReflectionFrequency,
		&metrics.Components.AssumptionTracking,
		&metrics.Components.BeliefRevision,
	)
	// Ignore error, use defaults

	api.WriteJSON(w, http.StatusOK, metrics)
}

// UserStats represents user statistics
type UserStats struct {
	TotalSessions       int     `json:"total_sessions"`
	ActiveSessions      int     `json:"active_sessions"`
	TotalEntries        int     `json:"total_entries"`
	TotalAssumptions    int     `json:"total_assumptions"`
	TotalChallenges     int     `json:"total_challenges"`
	TotalReflections    int     `json:"total_reflections"`
	ReflectionStreak    int     `json:"reflection_streak"`
	AssumptionAccuracy  float64 `json:"assumption_accuracy"`
}

// GetStats retrieves user statistics
// GET /api/v1/metrics/stats
func (h *MetricsHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	userPublicID := api.GetUserID(r.Context())
	if userPublicID == "" {
		api.WriteError(w, http.StatusUnauthorized, api.ErrUnauthorized)
		return
	}

	var stats UserStats

	// Get aggregate stats
	err := h.pool.QueryRow(r.Context(), `
		SELECT
			total_sessions,
			total_entries,
			reflection_streak
		FROM journal_users
		WHERE public_id = $1
	`, userPublicID).Scan(
		&stats.TotalSessions,
		&stats.TotalEntries,
		&stats.ReflectionStreak,
	)
	if err != nil {
		// Return zeros for new users
		api.WriteJSON(w, http.StatusOK, stats)
		return
	}

	// Count active sessions
	h.pool.QueryRow(r.Context(), `
		SELECT COUNT(*) FROM journal_sessions s
		JOIN journal_users u ON s.user_id = u.id
		WHERE u.public_id = $1 AND s.status = 'active'
	`, userPublicID).Scan(&stats.ActiveSessions)

	// Count by entry type
	rows, err := h.pool.Query(r.Context(), `
		SELECT entry_type, COUNT(*)
		FROM journal_entries e
		JOIN journal_users u ON e.user_id = u.id
		WHERE u.public_id = $1
		GROUP BY entry_type
	`, userPublicID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var entryType string
			var count int
			if err := rows.Scan(&entryType, &count); err == nil {
				switch entryType {
				case "assumption":
					stats.TotalAssumptions = count
				case "challenge":
					stats.TotalChallenges = count
				case "reflection":
					stats.TotalReflections = count
				}
			}
		}
	}

	// Calculate assumption accuracy
	if stats.TotalAssumptions > 0 {
		var supported int
		h.pool.QueryRow(r.Context(), `
			SELECT COUNT(*) FROM journal_entries e
			JOIN journal_users u ON e.user_id = u.id
			WHERE u.public_id = $1
				AND e.entry_type = 'assumption'
				AND e.assumption_status = 'supported'
		`, userPublicID).Scan(&supported)
		stats.AssumptionAccuracy = float64(supported) / float64(stats.TotalAssumptions) * 100
	}

	api.WriteJSON(w, http.StatusOK, stats)
}
