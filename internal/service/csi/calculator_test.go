package csi

import (
	"testing"
)

func TestComputeScore(t *testing.T) {
	calc := &Calculator{}

	tests := []struct {
		name     string
		metrics  *UserMetrics
		expected func(*Score) bool
	}{
		{
			name: "empty metrics returns zero score",
			metrics: &UserMetrics{
				UserID: 1,
			},
			expected: func(s *Score) bool {
				return s.Total == 0
			},
		},
		{
			name: "perfect engagement",
			metrics: &UserMetrics{
				UserID:            1,
				TotalSessions:     10,
				ActiveDays:        10,
				TotalChallenges:   100, // 10 per session = max
				TotalReflections:  50,  // 5 per day = max
				TotalAssumptions:  20,
				TestedAssumptions: 20, // 100% tested
				RevisedBeliefs:    6,  // 30% = expected rate
				AverageConfidenceDelta: 0.3,
			},
			expected: func(s *Score) bool {
				return s.ChallengeEngagement == 100 &&
					s.ReflectionFrequency == 100 &&
					s.AssumptionTracking == 100 &&
					s.Total >= 75
			},
		},
		{
			name: "partial engagement",
			metrics: &UserMetrics{
				UserID:            1,
				TotalSessions:     10,
				ActiveDays:        10,
				TotalChallenges:   50, // 5 per session = 50%
				TotalReflections:  25, // 2.5 per day = 50%
				TotalAssumptions:  20,
				TestedAssumptions: 10, // 50% tested
				RevisedBeliefs:    3,
				AverageConfidenceDelta: 0.2,
			},
			expected: func(s *Score) bool {
				return s.ChallengeEngagement == 50 &&
					s.ReflectionFrequency == 50 &&
					s.AssumptionTracking == 50 &&
					s.Total >= 30 && s.Total <= 60
			},
		},
		{
			name: "only assumptions tested",
			metrics: &UserMetrics{
				UserID:            1,
				TotalSessions:     5,
				ActiveDays:        5,
				TotalChallenges:   0,
				TotalReflections:  0,
				TotalAssumptions:  10,
				TestedAssumptions: 10,
				RevisedBeliefs:    0,
			},
			expected: func(s *Score) bool {
				return s.AssumptionTracking == 100 &&
					s.ChallengeEngagement == 0 &&
					s.ReflectionFrequency == 0
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := calc.computeScore(tt.metrics)
			if !tt.expected(score) {
				t.Errorf("unexpected score: CE=%.1f, RF=%.1f, AT=%.1f, BR=%.1f, Total=%.1f",
					score.ChallengeEngagement,
					score.ReflectionFrequency,
					score.AssumptionTracking,
					score.BeliefRevision,
					score.Total)
			}
		})
	}
}

func TestScoreBounds(t *testing.T) {
	calc := &Calculator{}

	// Test that scores stay within bounds even with extreme values
	metrics := &UserMetrics{
		UserID:            1,
		TotalSessions:     1,
		ActiveDays:        1,
		TotalChallenges:   1000, // Way more than max
		TotalReflections:  1000, // Way more than max
		TotalAssumptions:  100,
		TestedAssumptions: 100,
		RevisedBeliefs:    100,
		AverageConfidenceDelta: 1.0,
	}

	score := calc.computeScore(metrics)

	if score.ChallengeEngagement > 100 {
		t.Errorf("challenge engagement %.1f exceeds 100", score.ChallengeEngagement)
	}

	if score.ReflectionFrequency > 100 {
		t.Errorf("reflection frequency %.1f exceeds 100", score.ReflectionFrequency)
	}

	if score.Total > MaxCSI {
		t.Errorf("total %.1f exceeds MaxCSI %.1f", score.Total, MaxCSI)
	}

	if score.Total < MinCSI {
		t.Errorf("total %.1f below MinCSI %.1f", score.Total, MinCSI)
	}
}

func TestWeightsSum(t *testing.T) {
	sum := WeightChallengeEngagement +
		WeightReflectionFrequency +
		WeightAssumptionTracking +
		WeightBeliefRevision

	if sum != 1.0 {
		t.Errorf("weights sum to %.2f, expected 1.0", sum)
	}
}

func TestScoreComponents(t *testing.T) {
	calc := &Calculator{}

	// Test individual component calculations
	tests := []struct {
		name           string
		metrics        *UserMetrics
		checkComponent func(*Score) float64
		expected       float64
	}{
		{
			name: "challenge engagement 50%",
			metrics: &UserMetrics{
				TotalSessions:   10,
				TotalChallenges: 50, // 5 per session
			},
			checkComponent: func(s *Score) float64 { return s.ChallengeEngagement },
			expected:       50.0,
		},
		{
			name: "reflection frequency 40%",
			metrics: &UserMetrics{
				ActiveDays:       10,
				TotalReflections: 20, // 2 per day
			},
			checkComponent: func(s *Score) float64 { return s.ReflectionFrequency },
			expected:       40.0,
		},
		{
			name: "assumption tracking 75%",
			metrics: &UserMetrics{
				TotalAssumptions:  100,
				TestedAssumptions: 75,
			},
			checkComponent: func(s *Score) float64 { return s.AssumptionTracking },
			expected:       75.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := calc.computeScore(tt.metrics)
			actual := tt.checkComponent(score)
			if actual != tt.expected {
				t.Errorf("expected %.1f, got %.1f", tt.expected, actual)
			}
		})
	}
}

func TestSessionMetrics(t *testing.T) {
	metrics := &SessionMetrics{
		SessionID:          1,
		ChallengesIssued:   5,
		ChallengesEngaged:  3,
		ReflectionEntries:  2,
		AssumptionsCreated: 10,
		AssumptionsTested:  7,
		BeliefsRevised:     2,
		ConfidenceChanges:  []float64{0.2, 0.3, 0.1},
	}

	// Basic validation
	if metrics.SessionID != 1 {
		t.Errorf("expected session ID 1, got %d", metrics.SessionID)
	}

	if len(metrics.ConfidenceChanges) != 3 {
		t.Errorf("expected 3 confidence changes, got %d", len(metrics.ConfidenceChanges))
	}

	// Engagement rate
	engagementRate := float64(metrics.ChallengesEngaged) / float64(metrics.ChallengesIssued)
	if engagementRate != 0.6 {
		t.Errorf("expected engagement rate 0.6, got %.2f", engagementRate)
	}

	// Testing rate
	testingRate := float64(metrics.AssumptionsTested) / float64(metrics.AssumptionsCreated)
	if testingRate != 0.7 {
		t.Errorf("expected testing rate 0.7, got %.2f", testingRate)
	}
}
