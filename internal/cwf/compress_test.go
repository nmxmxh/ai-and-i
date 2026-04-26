package cwf

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"
	"time"
)

// TestCompress_Decompress tests basic Brotli round-trip
func TestCompress_Decompress(t *testing.T) {
	original := "SESSION|Test Session|exploration|Testing compression\nBASELINE|This is a test content|0.8\nASMP|U|An unverified assumption"

	compressed, err := Compress(original)
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	if len(compressed) >= len(original) {
		t.Logf("Warning: compressed size (%d) >= original size (%d), this can happen with small data", len(compressed), len(original))
	}

	decompressed, err := Decompress(compressed)
	if err != nil {
		t.Fatalf("Decompress failed: %v", err)
	}

	if decompressed != original {
		t.Errorf("Round-trip failed:\nExpected: %s\nGot: %s", original, decompressed)
	}
}

// TestEncodeBinary_DecodeBinary tests binary format round-trip
func TestEncodeBinary_DecodeBinary(t *testing.T) {
	session := Session{
		Title:       "Binary Test Session",
		SessionType: "exploration",
		Purpose:     "Testing binary encoding",
	}

	entries := []Entry{
		{
			Type:       EntryTypeBaseline,
			Content:    "This is the baseline belief",
			Confidence: 0.85,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "This is an assumption to test",
			AssumptionStatus: AssumptionSupported,
			Confidence:       0.72,
		},
		{
			Type:          EntryTypeChallenge,
			Content:       "What about edge cases?",
			ChallengeType: "devils_advocate",
		},
		{
			Type:    EntryTypeReflection,
			Content: "This is a reflection on the process",
		},
	}

	// Encode
	encoded, err := EncodeBinary(session, entries)
	if err != nil {
		t.Fatalf("EncodeBinary failed: %v", err)
	}

	// Decode
	decodedSession, decodedEntries, err := DecodeBinary(encoded)
	if err != nil {
		t.Fatalf("DecodeBinary failed: %v", err)
	}

	// Verify session
	if decodedSession.Title != session.Title {
		t.Errorf("Session title mismatch: expected %q, got %q", session.Title, decodedSession.Title)
	}
	if decodedSession.SessionType != session.SessionType {
		t.Errorf("Session type mismatch: expected %q, got %q", session.SessionType, decodedSession.SessionType)
	}
	if decodedSession.Purpose != session.Purpose {
		t.Errorf("Session purpose mismatch: expected %q, got %q", session.Purpose, decodedSession.Purpose)
	}

	// Verify entry count
	if len(decodedEntries) != len(entries) {
		t.Fatalf("Entry count mismatch: expected %d, got %d", len(entries), len(decodedEntries))
	}

	// Verify each entry
	for i, original := range entries {
		decoded := decodedEntries[i]

		if decoded.Type != original.Type {
			t.Errorf("Entry %d type mismatch: expected %q, got %q", i, original.Type, decoded.Type)
		}
		if decoded.Content != original.Content {
			t.Errorf("Entry %d content mismatch: expected %q, got %q", i, original.Content, decoded.Content)
		}
		if decoded.AssumptionStatus != original.AssumptionStatus {
			t.Errorf("Entry %d status mismatch: expected %q, got %q", i, original.AssumptionStatus, decoded.AssumptionStatus)
		}
		if decoded.ChallengeType != original.ChallengeType {
			t.Errorf("Entry %d challenge type mismatch: expected %q, got %q", i, original.ChallengeType, decoded.ChallengeType)
		}

		// Confidence: account for fixed-point precision loss (3 decimal places)
		if math.Abs(decoded.Confidence-original.Confidence) > 0.001 {
			t.Errorf("Entry %d confidence mismatch: expected %f, got %f", i, original.Confidence, decoded.Confidence)
		}
	}
}

// TestEncodeBinaryCompressed_DecodeBinaryCompressed tests binary+gzip round-trip
func TestEncodeBinaryCompressed_DecodeBinaryCompressed(t *testing.T) {
	session := Session{
		Title:       "Compressed Binary Test",
		SessionType: "analysis",
		Purpose:     "Testing maximum compression",
	}

	entries := []Entry{
		{
			Type:       EntryTypeBaseline,
			Content:    "Repeated content helps compression. Repeated content helps compression. Repeated content helps compression.",
			Confidence: 0.9,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "Another assumption with similar patterns. Another assumption with similar patterns.",
			AssumptionStatus: AssumptionQuestioned,
		},
	}

	// Encode with compression
	encoded, err := EncodeBinaryCompressed(session, entries)
	if err != nil {
		t.Fatalf("EncodeBinaryCompressed failed: %v", err)
	}

	// Decode
	decodedSession, decodedEntries, err := DecodeBinaryCompressed(encoded)
	if err != nil {
		t.Fatalf("DecodeBinaryCompressed failed: %v", err)
	}

	// Verify
	if decodedSession.Title != session.Title {
		t.Errorf("Session title mismatch: expected %q, got %q", session.Title, decodedSession.Title)
	}
	if len(decodedEntries) != len(entries) {
		t.Errorf("Entry count mismatch: expected %d, got %d", len(entries), len(decodedEntries))
	}
}

