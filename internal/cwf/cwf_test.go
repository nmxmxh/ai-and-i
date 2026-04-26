package cwf

import (
	"strings"
	"testing"
)

func TestBuilder_Build(t *testing.T) {
	builder := NewBuilder(DefaultConfig())

	session := Session{
		Title:       "Test Session",
		SessionType: "exploration",
		Purpose:     "Testing the CWF builder",
	}

	entries := []Entry{
		{
			Type:    EntryTypeBaseline,
			Content: "I believe testing is important for code quality.",
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "Unit tests catch bugs early in development.",
			AssumptionStatus: AssumptionUnverified,
			Confidence:       0.8,
		},
		{
			Type:    EntryTypeChallenge,
			Content: "What about integration tests?",
		},
	}

	cwf := builder.Build(session, entries)

	// Check session section
	if !strings.Contains(cwf, "SESSION") {
		t.Error("CWF should contain SESSION line")
	}
	if !strings.Contains(cwf, "Test Session") {
		t.Error("CWF should contain session title")
	}

	// Check entry types
	if !strings.Contains(cwf, "BASELINE") {
		t.Error("CWF should contain BASELINE entry")
	}
	if !strings.Contains(cwf, "ASMP") {
		t.Error("CWF should contain ASMP entry")
	}
	if !strings.Contains(cwf, "CHAL") {
		t.Error("CWF should contain CHAL entry")
	}
}

func TestBuilder_BuildWithCompactContent(t *testing.T) {
	builder := NewBuilder(DefaultConfig())

	session := Session{
		Title:       "Compact Test",
		SessionType: "analysis",
		Purpose:     "Test compact content",
	}

	entries := []Entry{
		{
			Type:           EntryTypeBaseline,
			Content:        "This is the full content of the entry that is quite long.",
			ContentCompact: "Full content, long entry.",
		},
	}

	cwf := builder.Build(session, entries)

	// Should contain compact content when available
	if !strings.Contains(cwf, "Full content, long entry.") {
		t.Error("CWF should use compact content when available")
	}
}

func TestTypeCode_Coverage(t *testing.T) {
	expectedTypes := []EntryType{
		EntryTypeBaseline,
		EntryTypeHypothesis,
		EntryTypeAssumption,
		EntryTypeAIPrompt,
		EntryTypeAIResponse,
		EntryTypeChallenge,
		EntryTypeReflection,
		EntryTypeRevision,
		EntryTypeSynthesis,
	}

	for _, et := range expectedTypes {
		if code, ok := TypeCode[et]; !ok || code == "" {
			t.Errorf("Missing or empty type code for %s", et)
		}
	}
}

func TestStatusCode_Coverage(t *testing.T) {
	expectedStatuses := []AssumptionStatus{
		AssumptionUnverified,
		AssumptionSupported,
		AssumptionContradicted,
		AssumptionQuestioned,
	}

	for _, status := range expectedStatuses {
		if code, ok := StatusCode[status]; !ok || code == "" {
			t.Errorf("Missing or empty status code for %s", status)
		}
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if !config.IncludeBaseline {
		t.Error("IncludeBaseline should be true by default")
	}
	if !config.IncludeHypothesis {
		t.Error("IncludeHypothesis should be true by default")
	}
	if !config.IncludeAssumptions {
		t.Error("IncludeAssumptions should be true by default")
	}
	if !config.IncludeChallenges {
		t.Error("IncludeChallenges should be true by default")
	}
	if !config.IncludeReflections {
		t.Error("IncludeReflections should be true by default")
	}
	if config.IncludeAIResponses {
		t.Error("IncludeAIResponses should be false by default (usually too long)")
	}
	if config.MaxContentLength <= 0 {
		t.Error("MaxContentLength should be positive")
	}
	if config.MaxEntriesPerType <= 0 {
		t.Error("MaxEntriesPerType should be positive")
	}
	if config.MaxTotalTokens <= 0 {
		t.Error("MaxTotalTokens should be positive")
	}
}

func TestParse_RoundTrip(t *testing.T) {
	builder := NewBuilder(DefaultConfig())

	session := Session{
		Title:       "Round Trip Test",
		SessionType: "exploration",
		Purpose:     "Testing parse round trip",
	}

	entries := []Entry{
		{
			Type:       EntryTypeBaseline,
			Content:    "Initial belief statement",
			Confidence: 0.7,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "This is an assumption",
			AssumptionStatus: AssumptionSupported,
		},
	}

	cwfText := builder.Build(session, entries)

	parsedSession, parsedEntries, err := Parse(cwfText)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if parsedSession.Title != session.Title {
		t.Errorf("Expected session title %s, got %s", session.Title, parsedSession.Title)
	}
	if parsedSession.SessionType != session.SessionType {
		t.Errorf("Expected session type %s, got %s", session.SessionType, parsedSession.SessionType)
	}

	if len(parsedEntries) != len(entries) {
		t.Errorf("Expected %d entries, got %d", len(entries), len(parsedEntries))
	}
}

func TestBuilder_MaxEntriesPerType(t *testing.T) {
	config := DefaultConfig()
	config.MaxEntriesPerType = 2
	builder := NewBuilder(config)

	session := Session{
		Title:       "Max Entries Test",
		SessionType: "test",
	}

	entries := make([]Entry, 5)
	for i := range entries {
		entries[i] = Entry{
			Type:    EntryTypeBaseline,
			Content: "Test content",
		}
	}

	cwf := builder.Build(session, entries)
	count := strings.Count(cwf, "BASELINE")

	if count > 2 {
		t.Errorf("Expected at most 2 BASELINE entries, got %d", count)
	}
}

func TestBuilder_MaxTotalTokens(t *testing.T) {
	config := DefaultConfig()
	config.MaxTotalTokens = 50 // Very low limit
	builder := NewBuilder(config)

	session := Session{
		Title: "Token Limit Test",
	}

	// Create many long entries
	entries := make([]Entry, 10)
	for i := range entries {
		entries[i] = Entry{
			Type:    EntryTypeReflection,
			Content: "This is a longer piece of content that takes up tokens.",
		}
	}

	cwf := builder.Build(session, entries)

	// Should still produce output but be limited
	if cwf == "" {
		t.Error("CWF should not be empty")
	}
}

func TestFormatSimilarEntry(t *testing.T) {
	result := FormatSimilarEntry(0.85, "Similar content", EntryTypeBaseline)

	if !strings.Contains(result, "SIMILAR") {
		t.Error("Should contain SIMILAR marker")
	}
	if !strings.Contains(result, "0.85") {
		t.Error("Should contain similarity score")
	}
	if !strings.Contains(result, "BASELINE") {
		t.Error("Should contain entry type code")
	}
}

func TestFormatMemory(t *testing.T) {
	result := FormatMemory("Past Session", "Memory content", EntryTypeReflection)

	if !strings.Contains(result, "MEMORY") {
		t.Error("Should contain MEMORY marker")
	}
	if !strings.Contains(result, "Past Session") {
		t.Error("Should contain session title")
	}
	if !strings.Contains(result, "REFL") {
		t.Error("Should contain entry type code")
	}
}
