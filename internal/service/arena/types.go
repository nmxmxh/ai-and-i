package arena

import "time"

// Entry represents a journal entry in the arena
type Entry struct {
	ID               int64
	Type             string
	Content          string
	ContentCompact   string
	AssumptionStatus string
	Confidence       float64
	ImportanceScore  float64
	ParentEntryID    *int64
	ChallengeType    string
	CreatedAt        time.Time
}

// SimilarEntry represents an entry with similarity score
type SimilarEntry struct {
	Entry      *Entry
	Similarity float64
}

// ArenaStats holds arena statistics
type ArenaStats struct {
	SessionID      int64
	UserID         int64
	EntryCount     int
	EmbeddingCount int
	ContentBytes   int
	CWFCacheBytes  int
	Epoch          int64
}
