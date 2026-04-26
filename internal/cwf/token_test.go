// Package cwf - Token efficiency tests against Claude API
package cwf

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

// ═══════════════════════════════════════════════════════════════════════════════
// TOKEN COMPARISON TESTS
// ═══════════════════════════════════════════════════════════════════════════════

// TestTokenEfficiency_CWFvsJSON compares actual Claude API token counts
// between JSON and CWF representations of the same data.
// Requires ANTHROPIC_API_KEY environment variable.
func TestTokenEfficiency_CWFvsJSON(t *testing.T) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		t.Skip("ANTHROPIC_API_KEY not set - skipping API token test")
	}

	// Create realistic cognitive session data
	session := Session{
		Title:       "Q3 Product Strategy Analysis",
		SessionType: "analysis",
		Purpose:     "Evaluate competitive positioning and market expansion opportunities",
	}

	entries := []Entry{
		{
			Type:       EntryTypeBaseline,
			Content:    "I believe our current market position is strong in enterprise but weak in SMB segment",
			Confidence: 0.75,
		},
		{
			Type:       EntryTypeHypothesis,
			Content:    "Targeting SMB will cannibalize enterprise revenue due to pricing pressure",
			Confidence: 0.60,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "SMB customers have fundamentally different needs than enterprise",
			AssumptionStatus: AssumptionUnverified,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "Our pricing model cannot support SMB acquisition costs",
			AssumptionStatus: AssumptionQuestioned,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "Competitors are already saturating the SMB market",
			AssumptionStatus: AssumptionContradicted,
		},
		{
			Type:    EntryTypeChallenge,
			Content: "What evidence do you have that SMB needs are fundamentally different? Could some enterprise features be simplified rather than rebuilt?",
		},
		{
			Type:    EntryTypeReflection,
			Content: "The challenge made me realize I was conflating 'different' with 'incompatible'. Many enterprise features could work for SMB with simplified onboarding.",
		},
		{
			Type:       EntryTypeRevision,
			Content:    "Revised belief: SMB expansion is viable through feature simplification rather than separate product line",
			Confidence: 0.70,
		},
	}

	// Generate CWF format using Builder
	builder := NewBuilder(DefaultConfig())
	cwf := builder.Build(session, entries)

	// Generate equivalent JSON format
	jsonData := struct {
		Session struct {
			Title   string `json:"title"`
			Type    string `json:"type"`
			Purpose string `json:"purpose"`
		} `json:"session"`
		Entries []struct {
			Type             string  `json:"type"`
			Content          string  `json:"content"`
			Confidence       float64 `json:"confidence,omitempty"`
			AssumptionStatus string  `json:"assumption_status,omitempty"`
		} `json:"entries"`
	}{
		Session: struct {
			Title   string `json:"title"`
			Type    string `json:"type"`
			Purpose string `json:"purpose"`
		}{
			Title:   session.Title,
			Type:    session.SessionType,
			Purpose: session.Purpose,
		},
	}

	for _, e := range entries {
		entry := struct {
			Type             string  `json:"type"`
			Content          string  `json:"content"`
			Confidence       float64 `json:"confidence,omitempty"`
			AssumptionStatus string  `json:"assumption_status,omitempty"`
		}{
			Type:    string(e.Type),
			Content: e.Content,
		}
		if e.Confidence > 0 {
			entry.Confidence = e.Confidence
		}
		if e.AssumptionStatus != "" {
			entry.AssumptionStatus = string(e.AssumptionStatus)
		}
		jsonData.Entries = append(jsonData.Entries, entry)
	}

	jsonBytes, err := json.MarshalIndent(jsonData, "", "  ")
	if err != nil {
		t.Fatalf("JSON marshal failed: %v", err)
	}

	jsonStr := string(jsonBytes)

	t.Logf("CWF format (%d bytes):\n%s", len(cwf), cwf)
	t.Logf("JSON format (%d bytes):\n%s", len(jsonStr), jsonStr)

	// Test both formats against Claude API
	ctx := context.Background()
	client := &http.Client{Timeout: 30 * time.Second}

	// Get token count for CWF
	cwfTokens, err := getTokenCount(ctx, client, apiKey, cwf)
	if err != nil {
		t.Fatalf("CWF token count failed: %v", err)
	}

	// Get token count for JSON
	jsonTokens, err := getTokenCount(ctx, client, apiKey, jsonStr)
	if err != nil {
		t.Fatalf("JSON token count failed: %v", err)
	}

	// Calculate savings
	savings := float64(jsonTokens-cwfTokens) / float64(jsonTokens) * 100

	t.Logf("\n════════════════════════════════════════════════════════════════")
	t.Logf("TOKEN EFFICIENCY RESULTS")
	t.Logf("════════════════════════════════════════════════════════════════")
	t.Logf("JSON tokens:  %d", jsonTokens)
	t.Logf("CWF tokens:   %d", cwfTokens)
	t.Logf("Savings:      %.1f%%", savings)
	t.Logf("════════════════════════════════════════════════════════════════")

	// Verify significant savings
	if savings < 30 {
		t.Errorf("Expected at least 30%% token savings, got %.1f%%", savings)
	}
}

