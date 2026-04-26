// AI&I MCP Server - Model Context Protocol server for Claude Desktop integration
//
// This server enables Claude Desktop to interact with the Cognitive Arena,
// providing semantic memory, assumption tracking, and cognitive journaling.
//
// Usage:
//   Via Claude Desktop config:
//   {
//     "mcpServers": {
//       "ai-and-i": {
//         "command": "go",
//         "args": ["run", "/path/to/cmd/mcp/main.go"]
//       }
//     }
//   }
//
//   Or run the compiled binary directly:
//   ./bin/aiandi-mcp
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/ovasabi/ai-and-i/internal/mcp"
	"github.com/ovasabi/ai-and-i/internal/service/arena"
)

// MCP Protocol version
const MCPVersion = "2024-11-05"

// JSON-RPC 2.0 request/response types
type jsonRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Result  any    `json:"result,omitempty"`
	Error   *jsonRPCError `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// MCP-specific types
type initializeParams struct {
	ProtocolVersion string      `json:"protocolVersion"`
	Capabilities    interface{} `json:"capabilities"`
	ClientInfo      struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"clientInfo"`
}

type initializeResult struct {
	ProtocolVersion string `json:"protocolVersion"`
	Capabilities    struct {
		Tools struct{} `json:"tools"`
	} `json:"capabilities"`
	ServerInfo struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"serverInfo"`
}

type toolsListResult struct {
	Tools []mcp.ToolDefinition `json:"tools"`
}

type toolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type toolCallResult struct {
	Content []toolResultContent `json:"content"`
	IsError bool                `json:"isError,omitempty"`
}

type toolResultContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func main() {
	// Initialize logger (to stderr so stdout is clean for MCP)
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	logger.Info("AI&I MCP Server starting",
		"version", "0.1.0",
		"mcp_protocol", MCPVersion,
	)

	// Setup context with signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		logger.Info("Received shutdown signal", "signal", sig)
		cancel()
	}()

	// Initialize arena manager (in-memory for MCP sessions)
	arenaManager := arena.NewManager(logger)

	// Initialize MCP handler
	handler := mcp.NewHandler(arenaManager, nil, logger)

	// Run stdio server
	if err := runStdioServer(ctx, handler, logger); err != nil {
		logger.Error("Server error", "error", err)
		os.Exit(1)
	}

	logger.Info("AI&I MCP Server stopped")
}

func runStdioServer(ctx context.Context, handler *mcp.Handler, logger *slog.Logger) error {
	reader := bufio.NewReader(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		// Read line (JSON-RPC message)
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("read error: %w", err)
		}

		// Parse request
		var req jsonRPCRequest
		if err := json.Unmarshal(line, &req); err != nil {
			logger.Error("Invalid JSON-RPC request", "error", err)
			sendError(encoder, nil, -32700, "Parse error", nil)
			continue
		}

		// Handle request
		resp := handleRequest(ctx, handler, &req, logger)

		// Send response
		if err := encoder.Encode(resp); err != nil {
			logger.Error("Failed to send response", "error", err)
		}
	}
}

func handleRequest(ctx context.Context, handler *mcp.Handler, req *jsonRPCRequest, logger *slog.Logger) *jsonRPCResponse {
	logger.Debug("Received request", "method", req.Method, "id", req.ID)

	switch req.Method {
	case "initialize":
		return handleInitialize(req)

	case "initialized":
		// Notification, no response needed but we return empty success
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{},
		}

	case "tools/list":
		return handleToolsList(req, handler)

	case "tools/call":
		return handleToolCall(ctx, req, handler, logger)

	case "shutdown":
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{},
		}

	default:
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &jsonRPCError{
				Code:    -32601,
				Message: "Method not found",
			},
		}
	}
}

func handleInitialize(req *jsonRPCRequest) *jsonRPCResponse {
	result := initializeResult{
		ProtocolVersion: MCPVersion,
	}
	result.ServerInfo.Name = "ai-and-i"
	result.ServerInfo.Version = "0.1.0"

	return &jsonRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}
}

func handleToolsList(req *jsonRPCRequest, handler *mcp.Handler) *jsonRPCResponse {
	tools := handler.GetToolDefinitions()

	return &jsonRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  toolsListResult{Tools: tools},
	}
}

func handleToolCall(ctx context.Context, req *jsonRPCRequest, handler *mcp.Handler, logger *slog.Logger) *jsonRPCResponse {
	var params toolCallParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return &jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &jsonRPCError{
				Code:    -32602,
				Message: "Invalid params",
				Data:    err.Error(),
			},
		}
	}

	logger.Info("Tool call", "tool", params.Name)

	// Execute tool via handler
	result := handler.Execute(ctx, &mcp.ToolCall{
		Name:  params.Name,
		Input: params.Arguments,
	})

	// Format response
	var content []toolResultContent
	if result.Success {
		// Convert data to string
		dataStr, _ := json.Marshal(result.Data)
		content = append(content, toolResultContent{
			Type: "text",
			Text: string(dataStr),
		})
	} else {
		content = append(content, toolResultContent{
			Type: "text",
			Text: fmt.Sprintf("Error: %s", result.Error),
		})
	}

	return &jsonRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: toolCallResult{
			Content: content,
			IsError: !result.Success,
		},
	}
}

func sendError(encoder *json.Encoder, id any, code int, message string, data any) {
	resp := &jsonRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &jsonRPCError{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
	encoder.Encode(resp)
}
