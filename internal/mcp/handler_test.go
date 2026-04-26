package mcp

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/ovasabi/ai-and-i/internal/service/arena"
)

func TestNewHandler(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	arenaManager := arena.NewManager(logger)

	handler := NewHandler(arenaManager, nil, logger)
	if handler == nil {
		t.Fatal("expected non-nil handler")
	}
}

func TestGetToolDefinitions(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	arenaManager := arena.NewManager(logger)
	handler := NewHandler(arenaManager, nil, logger)

	tools := handler.GetToolDefinitions()
	if len(tools) == 0 {
		t.Error("expected at least one tool definition")
	}

	// Check for required tools
	toolNames := make(map[string]bool)
	for _, tool := range tools {
		toolNames[tool.Name] = true
	}

	requiredTools := []string{
		ToolSessionContext,
		ToolEntryAdd,
		ToolEntrySearch,
		ToolEntryGet,
	}

	for _, name := range requiredTools {
		if !toolNames[name] {
			t.Errorf("missing required tool: %s", name)
		}
	}
}

func TestExecuteSessionContext(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	arenaManager := arena.NewManager(logger)
	handler := NewHandler(arenaManager, nil, logger)

	// Create an arena first
	ctx := context.Background()
	a := arenaManager.GetOrCreate(ctx, 1, 100, "Test Session", "exploration", "Testing")

	// Add an entry
	entry := &arena.Entry{
		Type:      "baseline",
		Content:   "Test baseline content",
		CreatedAt: time.Now(),
	}
	_, _ = a.AddEntry(entry)

	// Execute tool
	input, _ := json.Marshal(sessionContextInput{SessionID: 1})
	result := handler.Execute(ctx, &ToolCall{
		Name:  ToolSessionContext,
		Input: input,
	})

	if !result.Success {
		t.Errorf("expected success, got error: %s", result.Error)
	}

	var output sessionContextOutput
	if err := json.Unmarshal(result.Data, &output); err != nil {
		t.Fatalf("failed to parse output: %v", err)
	}

	if output.SessionID != 1 {
		t.Errorf("expected session ID 1, got %d", output.SessionID)
	}

	if output.EntryCount != 1 {
		t.Errorf("expected 1 entry, got %d", output.EntryCount)
	}

	if output.CWF == "" {
		t.Error("expected non-empty CWF")
	}
}

func TestExecuteSessionContextNotFound(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	arenaManager := arena.NewManager(logger)
	handler := NewHandler(arenaManager, nil, logger)

	ctx := context.Background()
	input, _ := json.Marshal(sessionContextInput{SessionID: 999})
	result := handler.Execute(ctx, &ToolCall{
		Name:  ToolSessionContext,
		Input: input,
	})

	if result.Success {
		t.Error("expected failure for non-existent session")
	}
}

func TestExecuteEntryAdd(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	arenaManager := arena.NewManager(logger)
	handler := NewHandler(arenaManager, nil, logger)

	ctx := context.Background()
	_ = arenaManager.GetOrCreate(ctx, 1, 100, "Test Session", "exploration", "Testing")

	input, _ := json.Marshal(entryAddInput{
		SessionID:  1,
		EntryType:  "assumption",
		Content:    "I assume this is correct",
		Confidence: 0.8,
	})

	result := handler.Execute(ctx, &ToolCall{
		Name:  ToolEntryAdd,
		Input: input,
	})

	if !result.Success {
		t.Errorf("expected success, got error: %s", result.Error)
	}

	var output entryAddOutput
	if err := json.Unmarshal(result.Data, &output); err != nil {
		t.Fatalf("failed to parse output: %v", err)
	}

	if !output.Added {
		t.Error("expected entry to be added")
	}

	if output.EntryType != "assumption" {
		t.Errorf("expected entry type assumption, got %s", output.EntryType)
	}
}

func TestExecuteEntryAddInvalidType(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	arenaManager := arena.NewManager(logger)
	handler := NewHandler(arenaManager, nil, logger)

	ctx := context.Background()
	_ = arenaManager.GetOrCreate(ctx, 1, 100, "Test Session", "exploration", "Testing")

	input, _ := json.Marshal(entryAddInput{
		SessionID:  1,
		EntryType:  "invalid_type",
		Content:    "Some content",
	})

	result := handler.Execute(ctx, &ToolCall{
		Name:  ToolEntryAdd,
		Input: input,
	})

	if result.Success {
		t.Error("expected failure for invalid entry type")
	}
}

