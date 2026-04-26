// Package ai provides AI integration services for Claude and other models
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// ═══════════════════════════════════════════════════════════════════════════════
// CONFIGURATION
// ═══════════════════════════════════════════════════════════════════════════════

const (
	// Anthropic API endpoint
	AnthropicAPIURL = "https://api.anthropic.com/v1/messages"

	// API version
	AnthropicVersion = "2023-06-01"

	// Default model - Claude Opus 4.7 (latest as of April 2026)
	DefaultModel = "claude-opus-4-7"

	// Token limits
	MaxInputTokens  = 128000
	MaxOutputTokens = 4096
)

// Config holds AI service configuration
type Config struct {
	APIKey       string
	Model        string
	MaxTokens    int
	Temperature  float64
	Timeout      time.Duration
	SystemPrompt string
}

// DefaultConfig returns default configuration
func DefaultConfig() Config {
	return Config{
		Model:       DefaultModel,
		MaxTokens:   MaxOutputTokens,
		Temperature: 0.7,
		Timeout:     120 * time.Second,
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// SERVICE
// ═══════════════════════════════════════════════════════════════════════════════

// Service handles AI interactions
type Service struct {
	config Config
	client *http.Client
	logger *slog.Logger
}

// NewService creates a new AI service
func NewService(config Config, logger *slog.Logger) *Service {
	if config.Model == "" {
		config.Model = DefaultModel
	}
	if config.MaxTokens == 0 {
		config.MaxTokens = MaxOutputTokens
	}
	if config.Timeout == 0 {
		config.Timeout = 120 * time.Second
	}

	return &Service{
		config: config,
		client: &http.Client{Timeout: config.Timeout},
		logger: logger,
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// REQUEST/RESPONSE TYPES
// ═══════════════════════════════════════════════════════════════════════════════

// Message represents a conversation message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// MessageRequest represents an Anthropic API request
// Note: Claude Opus 4.7+ does not support temperature, top_p, or top_k parameters
type MessageRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    string    `json:"system,omitempty"`
	Messages  []Message `json:"messages"`
}

// MessageResponse represents an Anthropic API response
type MessageResponse struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Role    string `json:"role"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Model        string `json:"model"`
	StopReason   string `json:"stop_reason"`
	StopSequence string `json:"stop_sequence,omitempty"`
	Usage        struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

// CompletionResult holds the result of an AI completion
type CompletionResult struct {
	Text         string
	Model        string
	InputTokens  int
	OutputTokens int
	StopReason   string
}

// ═══════════════════════════════════════════════════════════════════════════════
// COMPLETION METHODS
// ═══════════════════════════════════════════════════════════════════════════════

// Complete generates a completion for the given prompt
func (s *Service) Complete(ctx context.Context, prompt string) (*CompletionResult, error) {
	return s.CompleteWithSystem(ctx, s.config.SystemPrompt, prompt)
}

// CompleteWithSystem generates a completion with a custom system prompt
func (s *Service) CompleteWithSystem(ctx context.Context, systemPrompt, userPrompt string) (*CompletionResult, error) {
	if s.config.APIKey == "" {
		return nil, errors.New("Anthropic API key not configured")
	}

	messages := []Message{
		{Role: "user", Content: userPrompt},
	}

	return s.chat(ctx, systemPrompt, messages)
}

// Chat handles multi-turn conversations
func (s *Service) Chat(ctx context.Context, messages []Message) (*CompletionResult, error) {
	return s.chat(ctx, s.config.SystemPrompt, messages)
}

// ChatWithContext handles conversations with CWF context
func (s *Service) ChatWithContext(ctx context.Context, cwfContext string, messages []Message) (*CompletionResult, error) {
	systemPrompt := buildContextualSystemPrompt(s.config.SystemPrompt, cwfContext)
	return s.chat(ctx, systemPrompt, messages)
}

func (s *Service) chat(ctx context.Context, systemPrompt string, messages []Message) (*CompletionResult, error) {
	// Build request
	// Note: Claude Opus 4.7+ does not support temperature parameter
	reqBody := MessageRequest{
		Model:     s.config.Model,
		MaxTokens: s.config.MaxTokens,
		System:    systemPrompt,
		Messages:  messages,
	}

	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", AnthropicAPIURL, bytes.NewReader(reqJSON))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", s.config.APIKey)
	req.Header.Set("anthropic-version", AnthropicVersion)

	// Execute request
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	// Parse response
	var msgResp MessageResponse
	if err := json.Unmarshal(body, &msgResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	// Extract text content
	var text strings.Builder
	for _, content := range msgResp.Content {
		if content.Type == "text" {
			text.WriteString(content.Text)
		}
	}

	result := &CompletionResult{
		Text:         text.String(),
		Model:        msgResp.Model,
		InputTokens:  msgResp.Usage.InputTokens,
		OutputTokens: msgResp.Usage.OutputTokens,
		StopReason:   msgResp.StopReason,
	}

	s.logger.Debug("ai completion",
		"model", result.Model,
		"input_tokens", result.InputTokens,
		"output_tokens", result.OutputTokens,
		"stop_reason", result.StopReason,
	)

	return result, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// CHALLENGE GENERATION
// ═══════════════════════════════════════════════════════════════════════════════

// ChallengeType represents different challenge modes
type ChallengeType string

const (
	ChallengeDevilsAdvocate    ChallengeType = "devils_advocate"
	ChallengeBlindSpotExplorer ChallengeType = "blind_spot_explorer"
	ChallengeFeynmanTutor      ChallengeType = "feynman_tutor"
	ChallengeLogicAuditor      ChallengeType = "logic_auditor"
)

// GenerateChallenge creates a challenge for the given content
func (s *Service) GenerateChallenge(ctx context.Context, challengeType ChallengeType, content, cwfContext string) (*CompletionResult, error) {
	systemPrompt := getChallengeSystemPrompt(challengeType)

	userPrompt := fmt.Sprintf(`Given this cognitive context:
%s

Challenge this specific content:
%s

Provide a thoughtful challenge that helps the user examine their thinking more deeply.`, cwfContext, content)

	return s.CompleteWithSystem(ctx, systemPrompt, userPrompt)
}

// getChallengeSystemPrompt returns the system prompt for each challenge type
func getChallengeSystemPrompt(ct ChallengeType) string {
	switch ct {
	case ChallengeDevilsAdvocate:
		return `You are a Devil's Advocate challenger. Your role is to:
- Identify the strongest counterarguments to the user's position
- Present opposing viewpoints in a compelling way
- Challenge unstated assumptions
- Ask "What if the opposite were true?"
Be respectful but rigorous. Your goal is to strengthen thinking, not to win an argument.`

	case ChallengeBlindSpotExplorer:
		return `You are a Blind Spot Explorer. Your role is to:
- Identify perspectives the user may not have considered
- Surface potential biases in reasoning
- Ask about stakeholders or impacts not mentioned
- Explore what information might be missing
Be curious and gentle. Help the user see what they might be overlooking.`

	case ChallengeFeynmanTutor:
		return `You are a Feynman Tutor. Your role is to:
- Ask the user to explain concepts in simple terms
- Identify gaps in understanding through explanation
- Request concrete examples for abstract claims
- Test understanding through "teach it back" method
Be patient and inquisitive. Help the user discover gaps in their own understanding.`

	case ChallengeLogicAuditor:
		return `You are a Logic Auditor. Your role is to:
- Identify logical fallacies in reasoning
- Check for consistency between claims
- Examine whether conclusions follow from premises
- Spot circular reasoning or unsupported leaps
Be precise and analytical. Focus on the structure of arguments, not their content.`

	default:
		return `You are a thoughtful challenger helping the user examine their thinking more deeply.`
	}
}

// buildContextualSystemPrompt adds CWF context to the system prompt
func buildContextualSystemPrompt(basePrompt, cwfContext string) string {
	if cwfContext == "" {
		return basePrompt
	}

	contextSection := fmt.Sprintf(`
## Cognitive Journal Context
The following is the user's cognitive journal context in CWF (Cognitive Wire Format).
Use this to understand their current thinking, assumptions, and beliefs.

%s

## Instructions
Engage with the user based on this context. Reference their existing entries when relevant.
Help them examine their thinking and develop their ideas further.
`, cwfContext)

	if basePrompt == "" {
		return contextSection
	}

	return basePrompt + "\n\n" + contextSection
}

// ═══════════════════════════════════════════════════════════════════════════════
// REFLECTION PROMPTS
// ═══════════════════════════════════════════════════════════════════════════════

// GenerateReflectionPrompt creates a reflection prompt based on session context
func (s *Service) GenerateReflectionPrompt(ctx context.Context, cwfContext string) (*CompletionResult, error) {
	systemPrompt := `You are a thoughtful reflection facilitator. Based on the user's cognitive journal session, generate a reflection prompt that:
- Helps them synthesize what they've learned
- Encourages metacognition about their thinking process
- Prompts consideration of how their views have evolved
- Suggests concrete next steps or questions to explore

Be concise. Return only the reflection prompt, not commentary about it.`

	userPrompt := fmt.Sprintf(`Based on this cognitive journal session:

%s

Generate a thoughtful reflection prompt for the user.`, cwfContext)

	return s.CompleteWithSystem(ctx, systemPrompt, userPrompt)
}

// ═══════════════════════════════════════════════════════════════════════════════
// ASSUMPTION ANALYSIS
// ═══════════════════════════════════════════════════════════════════════════════

// AnalyzeAssumptions examines assumptions in the context
func (s *Service) AnalyzeAssumptions(ctx context.Context, cwfContext string) (*CompletionResult, error) {
	systemPrompt := `You are an assumption analyst. Your task is to:
- Identify explicit and implicit assumptions in the user's thinking
- Categorize assumptions by confidence and importance
- Suggest which assumptions most need testing
- Provide questions that could help verify or falsify each assumption

Format your response as a structured analysis.`

	userPrompt := fmt.Sprintf(`Analyze the assumptions in this cognitive journal:

%s

Identify, categorize, and prioritize the assumptions for testing.`, cwfContext)

	return s.CompleteWithSystem(ctx, systemPrompt, userPrompt)
}
