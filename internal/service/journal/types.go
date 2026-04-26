package journal

import (
	"time"

	"github.com/google/uuid"
	"github.com/ovasabi/ai-and-i/internal/cwf"
)

// ═══════════════════════════════════════════════════════════════════════════════
// REQUEST TYPES
// ═══════════════════════════════════════════════════════════════════════════════

// CreateSessionRequest represents a request to create a new session
type CreateSessionRequest struct {
	Title       string `json:"title"`
	Purpose     string `json:"purpose"`
	SessionType string `json:"session_type"`
}

// CreateEntryRequest represents a request to create a new entry
type CreateEntryRequest struct {
	SessionID        uuid.UUID `json:"session_id"`
	EntryType        string    `json:"entry_type"`
	Content          string    `json:"content"`
	Confidence       *float64  `json:"confidence,omitempty"`
	ParentEntryID    *int64    `json:"parent_entry_id,omitempty"`
	AssumptionStatus *string   `json:"assumption_status,omitempty"`
	ChallengeType    *string   `json:"challenge_type,omitempty"`
}

// UpdateAssumptionRequest represents a request to update an assumption's status
type UpdateAssumptionRequest struct {
	Status   string  `json:"status"`
	Evidence *string `json:"evidence,omitempty"`
}

// SearchSimilarRequest represents a semantic search request
type SearchSimilarRequest struct {
	Query           string   `json:"query"`
	TopK            int      `json:"top_k"`
	MinSimilarity   float64  `json:"min_similarity"`
	EntryTypeFilter []string `json:"entry_type_filter,omitempty"`
}

// ═══════════════════════════════════════════════════════════════════════════════
// RESPONSE TYPES
// ═══════════════════════════════════════════════════════════════════════════════

// Session represents a journal session
type Session struct {
	ID               int64      `json:"id"`
	PublicID         uuid.UUID  `json:"public_id"`
	UserID           int64      `json:"user_id"`
	Title            string     `json:"title"`
	Purpose          string     `json:"purpose"`
	SessionType      string     `json:"session_type"`
	Status           string     `json:"status"`
	BaselineCaptured bool       `json:"baseline_captured"`
	ChallengeCount   int        `json:"challenge_count"`
	ReflectionCount  int        `json:"reflection_count"`
	AcceptanceRate   *float64   `json:"acceptance_rate,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	ClosedAt         *time.Time `json:"closed_at,omitempty"`
}

// Entry represents a journal entry
type Entry struct {
	ID                    int64      `json:"id"`
	PublicID              uuid.UUID  `json:"public_id"`
	SessionID             int64      `json:"session_id"`
	UserID                int64      `json:"user_id"`
	EntryType             string     `json:"entry_type"`
	Content               string     `json:"content"`
	ContentCompact        *string    `json:"content_compact,omitempty"`
	ParentEntryID         *int64     `json:"parent_entry_id,omitempty"`
	ReferencesEntryIDs    []int64    `json:"references_entry_ids,omitempty"`
	AssumptionStatus      *string    `json:"assumption_status,omitempty"`
	ImportanceScore       float64    `json:"importance_score"`
	WasChallenged         bool       `json:"was_challenged"`
	WasRevised            bool       `json:"was_revised"`
	ConfidenceBefore      *float64   `json:"confidence_before,omitempty"`
	ConfidenceAfter       *float64   `json:"confidence_after,omitempty"`
	ModelID               *string    `json:"model_id,omitempty"`
	PromptTokens          *int       `json:"prompt_tokens,omitempty"`
	CompletionTokens      *int       `json:"completion_tokens,omitempty"`
	ChallengeType         *string    `json:"challenge_type,omitempty"`
	ChallengeAnswered     *bool      `json:"challenge_answered,omitempty"`
	SupportingEvidence    []string   `json:"supporting_evidence,omitempty"`
	ContradictingEvidence []string   `json:"contradicting_evidence,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
}

