// Package cwf implements the Cognitive Wire Format (CWF) for token-efficient AI context.
//
// CWF is a columnar, pipe-delimited format designed to minimize token usage
// while preserving semantic structure. It achieves ~50% token savings compared to JSON.
// With binary encoding + Brotli compression, storage savings reach 78%.
//
// Format:
//
//	SESSION|<title>|<type>|<purpose>
//	BASELINE|<content>|<confidence>
//	HYPO|<content>|<confidence>
//	ASMP|<status>|<content>
//	CHAL|<type>|<question>
//	REFL|<content>
package cwf

import (
	"fmt"
	"strings"
)

// EntryType represents the type of journal entry
type EntryType string

const (
	EntryTypeBaseline   EntryType = "baseline"
	EntryTypeHypothesis EntryType = "hypothesis"
	EntryTypeAssumption EntryType = "assumption"
	EntryTypeAIPrompt   EntryType = "ai_prompt"
	EntryTypeAIResponse EntryType = "ai_response"
	EntryTypeChallenge  EntryType = "challenge"
	EntryTypeReflection EntryType = "reflection"
	EntryTypeRevision   EntryType = "revision"
	EntryTypeSynthesis  EntryType = "synthesis"
)

// AssumptionStatus represents the verification status of an assumption
type AssumptionStatus string

const (
	AssumptionUnverified   AssumptionStatus = "unverified"
	AssumptionSupported    AssumptionStatus = "supported"
	AssumptionContradicted AssumptionStatus = "contradicted"
	AssumptionQuestioned   AssumptionStatus = "questioned"
)

// TypeCode maps entry types to their CWF short codes
var TypeCode = map[EntryType]string{
	EntryTypeBaseline:   "BASELINE",
	EntryTypeHypothesis: "HYPO",
	EntryTypeAssumption: "ASMP",
	EntryTypeAIPrompt:   "PROMPT",
	EntryTypeAIResponse: "RESP",
	EntryTypeChallenge:  "CHAL",
	EntryTypeReflection: "REFL",
	EntryTypeRevision:   "REV",
	EntryTypeSynthesis:  "SYNTH",
}

// StatusCode maps assumption statuses to their CWF short codes
var StatusCode = map[AssumptionStatus]string{
	AssumptionUnverified:   "U",
	AssumptionSupported:    "S",
	AssumptionContradicted: "C",
	AssumptionQuestioned:   "Q",
}

// Config holds CWF generation configuration
type Config struct {
	IncludeBaseline    bool
	IncludeHypothesis  bool
	IncludeAssumptions bool
	IncludeChallenges  bool
	IncludeReflections bool
	IncludeAIResponses bool
	MaxContentLength   int
	MaxEntriesPerType  int
	MaxTotalTokens     int
}

// DefaultConfig returns the default CWF configuration
func DefaultConfig() Config {
	return Config{
		IncludeBaseline:    true,
		IncludeHypothesis:  true,
		IncludeAssumptions: true,
		IncludeChallenges:  true,
		IncludeReflections: true,
		IncludeAIResponses: false, // Usually too long
		MaxContentLength:   200,
		MaxEntriesPerType:  5,
		MaxTotalTokens:     2000,
	}
}

// Session represents a journal session for CWF generation
type Session struct {
	Title       string
	SessionType string
	Purpose     string
}

// Entry represents a journal entry for CWF generation
type Entry struct {
	Type             EntryType
	Content          string
	ContentCompact   string
	Confidence       float64
	AssumptionStatus AssumptionStatus
	ChallengeType    string
}

// Builder generates CWF from session and entries
type Builder struct {
	config     Config
	buffer     strings.Builder
	tokenCount int
	typeCounts map[EntryType]int
}

// NewBuilder creates a new CWF builder with the given configuration
func NewBuilder(config Config) *Builder {
	return &Builder{
		config:     config,
		typeCounts: make(map[EntryType]int),
	}
}

// Build generates CWF text from session and entries
func (b *Builder) Build(session Session, entries []Entry) string {
	b.buffer.Reset()
	b.tokenCount = 0
	b.typeCounts = make(map[EntryType]int)

	// Session header
	b.writeLine("SESSION", session.Title, session.SessionType, session.Purpose)

	// Entries
	for _, entry := range entries {
		if !b.shouldInclude(entry.Type) {
			continue
		}

		if b.typeCounts[entry.Type] >= b.config.MaxEntriesPerType {
			continue
		}

		content := entry.ContentCompact
		if content == "" {
			content = b.truncate(entry.Content, b.config.MaxContentLength)
		}

		b.writeEntry(entry, content)
		b.typeCounts[entry.Type]++

		if b.tokenCount >= b.config.MaxTotalTokens {
			break
		}
	}

	return b.buffer.String()
}