// TestAllEntryTypes_RoundTrip tests all entry types for round-trip integrity
func TestAllEntryTypes_RoundTrip(t *testing.T) {
	session := Session{
		Title:       "All Types Test",
		SessionType: "comprehensive",
		Purpose:     "Test every entry type",
	}

	entries := []Entry{
		{Type: EntryTypeBaseline, Content: "Baseline content", Confidence: 0.7},
		{Type: EntryTypeHypothesis, Content: "Hypothesis content", Confidence: 0.6},
		{Type: EntryTypeAssumption, Content: "Assumption content", AssumptionStatus: AssumptionUnverified},
		{Type: EntryTypeAssumption, Content: "Supported assumption", AssumptionStatus: AssumptionSupported},
		{Type: EntryTypeAssumption, Content: "Contradicted assumption", AssumptionStatus: AssumptionContradicted},
		{Type: EntryTypeAssumption, Content: "Questioned assumption", AssumptionStatus: AssumptionQuestioned},
		{Type: EntryTypeAIPrompt, Content: "AI prompt content"},
		{Type: EntryTypeAIResponse, Content: "AI response content"},
		{Type: EntryTypeChallenge, Content: "Challenge question?", ChallengeType: "blind_spot"},
		{Type: EntryTypeReflection, Content: "Reflection content"},
		{Type: EntryTypeRevision, Content: "Revision content", Confidence: 0.85},
		{Type: EntryTypeSynthesis, Content: "Synthesis content"},
	}

	// Test binary format
	encoded, err := EncodeBinary(session, entries)
	if err != nil {
		t.Fatalf("EncodeBinary failed: %v", err)
	}

	_, decodedEntries, err := DecodeBinary(encoded)
	if err != nil {
		t.Fatalf("DecodeBinary failed: %v", err)
	}

	if len(decodedEntries) != len(entries) {
		t.Fatalf("Entry count mismatch: expected %d, got %d", len(entries), len(decodedEntries))
	}

	for i, original := range entries {
		decoded := decodedEntries[i]
		if decoded.Type != original.Type {
			t.Errorf("Entry %d: type mismatch - expected %q, got %q", i, original.Type, decoded.Type)
		}
		if decoded.Content != original.Content {
			t.Errorf("Entry %d: content mismatch - expected %q, got %q", i, original.Content, decoded.Content)
		}
	}
}

// TestTextCWF_RoundTrip tests text CWF format round-trip
func TestTextCWF_RoundTrip(t *testing.T) {
	session := Session{
		Title:       "Text CWF Test",
		SessionType: "validation",
		Purpose:     "Testing text format round-trip",
	}

	entries := []Entry{
		{
			Type:       EntryTypeBaseline,
			Content:    "Initial baseline belief",
			Confidence: 0.75,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "Key assumption to validate",
			AssumptionStatus: AssumptionSupported,
		},
		{
			Type:          EntryTypeChallenge,
			Content:       "Have we considered alternatives?",
			ChallengeType: "feynman",
		},
	}

	// Build CWF
	builder := NewBuilder(DefaultConfig())
	cwfText := builder.Build(session, entries)

	// Parse back
	parsedSession, parsedEntries, err := Parse(cwfText)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Verify session
	if parsedSession.Title != session.Title {
		t.Errorf("Session title mismatch: expected %q, got %q", session.Title, parsedSession.Title)
	}

	// Verify entry count
	if len(parsedEntries) != len(entries) {
		t.Errorf("Entry count mismatch: expected %d, got %d", len(entries), len(parsedEntries))
	}
}

