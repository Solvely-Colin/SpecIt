package ai

import (
	"context"
	"errors"
	"sync"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/shared"
)

const defaultOpenAIModel = "gpt-4o"

type OpenAIClient struct {
	apiKey string
	client openai.Client
	model  string
}

func NewOpenAIClient(apiKey string) *OpenAIClient {
	client := openai.NewClient(option.WithAPIKey(apiKey))
	return &OpenAIClient{
		apiKey: apiKey,
		client: client,
		model:  defaultOpenAIModel,
	}
}

// NewOpenAIClientWithBaseURL creates an OpenAI client with a custom base URL.
// Used for OpenAI-compatible APIs like GitHub Copilot.
func NewOpenAIClientWithBaseURL(apiKey, baseURL string) *OpenAIClient {
	opts := []option.RequestOption{option.WithAPIKey(apiKey)}
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
	}
	client := openai.NewClient(opts...)
	return &OpenAIClient{
		apiKey: apiKey,
		client: client,
		model:  defaultOpenAIModel,
	}
}

func (c *OpenAIClient) Chat(ctx context.Context, req Request) (string, error) {
	if c.apiKey == "" {
		return "", ErrInvalidAPIKey
	}

	params := c.toOpenAIRequest(req)
	resp, err := c.client.Chat.Completions.New(ctx, params)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", ErrContextCanceled
		}
		return "", err
	}

	if len(resp.Choices) == 0 {
		return "", nil
	}

	return resp.Choices[0].Message.Content, nil
}

func (c *OpenAIClient) ChatStream(ctx context.Context, req Request) (Stream, error) {
	if c.apiKey == "" {
		return nil, ErrInvalidAPIKey
	}

	ctx, cancel := context.WithCancel(ctx)
	stream := c.client.Chat.Completions.NewStreaming(ctx, c.toOpenAIRequest(req))
	resCh := make(chan openAIResult)

	go func() {
		defer close(resCh)
		defer stream.Close()

		for stream.Next() {
			event := stream.Current()
			if len(event.Choices) == 0 {
				continue
			}

			choice := event.Choices[0]
			chunk := Chunk{
				Text: choice.Delta.Content,
				Done: choice.FinishReason != "",
			}

			if chunk.Text == "" && !chunk.Done {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case resCh <- openAIResult{chunk: chunk}:
			}
		}

		if err := stream.Err(); err != nil {
			if errors.Is(err, context.Canceled) {
				err = ErrContextCanceled
			}
			select {
			case <-ctx.Done():
				return
			case resCh <- openAIResult{err: err}:
			}
		}
	}()

	return &openAIStream{
		cancel: cancel,
		ch:     resCh,
	}, nil
}

func (c *OpenAIClient) Provider() Provider {
	return ProviderOpenAI
}

func (c *OpenAIClient) Model() string {
	return c.model
}

func (c *OpenAIClient) toOpenAIRequest(req Request) openai.ChatCompletionNewParams {
	model := req.Model
	if model == "" {
		model = c.model
	}

	messages := make([]openai.ChatCompletionMessageParamUnion, 0, len(req.Messages))
	for _, msg := range req.Messages {
		switch msg.Role {
		case "system":
			messages = append(messages, openai.SystemMessage(msg.Content))
		case "assistant":
			messages = append(messages, openai.AssistantMessage(msg.Content))
		default:
			messages = append(messages, openai.UserMessage(msg.Content))
		}
	}

	params := openai.ChatCompletionNewParams{
		Model:    shared.ChatModel(model),
		Messages: messages,
	}

	if req.MaxTokens > 0 {
		params.MaxTokens = openai.Int(int64(req.MaxTokens))
	}
	if req.Temperature > 0 {
		params.Temperature = openai.Float(req.Temperature)
	}

	return params
}

type openAIResult struct {
	chunk Chunk
	err   error
}

type openAIStream struct {
	mu      sync.Mutex
	cancel  context.CancelFunc
	ch      <-chan openAIResult
	current Chunk
	err     error
	closed  bool
}

func (s *openAIStream) Next() bool {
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

func (s *openAIStream) Current() (Chunk, error) {
	return s.current, nil
}

func (s *openAIStream) Err() error {
	return s.err
}

func (s *openAIStream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrStreamClosed
	}
	s.closed = true
	s.cancel()
	return nil
}
