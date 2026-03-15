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
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultGeminiModel   = "gemini-2.5-flash"
	defaultGeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"
)

type GeminiClient struct {
	httpClient *http.Client
	token      string
	projectID  string
	baseURL    string
	model      string
}

func NewGeminiClient(token, projectID string) *GeminiClient {
	return &GeminiClient{
		httpClient: &http.Client{Timeout: 2 * time.Minute},
		token:      token,
		projectID:  strings.TrimSpace(projectID),
		baseURL:    defaultGeminiBaseURL,
		model:      defaultGeminiModel,
	}
}

func (c *GeminiClient) Chat(ctx context.Context, req Request) (string, error) {
	if strings.TrimSpace(c.token) == "" {
		return "", ErrInvalidAPIKey
	}

	body, err := c.requestBody(req)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.generateURL(req.Model), bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	c.applyHeaders(httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", ErrContextCanceled
		}
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return "", geminiAPIError(resp.Body, resp.Status)
	}

	var out geminiGenerateContentResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if out.Error != nil && strings.TrimSpace(out.Error.Message) != "" {
		return "", errors.New(strings.TrimSpace(out.Error.Message))
	}

	return out.Text(), nil
}

func (c *GeminiClient) ChatStream(ctx context.Context, req Request) (Stream, error) {
	if strings.TrimSpace(c.token) == "" {
		return nil, ErrInvalidAPIKey
	}

	body, err := c.requestBody(req)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(ctx)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.streamURL(req.Model), bytes.NewReader(body))
	if err != nil {
		cancel()
		return nil, err
	}
	c.applyHeaders(httpReq)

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
		cancel()
		return nil, geminiAPIError(resp.Body, resp.Status)
	}

	resCh := make(chan geminiResult)

	go func() {
		defer close(resCh)
		defer resp.Body.Close()

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, ":") {
				continue
			}
			if !strings.HasPrefix(line, "data:") {
				continue
			}

			payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if payload == "" {
				continue
			}
			if payload == "[DONE]" {
				select {
				case <-ctx.Done():
					return
				case resCh <- geminiResult{chunk: Chunk{Done: true}}:
				}
				return
			}

			var event geminiGenerateContentResponse
			if err := json.Unmarshal([]byte(payload), &event); err != nil {
				select {
				case <-ctx.Done():
					return
				case resCh <- geminiResult{err: err}:
				}
				return
			}
			if event.Error != nil && strings.TrimSpace(event.Error.Message) != "" {
				select {
				case <-ctx.Done():
					return
				case resCh <- geminiResult{err: errors.New(strings.TrimSpace(event.Error.Message))}:
				}
				return
			}

			text := event.Text()
			if text != "" {
				select {
				case <-ctx.Done():
					return
				case resCh <- geminiResult{chunk: Chunk{Text: text}}:
				}
			}

			if event.Done() {
				select {
				case <-ctx.Done():
					return
				case resCh <- geminiResult{chunk: Chunk{Done: true}}:
				}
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
			case resCh <- geminiResult{err: err}:
			}
			return
		}

		select {
		case <-ctx.Done():
			return
		case resCh <- geminiResult{chunk: Chunk{Done: true}}:
		}
	}()

	return &geminiStream{cancel: cancel, ch: resCh}, nil
}

func (c *GeminiClient) Provider() Provider {
	return ProviderGeminiCLI
}

func (c *GeminiClient) Model() string {
	return c.model
}

func (c *GeminiClient) requestBody(req Request) ([]byte, error) {
	payload := geminiGenerateContentRequest{
		Contents: contentsFromMessages(req.Messages),
	}

	systemInstruction := systemInstructionFromMessages(req.Messages)
	if systemInstruction != nil {
		payload.SystemInstruction = systemInstruction
	}

	config := &geminiGenerationConfig{}
	if req.MaxTokens > 0 {
		config.MaxOutputTokens = req.MaxTokens
	}
	if req.Temperature > 0 {
		config.Temperature = &req.Temperature
	}
	if config.MaxOutputTokens > 0 || config.Temperature != nil {
		payload.GenerationConfig = config
	}

	return json.Marshal(payload)
}

