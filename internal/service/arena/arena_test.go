package arena

import (
	"testing"
	"time"
)

func TestNewArena(t *testing.T) {
	a := NewArena(1, 100, "Test Session", "exploration", "Testing the arena")

	if a.SessionID() != 1 {
		t.Errorf("expected session ID 1, got %d", a.SessionID())
	}

	if a.UserID() != 100 {
		t.Errorf("expected user ID 100, got %d", a.UserID())
	}

	stats := a.Stats()
	if stats.EntryCount != 0 {
		t.Errorf("expected 0 entries, got %d", stats.EntryCount)
	}
}

func TestArenaAddEntry(t *testing.T) {
	a := NewArena(1, 100, "Test Session", "exploration", "Testing")

	entry := &Entry{
		Type:       "baseline",
		Content:    "This is my baseline belief about the topic",
		Confidence: 0.8,
		CreatedAt:  time.Now(),
	}

	id, err := a.AddEntry(entry)
	if err != nil {
		t.Fatalf("failed to add entry: %v", err)
	}

	if id != 1 {
		t.Errorf("expected entry ID 1, got %d", id)
	}

	stats := a.Stats()
	if stats.EntryCount != 1 {
		t.Errorf("expected 1 entry, got %d", stats.EntryCount)
	}
}

func TestArenaGetEntry(t *testing.T) {
	a := NewArena(1, 100, "Test Session", "exploration", "Testing")

	entry := &Entry{
		Type:       "assumption",
		Content:    "I assume this is true",
		Confidence: 0.7,
		AssumptionStatus: "unverified",
		CreatedAt:  time.Now(),
	}

	id, _ := a.AddEntry(entry)

	retrieved, err := a.GetEntry(id)
	if err != nil {
		t.Fatalf("failed to get entry: %v", err)
	}

	if retrieved.Content != entry.Content {
		t.Errorf("content mismatch: expected %q, got %q", entry.Content, retrieved.Content)
	}

	if retrieved.Type != entry.Type {
		t.Errorf("type mismatch: expected %q, got %q", entry.Type, retrieved.Type)
	}
}

func TestArenaGetEntryNotFound(t *testing.T) {
	a := NewArena(1, 100, "Test Session", "exploration", "Testing")

	_, err := a.GetEntry(999)
	if err == nil {
		t.Error("expected error for non-existent entry")
	}
}

func TestArenaGetAllEntries(t *testing.T) {
	a := NewArena(1, 100, "Test Session", "exploration", "Testing")

	entries := []*Entry{
		{Type: "baseline", Content: "Baseline 1", CreatedAt: time.Now()},
		{Type: "hypothesis", Content: "Hypothesis 1", CreatedAt: time.Now()},
		{Type: "assumption", Content: "Assumption 1", CreatedAt: time.Now()},
	}

	for _, e := range entries {
		_, _ = a.AddEntry(e)
	}

	all := a.GetAllEntries()
	if len(all) != 3 {
		t.Errorf("expected 3 entries, got %d", len(all))
	}
}

func TestArenaSetEmbedding(t *testing.T) {
	a := NewArena(1, 100, "Test Session", "exploration", "Testing")

	entry := &Entry{
		Type:      "baseline",
		Content:   "Test content",
		CreatedAt: time.Now(),
	}

	id, _ := a.AddEntry(entry)

	// Create a test embedding
	embedding := make([]float32, EmbeddingDim)
	for i := range embedding {
		embedding[i] = float32(i) / float32(EmbeddingDim)
	}

	err := a.SetEmbedding(id, embedding)
	if err != nil {
		t.Fatalf("failed to set embedding: %v", err)
	}

	// Retrieve embedding
	retrieved, err := a.GetEmbedding(id)
	if err != nil {
		t.Fatalf("failed to get embedding: %v", err)
	}

	if len(retrieved) != EmbeddingDim {
		t.Errorf("expected embedding dimension %d, got %d", EmbeddingDim, len(retrieved))
	}
}

func TestArenaSetEmbeddingInvalidDimension(t *testing.T) {
	a := NewArena(1, 100, "Test Session", "exploration", "Testing")

	entry := &Entry{
		Type:      "baseline",
		Content:   "Test content",
		CreatedAt: time.Now(),
	}

	id, _ := a.AddEntry(entry)

	// Invalid embedding dimension
	embedding := make([]float32, 100)
	err := a.SetEmbedding(id, embedding)
	if err == nil {
		t.Error("expected error for invalid embedding dimension")
	}
}

func TestArenaSimilaritySearch(t *testing.T) {
	a := NewArena(1, 100, "Test Session", "exploration", "Testing")

	// Add entries with embeddings
	for i := 0; i < 5; i++ {
		entry := &Entry{
			Type:      "baseline",
			Content:   "Test content " + string(rune('A'+i)),
			CreatedAt: time.Now(),
		}
		id, _ := a.AddEntry(entry)

		// Create embedding - make them different
		embedding := make([]float32, EmbeddingDim)
		for j := range embedding {
			embedding[j] = float32(i+j) / float32(EmbeddingDim)
		}
		_ = a.SetEmbedding(id, embedding)
	}

	// Query with similar embedding
	query := make([]float32, EmbeddingDim)
	for i := range query {
		query[i] = float32(i) / float32(EmbeddingDim)
	}

	results := a.SimilaritySearch(query, 3, 0.0)
	if len(results) != 3 {
		t.Errorf("expected 3 results, got %d", len(results))
	}

	// Results should be sorted by similarity
	for i := 1; i < len(results); i++ {
		if results[i].Similarity > results[i-1].Similarity {
			t.Error("results not sorted by similarity descending")
		}
	}
}

func TestArenaGetCWFCache(t *testing.T) {
	a := NewArena(1, 100, "Test Session", "exploration", "Testing CWF cache")

	entry := &Entry{
		Type:      "baseline",
		Content:   "This is my baseline",
		CreatedAt: time.Now(),
	}
	_, _ = a.AddEntry(entry)

	cwf := a.GetCWFCache()
	if cwf == "" {
		t.Error("expected non-empty CWF cache")
	}

	// Should contain session info
	if len(cwf) < 20 {
		t.Error("CWF cache too short")
	}
}

func TestArenaMaxEntries(t *testing.T) {
	a := NewArena(1, 100, "Test Session", "exploration", "Testing")

	// Fill arena to maximum
	for i := 0; i < MaxEntries; i++ {
		entry := &Entry{
			Type:      "baseline",
			Content:   "Entry content",
			CreatedAt: time.Now(),
		}
		_, err := a.AddEntry(entry)
		if err != nil {
			t.Fatalf("failed to add entry %d: %v", i, err)
		}
	}

	// Next entry should fail
	entry := &Entry{
		Type:      "baseline",
		Content:   "One more entry",
		CreatedAt: time.Now(),
	}
	_, err := a.AddEntry(entry)
	if err == nil {
		t.Error("expected error when arena is full")
	}
}

func TestArenaEpoch(t *testing.T) {
	a := NewArena(1, 100, "Test Session", "exploration", "Testing")

	initialEpoch := a.Epoch()

	entry := &Entry{
		Type:      "baseline",
		Content:   "Test content",
		CreatedAt: time.Now(),
	}
	_, _ = a.AddEntry(entry)

	newEpoch := a.Epoch()
	if newEpoch <= initialEpoch {
		t.Error("expected epoch to increment after adding entry")
	}
}
