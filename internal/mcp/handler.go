// Package mcp implements the Model Context Protocol handler for AI tool integration
// This provides the interface for Claude to interact with the cognitive arena
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/ovasabi/ai-and-i/internal/service/arena"
	"github.com/ovasabi/ai-and-i/internal/service/embedding"
)

// ═══════════════════════════════════════════════════════════════════════════════
// MCP TOOL DEFINITIONS
// ═══════════════════════════════════════════════════════════════════════════════

// Tool names for MCP protocol
const (
	ToolSessionContext  = "aai.session.context"
	ToolEntryAdd        = "aai.entry.add"
	ToolEntrySearch     = "aai.entry.search_similar"
	ToolEntryGet        = "aai.entry.get"
	ToolChallengeCreate = "aai.challenge.create"
	ToolCSIGet          = "aai.csi.get"
)

// ToolDefinition describes an MCP tool
type ToolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

// ═══════════════════════════════════════════════════════════════════════════════
// HANDLER
// ═══════════════════════════════════════════════════════════════════════════════

// Handler processes MCP tool calls
type Handler struct {
	arenaManager     *arena.Manager
	embeddingService *embedding.Service
	logger           *slog.Logger
}

// NewHandler creates a new MCP handler
func NewHandler(
	arenaManager *arena.Manager,
	embeddingService *embedding.Service,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		arenaManager:     arenaManager,
		embeddingService: embeddingService,
		logger:           logger,
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// TOOL REGISTRY
// ═══════════════════════════════════════════════════════════════════════════════

// GetToolDefinitions returns all available MCP tools
func (h *Handler) GetToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        ToolSessionContext,
			Description: "Get the current session context in CWF (Cognitive Wire Format). Returns the full cognitive context including session info, entries, and relevant memory.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"session_id": map[string]interface{}{
						"type":        "integer",
						"description": "The session ID to get context for",
					},
				},
				"required": []string{"session_id"},
			},
		},
		{
			Name:        ToolEntryAdd,
			Description: "Add a new entry to the cognitive arena. Supports entry types: baseline, hypothesis, assumption, prompt, response, challenge, reflection, revision, synthesis.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"session_id": map[string]interface{}{
						"type":        "integer",
						"description": "The session ID to add the entry to",
					},
					"entry_type": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"baseline", "hypothesis", "assumption", "prompt", "response", "challenge", "reflection", "revision", "synthesis"},
						"description": "The type of cognitive entry",
					},
					"content": map[string]interface{}{
						"type":        "string",
						"description": "The content of the entry",
					},
					"confidence": map[string]interface{}{
						"type":        "number",
						"description": "Confidence level (0-1) for assumptions",
					},
					"parent_entry_id": map[string]interface{}{
						"type":        "integer",
						"description": "Optional parent entry ID for threaded entries",
					},
				},
				"required": []string{"session_id", "entry_type", "content"},
			},
		},
		{
			Name:        ToolEntrySearch,
			Description: "Search for semantically similar entries using embedding similarity. Uses SIMD-optimized cosine similarity.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"session_id": map[string]interface{}{
						"type":        "integer",
						"description": "The session ID to search within",
					},
					"query": map[string]interface{}{
						"type":        "string",
						"description": "The search query text",
					},
					"limit": map[string]interface{}{
						"type":        "integer",
						"description": "Maximum number of results (default 5)",
					},
					"min_similarity": map[string]interface{}{
						"type":        "number",
						"description": "Minimum similarity threshold (0-1, default 0.5)",
					},
				},
				"required": []string{"session_id", "query"},
			},
		},
		{
			Name:        ToolEntryGet,
			Description: "Get a specific entry by ID",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"session_id": map[string]interface{}{
						"type":        "integer",
						"description": "The session ID containing the entry",
					},
					"entry_id": map[string]interface{}{
						"type":        "integer",
						"description": "The entry ID to retrieve",
					},
				},
				"required": []string{"session_id", "entry_id"},
			},
		},
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// TOOL EXECUTION
// ═══════════════════════════════════════════════════════════════════════════════

