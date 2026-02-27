package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	defaultOllamaModel   = "llama3.2"
	defaultOllamaBaseURL = "http://localhost:11434"
)

type OllamaClient struct {
	httpClient *http.Client
	baseURL    string
	model      string
}

func NewOllamaClient(baseURL string) *OllamaClient {
	if baseURL == "" {
		baseURL = defaultOllamaBaseURL
	}

	return &OllamaClient{
		httpClient: &http.Client{Timeout: 2 * time.Minute},
		baseURL:    strings.TrimRight(baseURL, "/"),
		model:      defaultOllamaModel,
	}
}

func (c *OllamaClient) Chat(ctx context.Context, req Request) (string, error) {
	body, err := c.chatRequestBody(req, false)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.chatURL(), bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", ErrContextCanceled
		}
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		data, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama chat request failed: %s", strings.TrimSpace(string(data)))
	}

	var out ollamaChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if out.Error != "" {
		return "", errors.New(out.Error)
	}

	return out.Message.Content, nil
}

func (c *OllamaClient) ChatStream(ctx context.Context, req Request) (Stream, error) {
	body, err := c.chatRequestBody(req, true)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(ctx)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.chatURL(), bytes.NewReader(body))
	if err != nil {
		cancel()
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		cancel()
		if errors.Is(err, context.Canceled) {
			return nil, ErrContextCanceled
		}
		return nil, err
	}

	if resp.StatusCode >= http.StatusBadRequest {
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		cancel()
		return nil, fmt.Errorf("ollama streaming request failed: %s", strings.TrimSpace(string(data)))
	}

	resCh := make(chan ollamaResult)

	go func() {
		defer close(resCh)
		defer resp.Body.Close()

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

		for scanner.Scan() {
			line := scanner.Bytes()
			if len(bytes.TrimSpace(line)) == 0 {
				continue
			}

			var event ollamaChatResponse
			if err := json.Unmarshal(line, &event); err != nil {
				select {
				case <-ctx.Done():
					return
				case resCh <- ollamaResult{err: err}:
				}
				return
			}
			if event.Error != "" {
				select {
				case <-ctx.Done():
					return
				case resCh <- ollamaResult{err: errors.New(event.Error)}:
				}
				return
			}

			chunk := Chunk{Text: event.Message.Content, Done: event.Done}
			if chunk.Text == "" && !chunk.Done {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case resCh <- ollamaResult{chunk: chunk}:
			}

			if event.Done {
				return
			}
		}

		if err := scanner.Err(); err != nil {
			if errors.Is(err, context.Canceled) {
				err = ErrContextCanceled
			}
			select {
			case <-ctx.Done():
				return
			case resCh <- ollamaResult{err: err}:
			}
		}
	}()

	return &ollamaStream{cancel: cancel, ch: resCh}, nil
}

func (c *OllamaClient) Provider() Provider {
	return ProviderOllama
}

func (c *OllamaClient) Model() string {
	return c.model
}

func (c *OllamaClient) chatURL() string {
	return c.baseURL + "/api/chat"
}

func (c *OllamaClient) chatRequestBody(req Request, stream bool) ([]byte, error) {
	model := req.Model
	if model == "" {
		model = c.model
	}

	payload := ollamaChatRequest{
		Model:    model,
		Messages: req.Messages,
		Stream:   stream,
	}

	if req.Temperature > 0 {
		payload.Options = &ollamaOptions{Temperature: req.Temperature}
	}

	return json.Marshal(payload)
}

type ollamaChatRequest struct {
	Model    string         `json:"model"`
	Messages []Message      `json:"messages"`
	Stream   bool           `json:"stream"`
	Options  *ollamaOptions `json:"options,omitempty"`
}

type ollamaOptions struct {
	Temperature float64 `json:"temperature,omitempty"`
}

type ollamaChatResponse struct {
	Message Message `json:"message"`
	Done    bool    `json:"done"`
	Error   string  `json:"error"`
}

type ollamaResult struct {
	chunk Chunk
	err   error
}

type ollamaStream struct {
	mu      sync.Mutex
	cancel  context.CancelFunc
	ch      <-chan ollamaResult
	current Chunk
	err     error
	closed  bool
}

func (s *ollamaStream) Next() bool {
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

func (s *ollamaStream) Current() (Chunk, error) {
	return s.current, nil
}

func (s *ollamaStream) Err() error {
	return s.err
}

func (s *ollamaStream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrStreamClosed
	}
	s.closed = true
	s.cancel()
	return nil
}