// TestCompressionStats calculates and verifies compression ratios
func TestCompressionStats(t *testing.T) {
	session := Session{
		Title:       "Compression Stats Test",
		SessionType: "analysis",
		Purpose:     "Measure compression effectiveness",
	}

	// Create realistic entries
	entries := []Entry{
		{
			Type:       EntryTypeBaseline,
			Content:    "I believe that effective software development requires a balanced approach between rapid iteration and careful planning. The key is to find the right balance for each specific context and team.",
			Confidence: 0.8,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "Teams that invest in automated testing tend to have fewer production bugs and can iterate faster once the initial investment pays off.",
			AssumptionStatus: AssumptionSupported,
			Confidence:       0.85,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "Code review processes, while time-consuming, improve code quality and knowledge sharing across the team.",
			AssumptionStatus: AssumptionUnverified,
			Confidence:       0.7,
		},
		{
			Type:          EntryTypeChallenge,
			Content:       "What about the cost of maintaining test suites? Could the time be better spent on other quality measures?",
			ChallengeType: "devils_advocate",
		},
		{
			Type:    EntryTypeReflection,
			Content: "After considering the challenge, I realize that the ROI of testing depends heavily on the project's stability requirements and expected lifespan.",
		},
	}

	// Create equivalent JSON for comparison
	jsonData := struct {
		Session struct {
			Title       string `json:"title"`
			SessionType string `json:"session_type"`
			Purpose     string `json:"purpose"`
		} `json:"session"`
		Entries []struct {
			Type             string  `json:"type"`
			Content          string  `json:"content"`
			Confidence       float64 `json:"confidence,omitempty"`
			AssumptionStatus string  `json:"assumption_status,omitempty"`
			ChallengeType    string  `json:"challenge_type,omitempty"`
		} `json:"entries"`
	}{}

	jsonData.Session.Title = session.Title
	jsonData.Session.SessionType = session.SessionType
	jsonData.Session.Purpose = session.Purpose

	for _, e := range entries {
		jsonData.Entries = append(jsonData.Entries, struct {
			Type             string  `json:"type"`
			Content          string  `json:"content"`
			Confidence       float64 `json:"confidence,omitempty"`
			AssumptionStatus string  `json:"assumption_status,omitempty"`
			ChallengeType    string  `json:"challenge_type,omitempty"`
		}{
			Type:             string(e.Type),
			Content:          e.Content,
			Confidence:       e.Confidence,
			AssumptionStatus: string(e.AssumptionStatus),
			ChallengeType:    e.ChallengeType,
		})
	}

	jsonBytes, err := json.MarshalIndent(jsonData, "", "  ")
	if err != nil {
		t.Fatalf("JSON marshal failed: %v", err)
	}

	stats, err := CalculateCompressionStats(session, entries, string(jsonBytes))
	if err != nil {
		t.Fatalf("CalculateCompressionStats failed: %v", err)
	}

	t.Logf("Compression Statistics:")
	t.Logf("  Original JSON:     %d bytes", stats.OriginalSize)
	t.Logf("  Text CWF:          %d bytes (%.1f%% savings vs JSON)", stats.TextCWFSize, stats.TextSavingsRatio*100)
	t.Logf("  CWF + Brotli:      %d bytes (%.1f%% savings vs CWF)", stats.BrotliSize, stats.BrotliSavingsRatio*100)
	t.Logf("  Binary:            %d bytes (%.1f%% savings vs CWF)", stats.BinarySize, stats.BinarySavingsRatio*100)
	t.Logf("  Binary + Brotli:   %d bytes (%.1f%% total savings vs JSON)", stats.BinaryBrotliSize, stats.TotalSavingsRatio*100)

	// Verify CWF achieves significant savings vs JSON (typically 35-60%)
	if stats.TextSavingsRatio < 0.35 {
		t.Errorf("Text CWF savings too low: %.1f%% (expected > 35%%)", stats.TextSavingsRatio*100)
	}

	// Verify binary+brotli achieves maximum savings (typically 70-85%)
	if stats.TotalSavingsRatio < 0.70 {
		t.Errorf("Total compression savings too low: %.1f%% (expected > 70%%)", stats.TotalSavingsRatio*100)
	}
}

// TestLargePayload_RoundTrip tests round-trip with larger data
func TestLargePayload_RoundTrip(t *testing.T) {
	session := Session{
		Title:       "Large Payload Test",
		SessionType: "stress_test",
		Purpose:     "Testing with many entries and large content",
	}

	// Create 100 entries with varying content
	entries := make([]Entry, 100)
	for i := range entries {
		switch i % 5 {
		case 0:
			entries[i] = Entry{
				Type:       EntryTypeBaseline,
				Content:    "This is baseline content number " + string(rune('A'+i%26)) + ". It contains enough text to be meaningful.",
				Confidence: float64(50+i%50) / 100.0,
			}
		case 1:
			entries[i] = Entry{
				Type:             EntryTypeAssumption,
				Content:          "Assumption " + string(rune('A'+i%26)) + ": We assume this pattern holds in general cases.",
				AssumptionStatus: []AssumptionStatus{AssumptionUnverified, AssumptionSupported, AssumptionContradicted, AssumptionQuestioned}[i%4],
			}
		case 2:
			entries[i] = Entry{
				Type:          EntryTypeChallenge,
				Content:       "Challenge question " + string(rune('A'+i%26)) + ": What evidence supports this?",
				ChallengeType: []string{"devils_advocate", "blind_spot", "feynman", "logic_auditor"}[i%4],
			}
		case 3:
			entries[i] = Entry{
				Type:    EntryTypeReflection,
				Content: "Reflection " + string(rune('A'+i%26)) + ": Upon deeper consideration, the implications become clearer.",
			}
		case 4:
			entries[i] = Entry{
				Type:       EntryTypeHypothesis,
				Content:    "Hypothesis " + string(rune('A'+i%26)) + ": If X then Y should follow logically.",
				Confidence: float64(60+i%40) / 100.0,
			}
		}
	}

	// Test binary format (limited to 255 entries)
	encoded, err := EncodeBinary(session, entries)
	if err != nil {
		t.Fatalf("EncodeBinary failed: %v", err)
	}

	_, decodedEntries, err := DecodeBinary(encoded)
	if err != nil {
		t.Fatalf("DecodeBinary failed: %v", err)
	}

	// Binary format is limited to 255 entries
	expectedCount := 100
	if expectedCount > 255 {
		expectedCount = 255
	}
	if len(decodedEntries) != expectedCount {
		t.Errorf("Entry count mismatch: expected %d, got %d", expectedCount, len(decodedEntries))
	}

	// Verify content integrity for all decoded entries
	for i, decoded := range decodedEntries {
		if decoded.Content != entries[i].Content {
			t.Errorf("Entry %d content corrupted", i)
		}
	}
}