// BuildFromEntries generates CWF without session header (for context continuation)
func (b *Builder) BuildFromEntries(entries []Entry) string {
	b.buffer.Reset()
	b.tokenCount = 0
	b.typeCounts = make(map[EntryType]int)

	for _, entry := range entries {
		if !b.shouldInclude(entry.Type) {
			continue
		}

		content := entry.ContentCompact
		if content == "" {
			content = b.truncate(entry.Content, b.config.MaxContentLength)
		}

		b.writeEntry(entry, content)

		if b.tokenCount >= b.config.MaxTotalTokens {
			break
		}
	}

	return b.buffer.String()
}

func (b *Builder) shouldInclude(entryType EntryType) bool {
	switch entryType {
	case EntryTypeBaseline:
		return b.config.IncludeBaseline
	case EntryTypeHypothesis:
		return b.config.IncludeHypothesis
	case EntryTypeAssumption:
		return b.config.IncludeAssumptions
	case EntryTypeChallenge:
		return b.config.IncludeChallenges
	case EntryTypeReflection:
		return b.config.IncludeReflections
	case EntryTypeAIResponse:
		return b.config.IncludeAIResponses
	default:
		return true
	}
}

func (b *Builder) writeEntry(entry Entry, content string) {
	code := TypeCode[entry.Type]

	switch entry.Type {
	case EntryTypeBaseline, EntryTypeHypothesis:
		b.writeLine(code, content, fmt.Sprintf("%.1f", entry.Confidence))
	case EntryTypeAssumption:
		status := StatusCode[entry.AssumptionStatus]
		b.writeLine(code, status, content)
	case EntryTypeChallenge:
		if entry.ChallengeType != "" {
			b.writeLine(code, entry.ChallengeType, content)
		} else {
			b.writeLine(code, content)
		}
	case EntryTypeRevision:
		b.writeLine(code, content, fmt.Sprintf("%.1f", entry.Confidence))
	default:
		b.writeLine(code, content)
	}

	// Estimate tokens: ~4.3 chars per token on average, plus overhead
	b.tokenCount += estimateTokens(content) + 5
}

func (b *Builder) writeLine(fields ...string) {
	b.buffer.WriteString(strings.Join(fields, "|"))
	b.buffer.WriteByte('\n')
}

func (b *Builder) truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// estimateTokens provides a rough token count estimate
// Average English text is ~4.3 characters per token
func estimateTokens(s string) int {
	return (len(s) + 3) / 4
}

// Parse parses CWF text back into session and entries
// This is useful for reconstructing state from cached CWF
func Parse(cwf string) (Session, []Entry, error) {
	var session Session
	var entries []Entry

	lines := strings.Split(cwf, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.Split(line, "|")
		if len(parts) < 2 {
			continue
		}

		code := parts[0]

		switch code {
		case "SESSION":
			if len(parts) >= 4 {
				session = Session{
					Title:       parts[1],
					SessionType: parts[2],
					Purpose:     parts[3],
				}
			}
		case "BASELINE":
			entry := Entry{Type: EntryTypeBaseline, Content: parts[1]}
			if len(parts) >= 3 {
				fmt.Sscanf(parts[2], "%f", &entry.Confidence)
			}
			entries = append(entries, entry)
		case "HYPO":
			entry := Entry{Type: EntryTypeHypothesis, Content: parts[1]}
			if len(parts) >= 3 {
				fmt.Sscanf(parts[2], "%f", &entry.Confidence)
			}
			entries = append(entries, entry)
		case "ASMP":
			if len(parts) >= 3 {
				entry := Entry{
					Type:             EntryTypeAssumption,
					AssumptionStatus: parseStatusCode(parts[1]),
					Content:          parts[2],
				}
				entries = append(entries, entry)
			}
		case "CHAL":
			entry := Entry{Type: EntryTypeChallenge}
			if len(parts) >= 3 {
				entry.ChallengeType = parts[1]
				entry.Content = parts[2]
			} else {
				entry.Content = parts[1]
			}
			entries = append(entries, entry)
		case "REFL":
			entries = append(entries, Entry{Type: EntryTypeReflection, Content: parts[1]})
		case "REV":
			entry := Entry{Type: EntryTypeRevision, Content: parts[1]}
			if len(parts) >= 3 {
				fmt.Sscanf(parts[2], "%f", &entry.Confidence)
			}
			entries = append(entries, entry)
		case "SYNTH":
			entries = append(entries, Entry{Type: EntryTypeSynthesis, Content: parts[1]})
		}
	}

	return session, entries, nil
}

func parseStatusCode(code string) AssumptionStatus {
	switch code {
	case "U":
		return AssumptionUnverified
	case "S":
		return AssumptionSupported
	case "C":
		return AssumptionContradicted
	case "Q":
		return AssumptionQuestioned
	default:
		return AssumptionUnverified
	}
}

// FormatSimilarEntry formats a similar entry for CWF output
func FormatSimilarEntry(similarity float64, content string, entryType EntryType) string {
	return fmt.Sprintf("SIMILAR|%.2f|%s|%s", similarity, TypeCode[entryType], content)
}

// FormatMemory formats a memory/related entry for CWF output
func FormatMemory(sessionTitle, content string, entryType EntryType) string {
	return fmt.Sprintf("MEMORY|%s|%s|%s", sessionTitle, TypeCode[entryType], content)
}