// SimilarEntry represents a semantically similar entry from search
type SimilarEntry struct {
	EntryID      int64     `json:"entry_id"`
	PublicID     uuid.UUID `json:"public_id"`
	Similarity   float64   `json:"similarity"`
	Content      string    `json:"content"`
	EntryType    string    `json:"entry_type"`
	SessionTitle string    `json:"session_title,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// SessionContext represents the context for AI consumption
type SessionContext struct {
	Session      Session `json:"session"`
	CWF          string  `json:"cwf"`
	TokenCount   int     `json:"token_count"`
	EntryCount   int     `json:"entry_count"`
	SimilarPast  []SimilarEntry `json:"similar_past,omitempty"`
}

// ═══════════════════════════════════════════════════════════════════════════════
// CONVERSION HELPERS
// ═══════════════════════════════════════════════════════════════════════════════

// ToCWF converts a session to CWF format
func (s *Session) ToCWF() cwf.Session {
	return cwf.Session{
		Title:       s.Title,
		SessionType: s.SessionType,
		Purpose:     s.Purpose,
	}
}

// ToCWFEntry converts an entry to CWF entry format
func (e *Entry) ToCWFEntry() cwf.Entry {
	entry := cwf.Entry{
		Type:    cwf.EntryType(e.EntryType),
		Content: e.Content,
	}

	if e.ContentCompact != nil {
		entry.ContentCompact = *e.ContentCompact
	}

	if e.ConfidenceBefore != nil {
		entry.Confidence = *e.ConfidenceBefore
	}

	if e.AssumptionStatus != nil {
		entry.AssumptionStatus = cwf.AssumptionStatus(*e.AssumptionStatus)
	}

	if e.ChallengeType != nil {
		entry.ChallengeType = *e.ChallengeType
	}

	return entry
}

// ═══════════════════════════════════════════════════════════════════════════════
// VALIDATION
// ═══════════════════════════════════════════════════════════════════════════════

// ValidSessionTypes are the allowed session types
var ValidSessionTypes = map[string]bool{
	"exploration": true,
	"analysis":    true,
	"creation":    true,
	"review":      true,
	"learning":    true,
}

// ValidEntryTypes are the allowed entry types
var ValidEntryTypes = map[string]bool{
	"baseline":    true,
	"hypothesis":  true,
	"assumption":  true,
	"ai_prompt":   true,
	"ai_response": true,
	"challenge":   true,
	"reflection":  true,
	"revision":    true,
	"synthesis":   true,
}

// ValidAssumptionStatuses are the allowed assumption statuses
var ValidAssumptionStatuses = map[string]bool{
	"unverified":   true,
	"supported":    true,
	"contradicted": true,
	"questioned":   true,
}

// ValidChallengeTypes are the allowed challenge types
var ValidChallengeTypes = map[string]bool{
	"devils_advocate":     true,
	"blind_spot_explorer": true,
	"feynman_tutor":       true,
	"logic_auditor":       true,
}

// Validate validates a CreateSessionRequest
func (r *CreateSessionRequest) Validate() error {
	if r.Title == "" {
		return ErrMissingTitle
	}
	if r.SessionType != "" && !ValidSessionTypes[r.SessionType] {
		return ErrInvalidSessionType
	}
	return nil
}

// Validate validates a CreateEntryRequest
func (r *CreateEntryRequest) Validate() error {
	if r.SessionID == uuid.Nil {
		return ErrMissingSessionID
	}
	if r.Content == "" {
		return ErrMissingContent
	}
	if !ValidEntryTypes[r.EntryType] {
		return ErrInvalidEntryType
	}
	if r.AssumptionStatus != nil && !ValidAssumptionStatuses[*r.AssumptionStatus] {
		return ErrInvalidAssumptionStatus
	}
	if r.ChallengeType != nil && !ValidChallengeTypes[*r.ChallengeType] {
		return ErrInvalidChallengeType
	}
	return nil
}