// TestEdgeCases tests edge cases and boundary conditions
func TestEdgeCases(t *testing.T) {
	t.Run("empty session", func(t *testing.T) {
		session := Session{}
		entries := []Entry{}

		encoded, err := EncodeBinary(session, entries)
		if err != nil {
			t.Fatalf("EncodeBinary failed: %v", err)
		}

		decodedSession, decodedEntries, err := DecodeBinary(encoded)
		if err != nil {
			t.Fatalf("DecodeBinary failed: %v", err)
		}

		if decodedSession.Title != "" || decodedSession.SessionType != "" || decodedSession.Purpose != "" {
			t.Error("Expected empty session")
		}
		if len(decodedEntries) != 0 {
			t.Error("Expected no entries")
		}
	})

	t.Run("unicode content", func(t *testing.T) {
		session := Session{
			Title:       "Unicode Test 日本語 🎉",
			SessionType: "multilingual",
			Purpose:     "Тест юникода",
		}

		entries := []Entry{
			{
				Type:    EntryTypeBaseline,
				Content: "Contains emoji 🚀 and CJK characters 中文 한국어",
			},
		}

		encoded, err := EncodeBinary(session, entries)
		if err != nil {
			t.Fatalf("EncodeBinary failed: %v", err)
		}

		decodedSession, decodedEntries, err := DecodeBinary(encoded)
		if err != nil {
			t.Fatalf("DecodeBinary failed: %v", err)
		}

		if decodedSession.Title != session.Title {
			t.Errorf("Unicode title corrupted: expected %q, got %q", session.Title, decodedSession.Title)
		}
		if len(decodedEntries) > 0 && decodedEntries[0].Content != entries[0].Content {
			t.Errorf("Unicode content corrupted: expected %q, got %q", entries[0].Content, decodedEntries[0].Content)
		}
	})

	t.Run("special characters", func(t *testing.T) {
		session := Session{
			Title:   "Pipe|test|session",
			Purpose: "Test\nwith\nnewlines",
		}

		entries := []Entry{
			{
				Type:    EntryTypeReflection,
				Content: "Content with | pipes | and\ttabs\nand newlines",
			},
		}

		// Binary should handle these fine
		encoded, err := EncodeBinary(session, entries)
		if err != nil {
			t.Fatalf("EncodeBinary failed: %v", err)
		}

		decodedSession, decodedEntries, err := DecodeBinary(encoded)
		if err != nil {
			t.Fatalf("DecodeBinary failed: %v", err)
		}

		if decodedSession.Title != session.Title {
			t.Errorf("Special chars in title corrupted")
		}
		if len(decodedEntries) > 0 && decodedEntries[0].Content != entries[0].Content {
			t.Errorf("Special chars in content corrupted")
		}
	})

	t.Run("zero confidence", func(t *testing.T) {
		entries := []Entry{{Type: EntryTypeBaseline, Content: "Test", Confidence: 0.0}}
		encoded, _ := EncodeBinary(Session{}, entries)
		_, decoded, _ := DecodeBinary(encoded)
		if len(decoded) > 0 && decoded[0].Confidence != 0.0 {
			t.Error("Zero confidence not preserved")
		}
	})

	t.Run("max confidence", func(t *testing.T) {
		entries := []Entry{{Type: EntryTypeBaseline, Content: "Test", Confidence: 1.0}}
		encoded, _ := EncodeBinary(Session{}, entries)
		_, decoded, _ := DecodeBinary(encoded)
		if len(decoded) > 0 && decoded[0].Confidence != 1.0 {
			t.Error("Max confidence not preserved")
		}
	})
}

// TestInvalidData tests error handling for invalid input
func TestInvalidData(t *testing.T) {
	t.Run("invalid magic bytes", func(t *testing.T) {
		_, _, err := DecodeBinary([]byte{0x00, 0x00, 0x01, 0x00})
		if err == nil {
			t.Error("Expected error for invalid magic bytes")
		}
	})

	t.Run("truncated data", func(t *testing.T) {
		_, _, err := DecodeBinary([]byte{0xCF, 0xBB}) // Only magic, no version
		if err == nil {
			t.Error("Expected error for truncated data")
		}
	})

	t.Run("empty data", func(t *testing.T) {
		_, _, err := DecodeBinary([]byte{})
		if err == nil {
			t.Error("Expected error for empty data")
		}
	})

	t.Run("invalid brotli", func(t *testing.T) {
		_, err := Decompress([]byte{0x00, 0x01, 0x02, 0x03})
		if err == nil {
			t.Error("Expected error for invalid brotli data")
		}
	})
}

