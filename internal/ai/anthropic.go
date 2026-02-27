package ai

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

const (
	defaultAnthropicModel     = "claude-sonnet-4-20250514"
	defaultAnthropicMaxTokens = 1024
)

type AnthropicClient struct {
	apiKey string
	client anthropic.Client
	model  string
}

func NewAnthropicClient(apiKey string) *AnthropicClient {
	client := anthropic.NewClient(option.WithAPIKey(apiKey))
	return &AnthropicClient{
		apiKey: apiKey,
		client: client,
		model:  defaultAnthropicModel,
	}
}

// NewAnthropicClientWithOAuth creates an Anthropic client using a Bearer token
// (OAuth access token) instead of an API key.
//
// Two workarounds are needed:
//  1. anthropic.NewClient always calls DefaultClientOptions() which reads
//     ANTHROPIC_API_KEY from the environment and sets X-Api-Key. We delete
//     that header so the API only sees the Authorization: Bearer header.
//  2. Anthropic's Messages API requires the beta header
//     "anthropic-beta: oauth-2025-04-20" to accept OAuth Bearer tokens.
func NewAnthropicClientWithOAuth(token string) *AnthropicClient {
	client := anthropic.NewClient(
		option.WithAuthToken(token),
		option.WithHeaderDel("X-Api-Key"),
		option.WithHeader("anthropic-beta", "oauth-2025-04-20"),
	)
	return &AnthropicClient{
		apiKey: token,
		client: client,
		model:  defaultAnthropicModel,
	}
}

func (c *AnthropicClient) Chat(ctx context.Context, req Request) (string, error) {
	if c.apiKey == "" {
		return "", ErrInvalidAPIKey
	}

	params := c.toAnthropicRequest(req)
	resp, err := c.client.Messages.New(ctx, params)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", ErrContextCanceled
		}
		return "", err
	}

	var out strings.Builder
	for _, block := range resp.Content {
		if block.Type == "text" {
			out.WriteString(block.AsText().Text)
		}
	}

	return out.String(), nil
}

func (c *AnthropicClient) ChatStream(ctx context.Context, req Request) (Stream, error) {
	if c.apiKey == "" {
		return nil, ErrInvalidAPIKey
	}

	ctx, cancel := context.WithCancel(ctx)
	stream := c.client.Messages.NewStreaming(ctx, c.toAnthropicRequest(req))
	resCh := make(chan anthropicResult)

	go func() {
		defer close(resCh)
		defer stream.Close()

		contentByIndex := make(map[int64]string)

		for stream.Next() {
			event := stream.Current()

			switch event.Type {
			case "content_block_start":
				start := event.AsContentBlockStart()
				if start.ContentBlock.Type != "text" {
					continue
				}
				text := start.ContentBlock.AsText().Text
				contentByIndex[start.Index] = text
				if text == "" {
					continue
				}
				select {
				case <-ctx.Done():
					return
				case resCh <- anthropicResult{chunk: Chunk{Text: text}}:
				}

			case "content_block_delta":
				delta := event.AsContentBlockDelta()
				if delta.Delta.Type != "text_delta" {
					continue
				}
				text := delta.Delta.AsTextDelta().Text
				if text == "" {
					continue
				}
				contentByIndex[delta.Index] += text
				select {
				case <-ctx.Done():
					return
				case resCh <- anthropicResult{chunk: Chunk{Text: text}}:
				}

			case "message_stop":
				select {
				case <-ctx.Done():
					return
				case resCh <- anthropicResult{chunk: Chunk{Done: true}}:
				}
			}
		}

		if err := stream.Err(); err != nil {
			if errors.Is(err, context.Canceled) {
				err = ErrContextCanceled
			}
			select {
			case <-ctx.Done():
				return
			case resCh <- anthropicResult{err: err}:
			}
		}
	}()

	return &anthropicStream{
		cancel: cancel,
		ch:     resCh,
	}, nil
}

func (c *AnthropicClient) Provider() Provider {
	return ProviderAnthropic
}

func (c *AnthropicClient) Model() string {
	return c.model
}

func (c *AnthropicClient) toAnthropicRequest(req Request) anthropic.MessageNewParams {
	model := req.Model
	if model == "" {
		model = c.model
	}

	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultAnthropicMaxTokens
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: int64(maxTokens),
	}

	messages := make([]anthropic.MessageParam, 0, len(req.Messages))
	system := make([]anthropic.TextBlockParam, 0, 1)

	for _, msg := range req.Messages {
		if msg.Role == "system" {
			system = append(system, anthropic.TextBlockParam{Text: msg.Content})
			continue
		}

		block := anthropic.ContentBlockParamUnion{
			OfText: &anthropic.TextBlockParam{Text: msg.Content},
		}

		role := anthropic.MessageParamRoleUser
		if msg.Role == "assistant" {
			role = anthropic.MessageParamRoleAssistant
		}

		messages = append(messages, anthropic.MessageParam{
			Role:    role,
			Content: []anthropic.ContentBlockParamUnion{block},
		})
	}

	params.Messages = messages
	params.System = system

	if req.Temperature > 0 {
		params.Temperature = anthropic.Float(req.Temperature)
	}

	return params
}

type anthropicResult struct {
	chunk Chunk
	err   error
}

type anthropicStream struct {
	mu      sync.Mutex
	cancel  context.CancelFunc
	ch      <-chan anthropicResult
	current Chunk
	err     error
	closed  bool
}

func (s *anthropicStream) Next() bool {
	result, ok := <-s.ch
	if !ok {
		return false
	}
	if result.err != nil {
		s.err = result.err
		return false
	}
	s.current = result.chunk
	return true
}

func (s *anthropicStream) Current() (Chunk, error) {
	return s.current, nil
}

func (s *anthropicStream) Err() error {
	return s.err
}

func (s *anthropicStream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrStreamClosed
	}
	s.closed = true
	s.cancel()
	return nil
}
