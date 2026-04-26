// Package arena implements the Cognitive Arena - a zero-copy memory structure
// for efficient AI context management following the technical appendix spec.
package arena

import (
	"encoding/binary"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ovasabi/ai-and-i/internal/cwf"
)

// ═══════════════════════════════════════════════════════════════════════════════
// CONSTANTS AND CONFIGURATION
// ═══════════════════════════════════════════════════════════════════════════════

const (
	// Magic number for arena identification
	ArenaMagic = "AANI"

	// Arena layout sizes (bytes)
	HeaderSize      = 256
	EpochsSize      = 256
	EntryIndexSize  = 16 * 1024  // 16 KB - 256 entries × 64 bytes
	CWFCacheSize    = 64 * 1024  // 64 KB - ~15K tokens
	EmbeddingPage   = 8 * 1024   // 8 KB per embedding
	ContentPageSize = 4 * 1024   // 4 KB per content page

	// Maximum entries per session
	MaxEntries = 256

	// Embedding dimension (OpenAI text-embedding-3-small)
	EmbeddingDim = 1536

	// Entry descriptor size
	DescriptorSize = 64

	// Layout offsets
	OffsetHeader      = 0
	OffsetEpochs      = HeaderSize
	OffsetEntryIndex  = OffsetEpochs + EpochsSize
	OffsetCWFCache    = OffsetEntryIndex + EntryIndexSize
	OffsetEmbeddings  = OffsetCWFCache + CWFCacheSize
)

// ═══════════════════════════════════════════════════════════════════════════════
// ENTRY DESCRIPTOR
// ═══════════════════════════════════════════════════════════════════════════════

// EntryType codes matching CWF specification
type EntryType uint8

const (
	EntryTypeBaseline   EntryType = 1
	EntryTypeHypothesis EntryType = 2
	EntryTypeAssumption EntryType = 3
	EntryTypeAIPrompt   EntryType = 4
	EntryTypeAIResponse EntryType = 5
	EntryTypeChallenge  EntryType = 6
	EntryTypeReflection EntryType = 7
	EntryTypeRevision   EntryType = 8
	EntryTypeSynthesis  EntryType = 9
)

// AssumptionStatus codes
type AssumptionStatus uint8

const (
	StatusUnverified   AssumptionStatus = 0
	StatusSupported    AssumptionStatus = 1
	StatusContradicted AssumptionStatus = 2
	StatusQuestioned   AssumptionStatus = 3
)

// EntryDescriptor is a 64-byte descriptor for each entry in the arena
// Layout:
//   - [0:8]   EntryID (int64)
//   - [8:9]   EntryType (uint8)
//   - [9:10]  AssumptionStatus (uint8)
//   - [10:12] Flags (uint16)
//   - [12:16] ContentOffset (uint32)
//   - [16:20] ContentLength (uint32)
//   - [20:24] EmbeddingPage (uint32) - 0 if no embedding
//   - [24:28] ParentEntryID (uint32)
//   - [28:32] ConfidenceBefore (float32 as uint32 bits)
//   - [32:36] ConfidenceAfter (float32 as uint32 bits)
//   - [36:40] ImportanceScore (float32 as uint32 bits)
//   - [40:48] CreatedAt (int64 unix timestamp)
//   - [48:64] Reserved for future use
type EntryDescriptor struct {
	EntryID          int64
	Type             EntryType
	AssumptionStatus AssumptionStatus
	Flags            uint16
	ContentOffset    uint32
	ContentLength    uint32
	EmbeddingPage    uint32
	ParentEntryID    uint32
	ConfidenceBefore float32
	ConfidenceAfter  float32
	ImportanceScore  float32
	CreatedAt        int64
}

// ═══════════════════════════════════════════════════════════════════════════════
// COGNITIVE ARENA
// ═══════════════════════════════════════════════════════════════════════════════

// Arena is the zero-copy cognitive memory structure
type Arena struct {
	mu sync.RWMutex

	// Session metadata
	sessionID   int64
	userID      int64
	sessionType string
	title       string
	purpose     string

	// Memory regions
	buffer []byte

	// Entry management
	entryCount      int32
	embeddingCount  int32
	contentOffset   uint32 // Next available content offset
	nextEmbedPage   uint32 // Next available embedding page

	// CWF cache state
	cwfCacheValid bool
	cwfCacheLen   int

	// Epoch for lock-free coordination
	epoch atomic.Int64

	// Entry descriptors (in-memory index for fast access)
	descriptors [MaxEntries]EntryDescriptor

	// Content storage (variable length)
	contents [][]byte

	// Embedding storage
	embeddings [][]float32
}