// ToolCall represents a tool invocation
type ToolCall struct {
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

// ToolResult represents the result of a tool call
type ToolResult struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// Execute processes a tool call and returns the result
func (h *Handler) Execute(ctx context.Context, call *ToolCall) *ToolResult {
	h.logger.Debug("executing mcp tool",
		"tool", call.Name,
	)

	switch call.Name {
	case ToolSessionContext:
		return h.executeSessionContext(ctx, call.Input)
	case ToolEntryAdd:
		return h.executeEntryAdd(ctx, call.Input)
	case ToolEntrySearch:
		return h.executeEntrySearch(ctx, call.Input)
	case ToolEntryGet:
		return h.executeEntryGet(ctx, call.Input)
	default:
		return &ToolResult{
			Success: false,
			Error:   fmt.Sprintf("unknown tool: %s", call.Name),
		}
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// SESSION CONTEXT
// ═══════════════════════════════════════════════════════════════════════════════

type sessionContextInput struct {
	SessionID int64 `json:"session_id"`
}

type sessionContextOutput struct {
	CWF        string `json:"cwf"`
	EntryCount int    `json:"entry_count"`
	SessionID  int64  `json:"session_id"`
}

func (h *Handler) executeSessionContext(ctx context.Context, input json.RawMessage) *ToolResult {
	var params sessionContextInput
	if err := json.Unmarshal(input, &params); err != nil {
		return &ToolResult{Success: false, Error: "invalid input: " + err.Error()}
	}

	a := h.arenaManager.Get(params.SessionID)
	if a == nil {
		return &ToolResult{Success: false, Error: "session not found in arena"}
	}

	cwf := a.GetCWFCache()
	stats := a.Stats()

	output := sessionContextOutput{
		CWF:        cwf,
		EntryCount: stats.EntryCount,
		SessionID:  params.SessionID,
	}

	data, _ := json.Marshal(output)
	return &ToolResult{Success: true, Data: data}
}

// ═══════════════════════════════════════════════════════════════════════════════
// ENTRY ADD
// ═══════════════════════════════════════════════════════════════════════════════

type entryAddInput struct {
	SessionID     int64   `json:"session_id"`
	EntryType     string  `json:"entry_type"`
	Content       string  `json:"content"`
	Confidence    float64 `json:"confidence"`
	ParentEntryID *int64  `json:"parent_entry_id"`
}

type entryAddOutput struct {
	EntryID   int64  `json:"entry_id"`
	EntryType string `json:"entry_type"`
	Added     bool   `json:"added"`
}

func (h *Handler) executeEntryAdd(ctx context.Context, input json.RawMessage) *ToolResult {
	var params entryAddInput
	if err := json.Unmarshal(input, &params); err != nil {
		return &ToolResult{Success: false, Error: "invalid input: " + err.Error()}
	}

	// Validate entry type
	validTypes := map[string]bool{
		"baseline": true, "hypothesis": true, "assumption": true,
		"prompt": true, "response": true, "challenge": true,
		"reflection": true, "revision": true, "synthesis": true,
	}
	if !validTypes[params.EntryType] {
		return &ToolResult{Success: false, Error: "invalid entry type"}
	}

	a := h.arenaManager.Get(params.SessionID)
	if a == nil {
		return &ToolResult{Success: false, Error: "session not found in arena"}
	}

	// Create the entry
	entry := &arena.Entry{
		ID:               time.Now().UnixNano(), // Temporary ID, real ID from DB
		Type:             params.EntryType,
		Content:          params.Content,
		Confidence:       params.Confidence,
		AssumptionStatus: "unverified",
		ParentEntryID:    params.ParentEntryID,
		CreatedAt:        time.Now(),
	}

	entryID, err := a.AddEntry(entry)
	if err != nil {
		return &ToolResult{Success: false, Error: "failed to add entry: " + err.Error()}
	}
	entry.ID = entryID

	// Generate embedding asynchronously if service available
	if h.embeddingService != nil {
		go func() {
			emb, err := h.embeddingService.Generate(context.Background(), params.Content)
			if err != nil {
				h.logger.Warn("failed to generate embedding", "error", err)
				return
			}
			_ = a.SetEmbedding(entry.ID, emb)
		}()
	}

	output := entryAddOutput{
		EntryID:   entry.ID,
		EntryType: entry.Type,
		Added:     true,
	}

	data, _ := json.Marshal(output)
	return &ToolResult{Success: true, Data: data}
}

// ═══════════════════════════════════════════════════════════════════════════════
// ENTRY SEARCH
// ═══════════════════════════════════════════════════════════════════════════════

type entrySearchInput struct {
	SessionID     int64   `json:"session_id"`
	Query         string  `json:"query"`
	Limit         int     `json:"limit"`
	MinSimilarity float64 `json:"min_similarity"`
}

type entrySearchResult struct {
	EntryID    int64   `json:"entry_id"`
	EntryType  string  `json:"entry_type"`
	Content    string  `json:"content"`
	Similarity float64 `json:"similarity"`
}

type entrySearchOutput struct {
	Results []entrySearchResult `json:"results"`
	Query   string              `json:"query"`
}

func (h *Handler) executeEntrySearch(ctx context.Context, input json.RawMessage) *ToolResult {
	var params entrySearchInput
	if err := json.Unmarshal(input, &params); err != nil {
		return &ToolResult{Success: false, Error: "invalid input: " + err.Error()}
	}

	if h.embeddingService == nil {
		return &ToolResult{Success: false, Error: "embedding service not available"}
	}

	a := h.arenaManager.Get(params.SessionID)
	if a == nil {
		return &ToolResult{Success: false, Error: "session not found in arena"}
	}

	// Generate query embedding
	queryEmb, err := h.embeddingService.Generate(ctx, params.Query)
	if err != nil {
		return &ToolResult{Success: false, Error: "failed to generate query embedding: " + err.Error()}
	}

	// Set defaults
	limit := params.Limit
	if limit <= 0 {
		limit = 5
	}
	minSimilarity := params.MinSimilarity
	if minSimilarity <= 0 {
		minSimilarity = 0.5
	}

	// Search in arena
	similar := a.SimilaritySearch(queryEmb, limit, minSimilarity)

	results := make([]entrySearchResult, 0, len(similar))
	for _, s := range similar {
		results = append(results, entrySearchResult{
			EntryID:    s.Entry.ID,
			EntryType:  s.Entry.Type,
			Content:    truncate(s.Entry.Content, 500),
			Similarity: s.Similarity,
		})
	}

	output := entrySearchOutput{
		Results: results,
		Query:   params.Query,
	}

	data, _ := json.Marshal(output)
	return &ToolResult{Success: true, Data: data}
}

// ═══════════════════════════════════════════════════════════════════════════════
// ENTRY GET
// ═══════════════════════════════════════════════════════════════════════════════

type entryGetInput struct {
	SessionID int64 `json:"session_id"`
	EntryID   int64 `json:"entry_id"`
}

func (h *Handler) executeEntryGet(ctx context.Context, input json.RawMessage) *ToolResult {
	var params entryGetInput
	if err := json.Unmarshal(input, &params); err != nil {
		return &ToolResult{Success: false, Error: "invalid input: " + err.Error()}
	}

	a := h.arenaManager.Get(params.SessionID)
	if a == nil {
		return &ToolResult{Success: false, Error: "session not found in arena"}
	}

	entry, err := a.GetEntry(params.EntryID)
	if err != nil {
		return &ToolResult{Success: false, Error: "entry not found: " + err.Error()}
	}

	data, _ := json.Marshal(entry)
	return &ToolResult{Success: true, Data: data}
}

// ═══════════════════════════════════════════════════════════════════════════════
// BATCH EXECUTION
// ═══════════════════════════════════════════════════════════════════════════════

// BatchResult holds results from batch execution
type BatchResult struct {
	Results []ToolResult `json:"results"`
	Errors  int          `json:"errors"`
}

// ExecuteBatch processes multiple tool calls
func (h *Handler) ExecuteBatch(ctx context.Context, calls []*ToolCall) *BatchResult {
	results := make([]ToolResult, len(calls))
	errorCount := 0

	for i, call := range calls {
		result := h.Execute(ctx, call)
		results[i] = *result
		if !result.Success {
			errorCount++
		}
	}

	return &BatchResult{
		Results: results,
		Errors:  errorCount,
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// MCP PROTOCOL MESSAGES
// ═══════════════════════════════════════════════════════════════════════════════

// MCPRequest represents an incoming MCP protocol request
type MCPRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// MCPResponse represents an outgoing MCP protocol response
type MCPResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError   `json:"error,omitempty"`
}

// MCPError represents an MCP protocol error
type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// HandleMCPRequest processes a full MCP protocol request
func (h *Handler) HandleMCPRequest(ctx context.Context, req *MCPRequest) *MCPResponse {
	switch req.Method {
	case "tools/list":
		return &MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"tools": h.GetToolDefinitions(),
			},
		}

	case "tools/call":
		var callParams struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &callParams); err != nil {
			return &MCPResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error: &MCPError{
					Code:    -32602,
					Message: "Invalid params: " + err.Error(),
				},
			}
		}

		call := &ToolCall{
			Name:  callParams.Name,
			Input: callParams.Arguments,
		}
		result := h.Execute(ctx, call)

		if result.Success {
			return &MCPResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]interface{}{
					"content": []map[string]interface{}{
						{
							"type": "text",
							"text": string(result.Data),
						},
					},
				},
			}
		}

		return &MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &MCPError{
				Code:    -32000,
				Message: result.Error,
			},
		}

	default:
		return &MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &MCPError{
				Code:    -32601,
				Message: "Method not found",
			},
		}
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// HELPERS
// ═══════════════════════════════════════════════════════════════════════════════

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// ValidateToolName checks if a tool name is valid
func ValidateToolName(name string) error {
	validTools := map[string]bool{
		ToolSessionContext:  true,
		ToolEntryAdd:        true,
		ToolEntrySearch:     true,
		ToolEntryGet:        true,
		ToolChallengeCreate: true,
		ToolCSIGet:          true,
	}

	if !validTools[name] {
		return errors.New("unknown tool: " + name)
	}
	return nil
}