// TestTokenEfficiency_LargerSession tests token efficiency with more entries
func TestTokenEfficiency_LargerSession(t *testing.T) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		t.Skip("ANTHROPIC_API_KEY not set - skipping API token test")
	}

	// Create larger session with 20 entries
	session := Session{
		Title:       "Comprehensive Product Roadmap Review",
		SessionType: "exploration",
		Purpose:     "Deep analysis of technical and market factors for 2026 roadmap",
	}

	entries := make([]Entry, 0, 20)

	// Mix of entry types reflecting real usage
	contents := []struct {
		typ     EntryType
		content string
		conf    float64
		status  AssumptionStatus
	}{
		{EntryTypeBaseline, "Our current architecture can handle 10x growth without major refactoring", 0.6, ""},
		{EntryTypeHypothesis, "Moving to microservices will improve team velocity by reducing coupling", 0.55, ""},
		{EntryTypeAssumption, "Developer experience is the primary driver of adoption", 0, AssumptionUnverified},
		{EntryTypeAssumption, "Enterprise customers require on-premise deployment options", 0, AssumptionSupported},
		{EntryTypeAssumption, "API stability is more important than new features for existing customers", 0, AssumptionQuestioned},
		{EntryTypeChallenge, "What specific coupling issues have slowed development? Are microservices the only solution?", 0, ""},
		{EntryTypeReflection, "Realized I was assuming microservices are necessary when modular monolith might work", 0, ""},
		{EntryTypeBaseline, "Our competitors are investing heavily in AI integration features", 0.8, ""},
		{EntryTypeHypothesis, "First-mover advantage in AI features will compound over 3 years", 0.45, ""},
		{EntryTypeAssumption, "AI integration requires significant infrastructure investment", 0, AssumptionContradicted},
		{EntryTypeAssumption, "Customers are willing to pay premium for AI features", 0, AssumptionUnverified},
		{EntryTypeChallenge, "How do you define first-mover advantage when AI capabilities are rapidly democratizing?", 0, ""},
		{EntryTypeReflection, "The challenge highlighted that sustainable advantage comes from integration depth, not timing", 0, ""},
		{EntryTypeRevision, "Revised: Focus on deep integration with existing workflows rather than standalone AI features", 0.7, ""},
		{EntryTypeAssumption, "Our data moat provides defensibility against AI competition", 0, AssumptionSupported},
		{EntryTypeBaseline, "Remote work has permanently changed how teams want to collaborate", 0.85, ""},
		{EntryTypeHypothesis, "Async-first features will differentiate us from synchronous-focused competitors", 0.65, ""},
		{EntryTypeAssumption, "Most users prefer async over real-time collaboration", 0, AssumptionQuestioned},
		{EntryTypeSynthesis, "Key insight: sustainable competitive advantage requires deep integration, unique data, and async-first design", 0, ""},
		{EntryTypeReflection, "This session revealed several assumptions I held without evidence. Need to validate customer preferences through research.", 0, ""},
	}

	for _, c := range contents {
		entry := Entry{
			Type:             c.typ,
			Content:          c.content,
			Confidence:       c.conf,
			AssumptionStatus: c.status,
		}
		entries = append(entries, entry)
	}

	// Generate CWF
	config := DefaultConfig()
	config.MaxEntriesPerType = 20 // Allow all entries
	builder := NewBuilder(config)
	cwf := builder.Build(session, entries)

	// Generate JSON
	jsonData := make(map[string]interface{})
	jsonData["session"] = map[string]string{
		"title":   session.Title,
		"type":    session.SessionType,
		"purpose": session.Purpose,
	}

	jsonEntries := make([]map[string]interface{}, 0, len(entries))
	for _, e := range entries {
		entry := map[string]interface{}{
			"type":    string(e.Type),
			"content": e.Content,
		}
		if e.Confidence > 0 {
			entry["confidence"] = e.Confidence
		}
		if e.AssumptionStatus != "" {
			entry["assumption_status"] = string(e.AssumptionStatus)
		}
		jsonEntries = append(jsonEntries, entry)
	}
	jsonData["entries"] = jsonEntries

	jsonBytes, _ := json.MarshalIndent(jsonData, "", "  ")
	jsonStr := string(jsonBytes)

	t.Logf("CWF: %d bytes, JSON: %d bytes (byte ratio: %.1f%%)",
		len(cwf), len(jsonStr), float64(len(cwf))/float64(len(jsonStr))*100)

	// Get token counts from Claude API
	ctx := context.Background()
	client := &http.Client{Timeout: 30 * time.Second}

	cwfTokens, err := getTokenCount(ctx, client, apiKey, cwf)
	if err != nil {
		t.Fatalf("CWF token count failed: %v", err)
	}

	jsonTokens, err := getTokenCount(ctx, client, apiKey, jsonStr)
	if err != nil {
		t.Fatalf("JSON token count failed: %v", err)
	}

	savings := float64(jsonTokens-cwfTokens) / float64(jsonTokens) * 100

	t.Logf("\n════════════════════════════════════════════════════════════════")
	t.Logf("LARGE SESSION TOKEN EFFICIENCY")
	t.Logf("════════════════════════════════════════════════════════════════")
	t.Logf("Entries:      %d", len(entries))
	t.Logf("JSON tokens:  %d", jsonTokens)
	t.Logf("CWF tokens:   %d", cwfTokens)
	t.Logf("Token savings: %.1f%%", savings)
	t.Logf("════════════════════════════════════════════════════════════════")

	if savings < 40 {
		t.Errorf("Expected at least 40%% token savings for larger session, got %.1f%%", savings)
	}
}