// BenchmarkCompressionFormats benchmarks different compression formats
func BenchmarkCompressionFormats(b *testing.B) {
	session := Session{
		Title:       "Benchmark Session",
		SessionType: "performance",
		Purpose:     "Measuring encoding/decoding performance",
	}

	entries := make([]Entry, 50)
	for i := range entries {
		entries[i] = Entry{
			Type:       EntryTypeBaseline,
			Content:    "This is benchmark content that represents typical journal entry text. It should be long enough to be representative.",
			Confidence: 0.75,
		}
	}

	builder := NewBuilder(DefaultConfig())

	b.Run("TextCWF_Build", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = builder.Build(session, entries)
		}
	})

	b.Run("TextCWF_Parse", func(b *testing.B) {
		cwf := builder.Build(session, entries)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _, _ = Parse(cwf)
		}
	})

	b.Run("Binary_Encode", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = EncodeBinary(session, entries)
		}
	})

	b.Run("Binary_Decode", func(b *testing.B) {
		data, _ := EncodeBinary(session, entries)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _, _ = DecodeBinary(data)
		}
	})

	b.Run("Brotli_Compress", func(b *testing.B) {
		cwf := builder.Build(session, entries)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = Compress(cwf)
		}
	})

	b.Run("Brotli_CompressFast", func(b *testing.B) {
		cwf := builder.Build(session, entries)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = CompressFast(cwf)
		}
	})

	b.Run("Brotli_Decompress", func(b *testing.B) {
		cwf := builder.Build(session, entries)
		compressed, _ := Compress(cwf)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = Decompress(compressed)
		}
	})

	b.Run("BinaryBrotli_Encode", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = EncodeBinaryCompressed(session, entries)
		}
	})

	b.Run("BinaryBrotli_EncodeFast", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = EncodeBinaryCompressedFast(session, entries)
		}
	})

	b.Run("BinaryBrotli_Decode", func(b *testing.B) {
		data, _ := EncodeBinaryCompressed(session, entries)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _, _ = DecodeBinaryCompressed(data)
		}
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// DETAILED VALIDATION TESTS
// ═══════════════════════════════════════════════════════════════════════════════

// TestDataIntegrity_SHA256 verifies data integrity using cryptographic hashes
func TestDataIntegrity_SHA256(t *testing.T) {
	session := Session{
		Title:       "Integrity Test Session",
		SessionType: "validation",
		Purpose:     "Verify no data corruption occurs during encoding/decoding",
	}

	entries := []Entry{
		{Type: EntryTypeBaseline, Content: "First baseline with specific content ABC123", Confidence: 0.777},
		{Type: EntryTypeAssumption, Content: "Assumption XYZ with status", AssumptionStatus: AssumptionSupported},
		{Type: EntryTypeChallenge, Content: "Challenge question: why?", ChallengeType: "devils_advocate"},
		{Type: EntryTypeReflection, Content: "Deep reflection on the matter at hand"},
		{Type: EntryTypeHypothesis, Content: "If A then B hypothesis", Confidence: 0.654},
	}

	// Create content hash before encoding
	originalHash := hashSessionAndEntries(session, entries)

	t.Run("binary_roundtrip_integrity", func(t *testing.T) {
		encoded, err := EncodeBinary(session, entries)
		if err != nil {
			t.Fatalf("EncodeBinary failed: %v", err)
		}

		decodedSession, decodedEntries, err := DecodeBinary(encoded)
		if err != nil {
			t.Fatalf("DecodeBinary failed: %v", err)
		}

		decodedHash := hashSessionAndEntries(decodedSession, decodedEntries)
		if originalHash != decodedHash {
			t.Errorf("Data integrity violation!\nOriginal hash: %s\nDecoded hash:  %s", originalHash, decodedHash)
		}
	})

	t.Run("binary_brotli_roundtrip_integrity", func(t *testing.T) {
		encoded, err := EncodeBinaryCompressed(session, entries)
		if err != nil {
			t.Fatalf("EncodeBinaryCompressed failed: %v", err)
		}

		decodedSession, decodedEntries, err := DecodeBinaryCompressed(encoded)
		if err != nil {
			t.Fatalf("DecodeBinaryCompressed failed: %v", err)
		}

		decodedHash := hashSessionAndEntries(decodedSession, decodedEntries)
		if originalHash != decodedHash {
			t.Errorf("Data integrity violation!\nOriginal hash: %s\nDecoded hash:  %s", originalHash, decodedHash)
		}
	})

	t.Run("text_cwf_brotli_roundtrip_integrity", func(t *testing.T) {
		builder := NewBuilder(DefaultConfig())
		cwfText := builder.Build(session, entries)

		compressed, err := Compress(cwfText)
		if err != nil {
			t.Fatalf("Compress failed: %v", err)
		}

		decompressed, err := Decompress(compressed)
		if err != nil {
			t.Fatalf("Decompress failed: %v", err)
		}

		if cwfText != decompressed {
			t.Error("Text CWF content changed after compression round-trip")
		}
	})
}

// hashSessionAndEntries creates a deterministic hash of session and entries
func hashSessionAndEntries(session Session, entries []Entry) string {
	h := sha256.New()
	h.Write([]byte(session.Title))
	h.Write([]byte(session.SessionType))
	h.Write([]byte(session.Purpose))

	for _, e := range entries {
		h.Write([]byte(e.Type))
		h.Write([]byte(e.Content))
		h.Write([]byte(e.AssumptionStatus))
		h.Write([]byte(e.ChallengeType))
		// Use fixed precision for confidence
		confStr := fmt.Sprintf("%.3f", e.Confidence)
		h.Write([]byte(confStr))
	}

	return hex.EncodeToString(h.Sum(nil))
}

// TestCrossFormatConsistency verifies all formats encode the same semantic data
func TestCrossFormatConsistency(t *testing.T) {
	session := Session{
		Title:       "Cross-Format Test",
		SessionType: "consistency",
		Purpose:     "Verify formats are semantically equivalent",
	}

	entries := []Entry{
		{Type: EntryTypeBaseline, Content: "Test content for cross-format validation", Confidence: 0.8},
		{Type: EntryTypeAssumption, Content: "Assumption for testing", AssumptionStatus: AssumptionQuestioned},
	}

	// Encode/decode through all formats
	binaryEncoded, _ := EncodeBinary(session, entries)
	binarySession, binaryEntries, _ := DecodeBinary(binaryEncoded)

	brotliEncoded, _ := EncodeBinaryCompressed(session, entries)
	brotliSession, brotliEntries, _ := DecodeBinaryCompressed(brotliEncoded)

	// Compare sessions
	if binarySession.Title != brotliSession.Title {
		t.Errorf("Session title mismatch between formats")
	}
	if binarySession.SessionType != brotliSession.SessionType {
		t.Errorf("Session type mismatch between formats")
	}

	// Compare entries
	if len(binaryEntries) != len(brotliEntries) {
		t.Fatalf("Entry count mismatch: binary=%d, brotli=%d", len(binaryEntries), len(brotliEntries))
	}

	for i := range binaryEntries {
		if binaryEntries[i].Type != brotliEntries[i].Type {
			t.Errorf("Entry %d type mismatch between formats", i)
		}
		if binaryEntries[i].Content != brotliEntries[i].Content {
			t.Errorf("Entry %d content mismatch between formats", i)
		}
	}
}

// TestRealisticCognitiveSession tests a realistic cognitive journaling scenario
func TestRealisticCognitiveSession(t *testing.T) {
	session := Session{
		Title:       "Should I switch to a microservices architecture?",
		SessionType: "decision_analysis",
		Purpose:     "Evaluate the trade-offs of migrating from monolith to microservices",
	}

	entries := []Entry{
		{
			Type:       EntryTypeBaseline,
			Content:    "Our monolithic application is becoming difficult to scale. The team has grown to 15 engineers and we're stepping on each other's toes. Deployment cycles are slow and risky.",
			Confidence: 0.9,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "Microservices will allow independent deployment and scaling of components.",
			AssumptionStatus: AssumptionSupported,
			Confidence:       0.85,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "The team has sufficient DevOps maturity to handle distributed systems complexity.",
			AssumptionStatus: AssumptionQuestioned,
			Confidence:       0.5,
		},
		{
			Type:             EntryTypeAssumption,
			Content:          "We can migrate incrementally without significant business disruption.",
			AssumptionStatus: AssumptionUnverified,
			Confidence:       0.6,
		},
		{
			Type:          EntryTypeChallenge,
			Content:       "Have you considered that distributed systems introduce new failure modes? Network partitions, eventual consistency, and distributed transactions are notoriously difficult.",
			ChallengeType: "devils_advocate",
		},
		{
			Type:          EntryTypeChallenge,
			Content:       "What specific scaling problems are you experiencing? Would vertical scaling or a modular monolith solve them more simply?",
			ChallengeType: "blind_spot_explorer",
		},
		{
			Type:    EntryTypeReflection,
			Content: "The challenge about DevOps maturity is concerning. We've struggled with our current CI/CD pipeline. Adding Kubernetes and service mesh complexity might be premature. Perhaps we should invest in improving our current deployment process first.",
		},
		{
			Type:       EntryTypeRevision,
			Content:    "Revised approach: Start with a modular monolith pattern, establish proper bounded contexts, and only extract services when we have clear scaling needs AND DevOps maturity.",
			Confidence: 0.75,
		},
		{
			Type:    EntryTypeSynthesis,
			Content: "Key insight: The desire for microservices was driven by organizational pain (coordination overhead) rather than technical necessity. The Inverse Conway Maneuver suggests we should first address team structure and boundaries within the monolith before distributing the system.",
		},
	}

	// Test all encoding formats with this realistic data
	t.Run("binary_encoding", func(t *testing.T) {
		encoded, err := EncodeBinary(session, entries)
		if err != nil {
			t.Fatalf("Failed to encode: %v", err)
		}

		decodedSession, decodedEntries, err := DecodeBinary(encoded)
		if err != nil {
			t.Fatalf("Failed to decode: %v", err)
		}

		validateRealisticSession(t, session, decodedSession, entries, decodedEntries)
	})

	t.Run("binary_brotli_encoding", func(t *testing.T) {
		encoded, err := EncodeBinaryCompressed(session, entries)
		if err != nil {
			t.Fatalf("Failed to encode: %v", err)
		}

		decodedSession, decodedEntries, err := DecodeBinaryCompressed(encoded)
		if err != nil {
			t.Fatalf("Failed to decode: %v", err)
		}

		validateRealisticSession(t, session, decodedSession, entries, decodedEntries)
	})

	t.Run("text_cwf_encoding", func(t *testing.T) {
		builder := NewBuilder(DefaultConfig())
		cwfText := builder.Build(session, entries)

		// Verify CWF contains expected markers
		expectedMarkers := []string{"SESSION", "BASELINE", "ASMP", "CHAL", "REFL", "REV", "SYNTH"}
		for _, marker := range expectedMarkers {
			if !strings.Contains(cwfText, marker) {
				t.Errorf("CWF missing expected marker: %s", marker)
			}
		}

		// Verify session title is present
		if !strings.Contains(cwfText, session.Title) {
			t.Error("CWF missing session title")
		}
	})

	t.Run("compression_efficiency", func(t *testing.T) {
		// Create JSON equivalent
		jsonData, _ := json.MarshalIndent(struct {
			Session Session `json:"session"`
			Entries []Entry `json:"entries"`
		}{session, entries}, "", "  ")

		stats, err := CalculateCompressionStats(session, entries, string(jsonData))
		if err != nil {
			t.Fatalf("Failed to calculate stats: %v", err)
		}

		t.Logf("Realistic Session Compression:")
		t.Logf("  JSON:              %d bytes", stats.OriginalSize)
		t.Logf("  Text CWF:          %d bytes (%.1f%% smaller)", stats.TextCWFSize, stats.TextSavingsRatio*100)
		t.Logf("  Binary+Brotli:     %d bytes (%.1f%% smaller)", stats.BinaryBrotliSize, stats.TotalSavingsRatio*100)

		// Realistic sessions should compress well
		if stats.TotalSavingsRatio < 0.65 {
			t.Errorf("Compression ratio lower than expected: %.1f%% (expected > 65%%)", stats.TotalSavingsRatio*100)
		}
	})
}

func validateRealisticSession(t *testing.T, origSession, decodedSession Session, origEntries, decodedEntries []Entry) {
	t.Helper()

	if decodedSession.Title != origSession.Title {
		t.Errorf("Session title: expected %q, got %q", origSession.Title, decodedSession.Title)
	}
	if decodedSession.SessionType != origSession.SessionType {
		t.Errorf("Session type: expected %q, got %q", origSession.SessionType, decodedSession.SessionType)
	}
	if decodedSession.Purpose != origSession.Purpose {
		t.Errorf("Session purpose: expected %q, got %q", origSession.Purpose, decodedSession.Purpose)
	}

	if len(decodedEntries) != len(origEntries) {
		t.Fatalf("Entry count: expected %d, got %d", len(origEntries), len(decodedEntries))
	}

	for i := range origEntries {
		if decodedEntries[i].Content != origEntries[i].Content {
			t.Errorf("Entry %d content mismatch:\nExpected: %q\nGot: %q", i, origEntries[i].Content, decodedEntries[i].Content)
		}
	}
}

// TestFuzzLikeRandomData tests with randomized data to catch edge cases
func TestFuzzLikeRandomData(t *testing.T) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Run multiple iterations with random data
	for iteration := 0; iteration < 50; iteration++ {
		t.Run(fmt.Sprintf("iteration_%d", iteration), func(t *testing.T) {
			session := Session{
				Title:       randomString(rng, 10+rng.Intn(50)),
				SessionType: randomString(rng, 5+rng.Intn(20)),
				Purpose:     randomString(rng, 20+rng.Intn(100)),
			}

			entryCount := 1 + rng.Intn(20)
			entries := make([]Entry, entryCount)
			entryTypes := []EntryType{EntryTypeBaseline, EntryTypeHypothesis, EntryTypeAssumption, EntryTypeChallenge, EntryTypeReflection}
			statuses := []AssumptionStatus{AssumptionUnverified, AssumptionSupported, AssumptionContradicted, AssumptionQuestioned}

			for i := range entries {
				entries[i] = Entry{
					Type:             entryTypes[rng.Intn(len(entryTypes))],
					Content:          randomString(rng, 10+rng.Intn(200)),
					Confidence:       float64(rng.Intn(1001)) / 1000.0,
					AssumptionStatus: statuses[rng.Intn(len(statuses))],
					ChallengeType:    randomString(rng, rng.Intn(20)),
				}
			}

			// Test binary round-trip
			encoded, err := EncodeBinary(session, entries)
			if err != nil {
				t.Fatalf("EncodeBinary failed: %v", err)
			}

			decodedSession, decodedEntries, err := DecodeBinary(encoded)
			if err != nil {
				t.Fatalf("DecodeBinary failed: %v", err)
			}

			// Verify session
			if decodedSession.Title != session.Title {
				t.Errorf("Session title corrupted")
			}

			// Verify entries
			if len(decodedEntries) != len(entries) {
				t.Errorf("Entry count mismatch: expected %d, got %d", len(entries), len(decodedEntries))
			}

			for i := range entries {
				if i >= len(decodedEntries) {
					break
				}
				if decodedEntries[i].Content != entries[i].Content {
					t.Errorf("Entry %d content corrupted", i)
				}
			}
		})
	}
}