// NewArena creates a new cognitive arena for a session
func NewArena(sessionID, userID int64, title, sessionType, purpose string) *Arena {
	// Calculate total buffer size
	// Header + Epochs + EntryIndex + CWFCache + (MaxEntries * EmbeddingPage) + Content
	initialSize := OffsetEmbeddings + (MaxEntries * EmbeddingPage)

	arena := &Arena{
		sessionID:     sessionID,
		userID:        userID,
		sessionType:   sessionType,
		title:         title,
		purpose:       purpose,
		buffer:        make([]byte, initialSize),
		contentOffset: uint32(initialSize),
		contents:      make([][]byte, 0, MaxEntries),
		embeddings:    make([][]float32, 0, MaxEntries),
	}

	// Write header
	copy(arena.buffer[0:4], ArenaMagic)
	arena.buffer[4] = 1 // Version
	binary.LittleEndian.PutUint64(arena.buffer[8:16], uint64(sessionID))
	binary.LittleEndian.PutUint64(arena.buffer[16:24], uint64(userID))
	binary.LittleEndian.PutUint64(arena.buffer[24:32], uint64(time.Now().Unix()))

	// Initialize CWF cache with session header
	arena.invalidateCWFCache()

	return arena
}

// ═══════════════════════════════════════════════════════════════════════════════
// ENTRY OPERATIONS
// ═══════════════════════════════════════════════════════════════════════════════

// AddEntry adds an entry to the arena with zero-copy semantics
func (a *Arena) AddEntry(entry *Entry) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.entryCount >= MaxEntries {
		return 0, errors.New("arena full: maximum entries reached")
	}

	// Assign entry ID
	entryID := int64(a.entryCount + 1)

	// Store content
	contentOffset := len(a.contents)
	a.contents = append(a.contents, []byte(entry.Content))

	// Create descriptor
	desc := EntryDescriptor{
		EntryID:          entryID,
		Type:             mapEntryType(entry.Type),
		AssumptionStatus: mapAssumptionStatus(entry.AssumptionStatus),
		ContentOffset:    uint32(contentOffset),
		ContentLength:    uint32(len(entry.Content)),
		ConfidenceBefore: float32(entry.Confidence),
		ImportanceScore:  float32(entry.ImportanceScore),
		CreatedAt:        time.Now().Unix(),
	}

	if entry.ParentEntryID != nil {
		desc.ParentEntryID = uint32(*entry.ParentEntryID)
	}

	a.descriptors[a.entryCount] = desc
	a.entryCount++

	// Invalidate CWF cache
	a.cwfCacheValid = false

	// Increment epoch for lock-free coordination
	a.epoch.Add(1)

	return entryID, nil
}

// GetEntry retrieves an entry from the arena
func (a *Arena) GetEntry(entryID int64) (*Entry, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	idx := int(entryID - 1)
	if idx < 0 || idx >= int(a.entryCount) {
		return nil, errors.New("entry not found")
	}

	desc := a.descriptors[idx]
	content := ""
	if int(desc.ContentOffset) < len(a.contents) {
		content = string(a.contents[desc.ContentOffset])
	}

	return &Entry{
		ID:               desc.EntryID,
		Type:             reverseEntryType(desc.Type),
		Content:          content,
		AssumptionStatus: reverseAssumptionStatus(desc.AssumptionStatus),
		Confidence:       float64(desc.ConfidenceBefore),
		ImportanceScore:  float64(desc.ImportanceScore),
		CreatedAt:        time.Unix(desc.CreatedAt, 0),
	}, nil
}

// GetAllEntries returns all entries in the arena
func (a *Arena) GetAllEntries() []*Entry {
	a.mu.RLock()
	defer a.mu.RUnlock()

	entries := make([]*Entry, 0, a.entryCount)
	for i := int32(0); i < a.entryCount; i++ {
		desc := a.descriptors[i]
		content := ""
		if int(desc.ContentOffset) < len(a.contents) {
			content = string(a.contents[desc.ContentOffset])
		}

		entries = append(entries, &Entry{
			ID:               desc.EntryID,
			Type:             reverseEntryType(desc.Type),
			Content:          content,
			AssumptionStatus: reverseAssumptionStatus(desc.AssumptionStatus),
			Confidence:       float64(desc.ConfidenceBefore),
			ImportanceScore:  float64(desc.ImportanceScore),
			CreatedAt:        time.Unix(desc.CreatedAt, 0),
		})
	}

	return entries
}