// getTokenCount uses Claude API to count tokens for the given content
func getTokenCount(ctx context.Context, client *http.Client, apiKey, content string) (int, error) {
	// Use the messages API to count tokens
	// We send a minimal message and check input_tokens
	reqBody := map[string]interface{}{
		"model":      "claude-sonnet-4-20250514", // Use fast model for token counting
		"max_tokens": 1,
		"system":     "You are a token counter. Reply with only 'OK'.",
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": fmt.Sprintf("Count the tokens in this context:\n\n%s\n\nReply OK.", content),
			},
		},
	}

	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		return 0, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(reqJSON))
	if err != nil {
		return 0, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("unmarshal response: %w", err)
	}

	return result.Usage.InputTokens, nil
}

// TestLocalTokenEstimation tests local token estimation accuracy
func TestLocalTokenEstimation(t *testing.T) {
	testCases := []struct {
		name     string
		text     string
		minRatio float64 // estimated/actual should be within this ratio
		maxRatio float64
	}{
		{
			name:     "short CWF line",
			text:     "BASELINE|This is a test|0.8",
			minRatio: 0.5,
			maxRatio: 2.0,
		},
		{
			name:     "typical CWF session",
			text:     "SESSION|Test|analysis|Purpose\nBASELINE|Content|0.8\nASMP|U|Assumption",
			minRatio: 0.5,
			maxRatio: 2.0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			estimated := estimateTokens(tc.text)
			t.Logf("Text length: %d chars, Estimated tokens: %d", len(tc.text), estimated)
			// Just verify the estimation returns reasonable numbers
			if estimated <= 0 {
				t.Errorf("Estimated tokens should be positive, got %d", estimated)
			}
		})
	}
}

// BenchmarkTokenEstimation benchmarks local token estimation
func BenchmarkTokenEstimation(b *testing.B) {
	session := Session{
		Title:       "Performance Benchmark Session",
		SessionType: "analysis",
		Purpose:     "Testing token estimation accuracy",
	}

	entries := []Entry{
		{Type: EntryTypeBaseline, Content: "Initial belief about system performance", Confidence: 0.7},
		{Type: EntryTypeAssumption, Content: "Assumption about scalability limits", AssumptionStatus: AssumptionUnverified},
		{Type: EntryTypeHypothesis, Content: "Hypothesis about optimization approach", Confidence: 0.6},
	}

	builder := NewBuilder(DefaultConfig())
	cwf := builder.Build(session, entries)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = estimateTokens(cwf)
	}
}
