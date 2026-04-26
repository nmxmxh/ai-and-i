// Package embedding provides vector embedding generation and similarity search
package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// ═══════════════════════════════════════════════════════════════════════════════
// CONFIGURATION
// ═══════════════════════════════════════════════════════════════════════════════

const (
	// DefaultDimension is the embedding dimension for text-embedding-3-small
	DefaultDimension = 1536

	// OpenAI API endpoint
	OpenAIEmbeddingURL = "https://api.openai.com/v1/embeddings"

	// Default model
	DefaultModel = "text-embedding-3-small"

	// Rate limiting
	MaxRequestsPerMinute = 3000
	MaxTokensPerMinute   = 1000000
)

// Config holds embedding service configuration
type Config struct {
	APIKey    string
	Model     string
	Dimension int
	Timeout   time.Duration
}

// DefaultConfig returns default configuration
func DefaultConfig() Config {
	return Config{
		Model:     DefaultModel,
		Dimension: DefaultDimension,
		Timeout:   30 * time.Second,
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// SERVICE
// ═══════════════════════════════════════════════════════════════════════════════

// Service handles embedding generation
type Service struct {
	config Config
	client *http.Client
	logger *slog.Logger

	// Rate limiting
	mu          sync.Mutex
	lastRequest time.Time
}

// NewService creates a new embedding service
func NewService(config Config, logger *slog.Logger) *Service {
	if config.Model == "" {
		config.Model = DefaultModel
	}
	if config.Dimension == 0 {
		config.Dimension = DefaultDimension
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	return &Service{
		config: config,
		client: &http.Client{Timeout: config.Timeout},
		logger: logger,
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// EMBEDDING GENERATION
// ═══════════════════════════════════════════════════════════════════════════════

// EmbeddingRequest represents a request to generate embeddings
type EmbeddingRequest struct {
	Input string `json:"input"`
	Model string `json:"model"`
}

// EmbeddingResponse represents the OpenAI API response
type EmbeddingResponse struct {
	Object string `json:"object"`
	Data   []struct {
		Object    string    `json:"object"`
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
	Model string `json:"model"`
	Usage struct {
		PromptTokens int `json:"prompt_tokens"`
		TotalTokens  int `json:"total_tokens"`
	} `json:"usage"`
}

// Generate creates an embedding for the given text
func (s *Service) Generate(ctx context.Context, text string) ([]float32, error) {
	if s.config.APIKey == "" {
		return nil, errors.New("OpenAI API key not configured")
	}

	// Rate limiting
	s.mu.Lock()
	if time.Since(s.lastRequest) < 20*time.Millisecond {
		time.Sleep(20*time.Millisecond - time.Since(s.lastRequest))
	}
	s.lastRequest = time.Now()
	s.mu.Unlock()

	// Prepare request
	reqBody := EmbeddingRequest{
		Input: text,
		Model: s.config.Model,
	}

	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", OpenAIEmbeddingURL, bytes.NewReader(reqJSON))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.config.APIKey)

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
	var embResp EmbeddingResponse
	if err := json.Unmarshal(body, &embResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if len(embResp.Data) == 0 {
		return nil, errors.New("no embedding returned")
	}

	embedding := embResp.Data[0].Embedding

	s.logger.Debug("embedding generated",
		"model", s.config.Model,
		"dimension", len(embedding),
		"tokens", embResp.Usage.TotalTokens,
	)

	return embedding, nil
}

// GenerateBatch creates embeddings for multiple texts
func (s *Service) GenerateBatch(ctx context.Context, texts []string) ([][]float32, error) {
	embeddings := make([][]float32, len(texts))
	var eg errgroup
	eg.SetLimit(5) // Limit concurrent requests

	for i, text := range texts {
		i, text := i, text
		eg.Go(func() error {
			emb, err := s.Generate(ctx, text)
			if err != nil {
				return err
			}
			embeddings[i] = emb
			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, err
	}

	return embeddings, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// SIMILARITY CALCULATION
// ═══════════════════════════════════════════════════════════════════════════════

// CosineSimilarity calculates cosine similarity between two vectors
func CosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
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
	if x <= 0 {
		return 0
	}
	z := x
	for i := 0; i < 10; i++ {
		z = (z + x/z) / 2
	}
	return float64(z)
}

// ═══════════════════════════════════════════════════════════════════════════════
// SIMPLE ERROR GROUP (avoiding external dependency)
// ═══════════════════════════════════════════════════════════════════════════════

type errgroup struct {
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
	limit   chan struct{}
}

func (g *errgroup) SetLimit(n int) {
	g.limit = make(chan struct{}, n)
}

func (g *errgroup) Go(f func() error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if g.limit != nil {
			g.limit <- struct{}{}
			defer func() { <-g.limit }()
		}
		if err := f(); err != nil {
			g.errOnce.Do(func() { g.err = err })
		}
	}()
}

func (g *errgroup) Wait() error {
	g.wg.Wait()
	return g.err
}