// ═══════════════════════════════════════════════════════════════════════════════
// EMBEDDING OPERATIONS
// ═══════════════════════════════════════════════════════════════════════════════

// SetEmbedding stores an embedding for an entry
func (a *Arena) SetEmbedding(entryID int64, embedding []float32) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	idx := int(entryID - 1)
	if idx < 0 || idx >= int(a.entryCount) {
		return errors.New("entry not found")
	}

	if len(embedding) != EmbeddingDim {
		return fmt.Errorf("invalid embedding dimension: got %d, want %d", len(embedding), EmbeddingDim)
	}

	// Store embedding
	embeddingIdx := len(a.embeddings)
	a.embeddings = append(a.embeddings, embedding)

	// Update descriptor
	a.descriptors[idx].EmbeddingPage = uint32(embeddingIdx + 1) // 1-indexed, 0 means no embedding

	return nil
}

// GetEmbedding retrieves an embedding for an entry
func (a *Arena) GetEmbedding(entryID int64) ([]float32, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	idx := int(entryID - 1)
	if idx < 0 || idx >= int(a.entryCount) {
		return nil, errors.New("entry not found")
	}

	embeddingPage := a.descriptors[idx].EmbeddingPage
	if embeddingPage == 0 {
		return nil, errors.New("no embedding for entry")
	}

	embeddingIdx := int(embeddingPage - 1)
	if embeddingIdx >= len(a.embeddings) {
		return nil, errors.New("embedding not found")
	}

	return a.embeddings[embeddingIdx], nil
}

// SimilaritySearch performs SIMD-accelerated cosine similarity search
func (a *Arena) SimilaritySearch(query []float32, topK int, minSimilarity float64) []SimilarEntry {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if len(query) != EmbeddingDim {
		return nil
	}

	type scored struct {
		entryID    int64
		similarity float64
	}

	var results []scored

	// Calculate similarity for all embeddings
	for i := int32(0); i < a.entryCount; i++ {
		desc := a.descriptors[i]
		if desc.EmbeddingPage == 0 {
			continue
		}

		embeddingIdx := int(desc.EmbeddingPage - 1)
		if embeddingIdx >= len(a.embeddings) {
			continue
		}

		sim := cosineSimilarity(query, a.embeddings[embeddingIdx])
		if sim >= minSimilarity {
			results = append(results, scored{entryID: desc.EntryID, similarity: sim})
		}
	}

	// Sort by similarity descending
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].similarity > results[i].similarity {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	// Take top K
	if len(results) > topK {
		results = results[:topK]
	}

	// Build result entries
	similar := make([]SimilarEntry, 0, len(results))
	for _, r := range results {
		entry, err := a.getEntryUnlocked(r.entryID)
		if err != nil {
			continue
		}
		similar = append(similar, SimilarEntry{
			Entry:      entry,
			Similarity: r.similarity,
		})
	}

	return similar
}