func randomString(rng *rand.Rand, length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 .,!?-_"
	result := make([]byte, length)
	for i := range result {
		result[i] = chars[rng.Intn(len(chars))]
	}
	return string(result)
}

// TestTokenEstimation validates token counting accuracy
func TestTokenEstimation(t *testing.T) {
	testCases := []struct {
		name     string
		content  string
		minTokens int
		maxTokens int
	}{
		{"short", "Hello", 1, 3},
		{"medium", "This is a medium length sentence for testing.", 8, 15},
		{"long", "This is a significantly longer piece of text that should result in more tokens being counted. It includes multiple sentences and various punctuation marks!", 25, 50},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tokens := estimateTokens(tc.content)
			if tokens < tc.minTokens || tokens > tc.maxTokens {
				t.Errorf("Token estimate %d outside expected range [%d, %d] for content length %d",
					tokens, tc.minTokens, tc.maxTokens, len(tc.content))
			}
		})
	}
}

// TestBinaryFormatStability ensures binary format is stable across versions
func TestBinaryFormatStability(t *testing.T) {
	session := Session{
		Title:       "Stability Test",
		SessionType: "test",
		Purpose:     "Verify format stability",
	}

	entries := []Entry{
		{Type: EntryTypeBaseline, Content: "Fixed content", Confidence: 0.5},
	}

	encoded, _ := EncodeBinary(session, entries)

	// Verify magic bytes
	if !bytes.Equal(encoded[:2], MagicBinary) {
		t.Errorf("Magic bytes changed: expected %v, got %v", MagicBinary, encoded[:2])
	}

	// Verify version byte
	if encoded[2] != 1 {
		t.Errorf("Version byte changed: expected 1, got %d", encoded[2])
	}

	// Verify entry count byte
	if encoded[3] != 1 {
		t.Errorf("Entry count byte changed: expected 1, got %d", encoded[3])
	}
}