func TestExecuteEntryGet(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	arenaManager := arena.NewManager(logger)
	handler := NewHandler(arenaManager, nil, logger)

	ctx := context.Background()
	a := arenaManager.GetOrCreate(ctx, 1, 100, "Test Session", "exploration", "Testing")

	// Add an entry
	entry := &arena.Entry{
		Type:      "baseline",
		Content:   "Test content for retrieval",
		CreatedAt: time.Now(),
	}
	id, _ := a.AddEntry(entry)

	// Get the entry
	input, _ := json.Marshal(entryGetInput{
		SessionID: 1,
		EntryID:   id,
	})

	result := handler.Execute(ctx, &ToolCall{
		Name:  ToolEntryGet,
		Input: input,
	})

	if !result.Success {
		t.Errorf("expected success, got error: %s", result.Error)
	}

	var output arena.Entry
	if err := json.Unmarshal(result.Data, &output); err != nil {
		t.Fatalf("failed to parse output: %v", err)
	}

	if output.Content != entry.Content {
		t.Errorf("expected content %q, got %q", entry.Content, output.Content)
	}
}

func TestExecuteUnknownTool(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	arenaManager := arena.NewManager(logger)
	handler := NewHandler(arenaManager, nil, logger)

	ctx := context.Background()
	result := handler.Execute(ctx, &ToolCall{
		Name:  "unknown.tool",
		Input: []byte("{}"),
	})

	if result.Success {
		t.Error("expected failure for unknown tool")
	}
}

func TestExecuteBatch(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	arenaManager := arena.NewManager(logger)
	handler := NewHandler(arenaManager, nil, logger)

	ctx := context.Background()
	_ = arenaManager.GetOrCreate(ctx, 1, 100, "Test Session", "exploration", "Testing")

	calls := []*ToolCall{
		{
			Name:  ToolEntryAdd,
			Input: mustJSON(entryAddInput{SessionID: 1, EntryType: "baseline", Content: "Entry 1"}),
		},
		{
			Name:  ToolEntryAdd,
			Input: mustJSON(entryAddInput{SessionID: 1, EntryType: "hypothesis", Content: "Entry 2"}),
		},
		{
			Name:  "invalid.tool",
			Input: []byte("{}"),
		},
	}

	result := handler.ExecuteBatch(ctx, calls)
	if len(result.Results) != 3 {
		t.Errorf("expected 3 results, got %d", len(result.Results))
	}

	if result.Errors != 1 {
		t.Errorf("expected 1 error, got %d", result.Errors)
	}
}

func TestHandleMCPRequestToolsList(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	arenaManager := arena.NewManager(logger)
	handler := NewHandler(arenaManager, nil, logger)

	ctx := context.Background()
	req := &MCPRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/list",
	}

	resp := handler.HandleMCPRequest(ctx, req)
	if resp.Error != nil {
		t.Errorf("expected no error, got: %v", resp.Error)
	}

	if resp.ID != 1 {
		t.Errorf("expected ID 1, got %v", resp.ID)
	}

	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected result to be a map")
	}

	tools, ok := result["tools"]
	if !ok {
		t.Error("expected tools key in result")
	}

	toolList, ok := tools.([]ToolDefinition)
	if !ok {
		t.Error("expected tools to be []ToolDefinition")
	}

	if len(toolList) == 0 {
		t.Error("expected at least one tool")
	}
}

func TestHandleMCPRequestUnknownMethod(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	arenaManager := arena.NewManager(logger)
	handler := NewHandler(arenaManager, nil, logger)

	ctx := context.Background()
	req := &MCPRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "unknown/method",
	}

	resp := handler.HandleMCPRequest(ctx, req)
	if resp.Error == nil {
		t.Error("expected error for unknown method")
	}

	if resp.Error.Code != -32601 {
		t.Errorf("expected error code -32601, got %d", resp.Error.Code)
	}
}

func TestValidateToolName(t *testing.T) {
	tests := []struct {
		name    string
		valid   bool
	}{
		{ToolSessionContext, true},
		{ToolEntryAdd, true},
		{ToolEntrySearch, true},
		{ToolEntryGet, true},
		{"invalid.tool", false},
		{"", false},
	}

	for _, tt := range tests {
		err := ValidateToolName(tt.name)
		if tt.valid && err != nil {
			t.Errorf("expected %s to be valid, got error: %v", tt.name, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("expected %s to be invalid", tt.name)
		}
	}
}

func mustJSON(v interface{}) json.RawMessage {
	data, _ := json.Marshal(v)
	return data
}