func (c *GeminiClient) applyHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	if c.projectID != "" {
		req.Header.Set("x-goog-user-project", c.projectID)
	}
}

func (c *GeminiClient) generateURL(model string) string {
	return c.baseURL + "/models/" + url.PathEscape(c.modelName(model)) + ":generateContent"
}

func (c *GeminiClient) streamURL(model string) string {
	return c.baseURL + "/models/" + url.PathEscape(c.modelName(model)) + ":streamGenerateContent?alt=sse"
}

func (c *GeminiClient) modelName(model string) string {
	model = strings.TrimSpace(model)
	if model == "" {
		return c.model
	}
	return model
}

func systemInstructionFromMessages(messages []Message) *geminiContent {
	parts := make([]geminiPart, 0, 1)
	for _, msg := range messages {
		if msg.Role != "system" {
			continue
		}
		text := strings.TrimSpace(msg.Content)
		if text == "" {
			continue
		}
		parts = append(parts, geminiPart{Text: text})
	}
	if len(parts) == 0 {
		return nil
	}
	return &geminiContent{Parts: parts}
}

func contentsFromMessages(messages []Message) []geminiContent {
	contents := make([]geminiContent, 0, len(messages))
	for _, msg := range messages {
		if msg.Role == "system" {
			continue
		}
		text := strings.TrimSpace(msg.Content)
		if text == "" {
			continue
		}
		role := "user"
		if msg.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, geminiContent{
			Role:  role,
			Parts: []geminiPart{{Text: text}},
		})
	}
	if len(contents) == 0 {
		return []geminiContent{{Role: "user", Parts: []geminiPart{{Text: ""}}}}
	}
	return contents
}

func geminiAPIError(body io.Reader, fallback string) error {
	data, _ := io.ReadAll(body)
	var parsed geminiGenerateContentResponse
	if err := json.Unmarshal(data, &parsed); err == nil && parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
		return errors.New(strings.TrimSpace(parsed.Error.Message))
	}

	text := strings.TrimSpace(string(data))
	if text == "" {
		text = strings.TrimSpace(fallback)
	}
	return fmt.Errorf("gemini request failed: %s", text)
}

type geminiGenerateContentRequest struct {
	SystemInstruction *geminiContent          `json:"system_instruction,omitempty"`
	Contents          []geminiContent         `json:"contents"`
	GenerationConfig  *geminiGenerationConfig `json:"generationConfig,omitempty"`
}

type geminiGenerationConfig struct {
	MaxOutputTokens int      `json:"maxOutputTokens,omitempty"`
	Temperature     *float64 `json:"temperature,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text,omitempty"`
}

type geminiGenerateContentResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (r geminiGenerateContentResponse) Text() string {
	var out strings.Builder
	for _, candidate := range r.Candidates {
		for _, part := range candidate.Content.Parts {
			if part.Text == "" {
				continue
			}
			out.WriteString(part.Text)
		}
	}
	return out.String()
}

func (r geminiGenerateContentResponse) Done() bool {
	for _, candidate := range r.Candidates {
		if candidate.FinishReason != "" {
			return true
		}
	}
	return false
}

type geminiResult struct {
	chunk Chunk
	err   error
}

type geminiStream struct {
	mu      sync.Mutex
	cancel  context.CancelFunc
	ch      <-chan geminiResult
	current Chunk
	err     error
	closed  bool
}

func (s *geminiStream) Next() bool {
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

func (s *geminiStream) Current() (Chunk, error) {
	return s.current, nil
}

func (s *geminiStream) Err() error {
	return s.err
}

func (s *geminiStream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrStreamClosed
	}
	s.closed = true
	s.cancel()
	return nil
}