// TestCompressFastVsBest compares fast and best compression modes
func TestCompressFastVsBest(t *testing.T) {
	session := Session{
		Title:       "Compression Mode Test",
		SessionType: "comparison",
		Purpose:     "Compare fast vs best compression",
	}

	// Create entries with repetitive content (compresses well)
	entries := make([]Entry, 20)
	for i := range entries {
		entries[i] = Entry{
			Type:    EntryTypeReflection,
			Content: "This is repetitive content that should compress well. The more repetition, the better the compression ratio.",
		}
	}

	builder := NewBuilder(DefaultConfig())
	cwfText := builder.Build(session, entries)

	bestCompressed, _ := Compress(cwfText)
	fastCompressed, _ := CompressFast(cwfText)

	t.Logf("Original size:      %d bytes", len(cwfText))
	t.Logf("Best compression:   %d bytes (%.1f%% reduction)", len(bestCompressed), (1-float64(len(bestCompressed))/float64(len(cwfText)))*100)
	t.Logf("Fast compression:   %d bytes (%.1f%% reduction)", len(fastCompressed), (1-float64(len(fastCompressed))/float64(len(cwfText)))*100)

	// Fast should be larger but still provide compression
	if len(fastCompressed) >= len(cwfText) {
		t.Error("Fast compression didn't reduce size")
	}

	// Best should be smaller than or equal to fast
	if len(bestCompressed) > len(fastCompressed) {
		t.Error("Best compression produced larger output than fast")
	}

	// Both should decompress to original
	bestDecompressed, _ := Decompress(bestCompressed)
	fastDecompressed, _ := Decompress(fastCompressed)

	if bestDecompressed != cwfText {
		t.Error("Best compression round-trip failed")
	}
	if fastDecompressed != cwfText {
		t.Error("Fast compression round-trip failed")
	}
}