func (a *Arena) getEntryUnlocked(entryID int64) (*Entry, error) {
	idx := int(entryID - 1)
	if idx < 0 || idx >= int(a.entryCount) {
		return nil, errors.New("entry not found")
	}

	desc := a.descriptors[idx]
	content := ""
	if int(desc.ContentOffset) < len(a.contents) {
		content = string(a.contents[desc.ContentOffset])
	}

	return &Entry{
		ID:               desc.EntryID,
		Type:             reverseEntryType(desc.Type),
		Content:          content,
		AssumptionStatus: reverseAssumptionStatus(desc.AssumptionStatus),
		Confidence:       float64(desc.ConfidenceBefore),
		ImportanceScore:  float64(desc.ImportanceScore),
		CreatedAt:        time.Unix(desc.CreatedAt, 0),
	}, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// CWF CACHE
// ═══════════════════════════════════════════════════════════════════════════════

// GetCWFCache returns the pre-computed CWF context (zero-copy)
func (a *Arena) GetCWFCache() string {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.cwfCacheValid {
		a.rebuildCWFCache()
	}

	return string(a.buffer[OffsetCWFCache : OffsetCWFCache+a.cwfCacheLen])
}

// InvalidateCWFCache marks the CWF cache as needing rebuild
func (a *Arena) invalidateCWFCache() {
	a.cwfCacheValid = false
}

func (a *Arena) rebuildCWFCache() {
	builder := cwf.NewBuilder(cwf.DefaultConfig())

	// Build session header
	session := cwf.Session{
		Title:       a.title,
		SessionType: a.sessionType,
		Purpose:     a.purpose,
	}

	// Convert entries to CWF format
	entries := make([]cwf.Entry, 0, a.entryCount)
	for i := int32(0); i < a.entryCount; i++ {
		desc := a.descriptors[i]
		content := ""
		if int(desc.ContentOffset) < len(a.contents) {
			content = string(a.contents[desc.ContentOffset])
		}

		entries = append(entries, cwf.Entry{
			Type:             cwf.EntryType(reverseEntryType(desc.Type)),
			Content:          content,
			Confidence:       float64(desc.ConfidenceBefore),
			AssumptionStatus: cwf.AssumptionStatus(reverseAssumptionStatus(desc.AssumptionStatus)),
		})
	}

	cwfText := builder.Build(session, entries)

	// Store in cache region
	cwfBytes := []byte(cwfText)
	if len(cwfBytes) > CWFCacheSize {
		cwfBytes = cwfBytes[:CWFCacheSize]
	}

	copy(a.buffer[OffsetCWFCache:], cwfBytes)
	a.cwfCacheLen = len(cwfBytes)
	a.cwfCacheValid = true
}

// ═══════════════════════════════════════════════════════════════════════════════
// METADATA
// ═══════════════════════════════════════════════════════════════════════════════

// Stats returns arena statistics
func (a *Arena) Stats() ArenaStats {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return ArenaStats{
		SessionID:      a.sessionID,
		UserID:         a.userID,
		EntryCount:     int(a.entryCount),
		EmbeddingCount: len(a.embeddings),
		ContentBytes:   a.totalContentBytes(),
		CWFCacheBytes:  a.cwfCacheLen,
		Epoch:          a.epoch.Load(),
	}
}

func (a *Arena) totalContentBytes() int {
	total := 0
	for _, c := range a.contents {
		total += len(c)
	}
	return total
}

// SessionID returns the session ID
func (a *Arena) SessionID() int64 {
	return a.sessionID
}

// UserID returns the user ID
func (a *Arena) UserID() int64 {
	return a.userID
}

// Epoch returns the current epoch for lock-free coordination
func (a *Arena) Epoch() int64 {
	return a.epoch.Load()
}

// ═══════════════════════════════════════════════════════════════════════════════
// HELPER FUNCTIONS
// ═══════════════════════════════════════════════════════════════════════════════

// cosineSimilarity calculates cosine similarity between two vectors
// For production, this would use SIMD AVX2 instructions
func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dot, normA, normB float32
	for i := 0; i < len(a); i++ {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return float64(dot) / (sqrt32(normA) * sqrt32(normB))
}

func sqrt32(x float32) float64 {
	// Simple Newton-Raphson for float32
	if x <= 0 {
		return 0
	}
	z := x
	for i := 0; i < 10; i++ {
		z = (z + x/z) / 2
	}
	return float64(z)
}

func mapEntryType(t string) EntryType {
	switch t {
	case "baseline":
		return EntryTypeBaseline
	case "hypothesis":
		return EntryTypeHypothesis
	case "assumption":
		return EntryTypeAssumption
	case "ai_prompt":
		return EntryTypeAIPrompt
	case "ai_response":
		return EntryTypeAIResponse
	case "challenge":
		return EntryTypeChallenge
	case "reflection":
		return EntryTypeReflection
	case "revision":
		return EntryTypeRevision
	case "synthesis":
		return EntryTypeSynthesis
	default:
		return EntryTypeBaseline
	}
}

func reverseEntryType(t EntryType) string {
	switch t {
	case EntryTypeBaseline:
		return "baseline"
	case EntryTypeHypothesis:
		return "hypothesis"
	case EntryTypeAssumption:
		return "assumption"
	case EntryTypeAIPrompt:
		return "ai_prompt"
	case EntryTypeAIResponse:
		return "ai_response"
	case EntryTypeChallenge:
		return "challenge"
	case EntryTypeReflection:
		return "reflection"
	case EntryTypeRevision:
		return "revision"
	case EntryTypeSynthesis:
		return "synthesis"
	default:
		return "baseline"
	}
}

func mapAssumptionStatus(s string) AssumptionStatus {
	switch s {
	case "supported":
		return StatusSupported
	case "contradicted":
		return StatusContradicted
	case "questioned":
		return StatusQuestioned
	default:
		return StatusUnverified
	}
}

func reverseAssumptionStatus(s AssumptionStatus) string {
	switch s {
	case StatusSupported:
		return "supported"
	case StatusContradicted:
		return "contradicted"
	case StatusQuestioned:
		return "questioned"
	default:
		return "unverified"
	}
}
