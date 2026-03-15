// Package ai defines the multi-provider LLM abstraction for SpecIt's interview engine.
package ai

import (
	"context"
	"errors"
)

// Provider identifies an LLM provider.
type Provider string

const (
	ProviderOpenAI      Provider = "openai"
	ProviderAnthropic   Provider = "anthropic"
	ProviderOllama      Provider = "ollama"
	ProviderCopilot     Provider = "github-copilot"
	ProviderGeminiCLI   Provider = "google-gemini-cli"
	ProviderOpenAICodex Provider = "openai-codex"
)

// Message is a single message in a conversation.
type Message struct {
	Role    string `json:"role"` // "system", "user", "assistant"
	Content string `json:"content"`
}

// Request is a request to the LLM.
type Request struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	Stream      bool      `json:"stream"`
}

// Chunk is a single piece of a streaming response.
type Chunk struct {
	Text string
	Done bool
}

// Stream is an iterator over streaming LLM response chunks.
// Usage:
//
//	for stream.Next() {
//	    chunk, err := stream.Current()
//	    ...
//	}
//	if err := stream.Err(); err != nil { ... }
type Stream interface {
	// Next advances to the next chunk. Returns false when done or on error.
	Next() bool
	// Current returns the current chunk. Only valid after Next() returns true.
	Current() (Chunk, error)
	// Err returns any error encountered during streaming.
	Err() error
	// Close releases resources.
	Close() error
}

// Client is the interface all LLM providers implement.
type Client interface {
	// Chat sends a non-streaming request and returns the full response.
	Chat(ctx context.Context, req Request) (string, error)
	// ChatStream sends a streaming request and returns a Stream.
	ChatStream(ctx context.Context, req Request) (Stream, error)
	// Provider returns which provider this client uses.
	Provider() Provider
	// Model returns the default model name.
	Model() string
}

// DetectedProvider holds info about an available LLM provider found on the system.
type DetectedProvider struct {
	Provider  Provider
	Source    string // e.g., "OPENAI_API_KEY env var", "OAuth token"
	Models    []string
	AuthType  string // "api_key" or "oauth"
	APIKey    string // Resolved API key or OAuth access token
	BaseURL   string // Custom base URL (e.g., for Copilot proxy)
	AccountID string // Account ID (e.g., for OpenAI Codex)
	ProjectID string // Project/billing project ID (e.g., for Gemini OAuth)
}

// Common errors.
var (
	ErrNoProviders     = errors.New("no AI providers detected on this system")
	ErrInvalidAPIKey   = errors.New("invalid or expired API key")
	ErrModelNotFound   = errors.New("requested model not found")
	ErrStreamClosed    = errors.New("stream already closed")
	ErrContextCanceled = errors.New("request canceled")
)