// TestAllAssumptionStatuses verifies all assumption status codes work correctly
func TestAllAssumptionStatuses(t *testing.T) {
	statuses := []struct {
		status AssumptionStatus
		code   string
	}{
		{AssumptionUnverified, "U"},
		{AssumptionSupported, "S"},
		{AssumptionContradicted, "C"},
		{AssumptionQuestioned, "Q"},
	}

	for _, tc := range statuses {
		t.Run(string(tc.status), func(t *testing.T) {
			// Verify code mapping
			if StatusCode[tc.status] != tc.code {
				t.Errorf("StatusCode[%s] = %q, want %q", tc.status, StatusCode[tc.status], tc.code)
			}

			// Test round-trip
			entries := []Entry{{
				Type:             EntryTypeAssumption,
				Content:          "Test assumption",
				AssumptionStatus: tc.status,
			}}

			encoded, _ := EncodeBinary(Session{}, entries)
			_, decoded, _ := DecodeBinary(encoded)

			if len(decoded) == 0 {
				t.Fatal("No entries decoded")
			}
			if decoded[0].AssumptionStatus != tc.status {
				t.Errorf("Status round-trip failed: expected %q, got %q", tc.status, decoded[0].AssumptionStatus)
			}
		})
	}
}

// TestAllEntryTypeCodes verifies all entry type codes are correct
func TestAllEntryTypeCodes(t *testing.T) {
	typeCodes := []struct {
		entryType EntryType
		code      string
	}{
		{EntryTypeBaseline, "BASELINE"},
		{EntryTypeHypothesis, "HYPO"},
		{EntryTypeAssumption, "ASMP"},
		{EntryTypeAIPrompt, "PROMPT"},
		{EntryTypeAIResponse, "RESP"},
		{EntryTypeChallenge, "CHAL"},
		{EntryTypeReflection, "REFL"},
		{EntryTypeRevision, "REV"},
		{EntryTypeSynthesis, "SYNTH"},
	}

	for _, tc := range typeCodes {
		t.Run(string(tc.entryType), func(t *testing.T) {
			if TypeCode[tc.entryType] != tc.code {
				t.Errorf("TypeCode[%s] = %q, want %q", tc.entryType, TypeCode[tc.entryType], tc.code)
			}
		})
	}
}
