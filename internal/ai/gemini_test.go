package ai

import (
	"encoding/json"
	"testing"
)

func TestGeminiRequestBodyMapsSystemAndConversation(t *testing.T) {
	client := NewGeminiClient("token", "project")
	body, err := client.requestBody(Request{
		Model:       "",
		MaxTokens:   256,
		Temperature: 0.4,
		Messages: []Message{
			{Role: "system", Content: "You are precise."},
			{Role: "user", Content: "Question"},
			{Role: "assistant", Content: "Answer"},
		},
	})
	if err != nil {
		t.Fatalf("requestBody: %v", err)
	}

	var payload geminiGenerateContentRequest
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	if payload.SystemInstruction == nil || len(payload.SystemInstruction.Parts) != 1 {
		t.Fatalf("expected system instruction, got %+v", payload.SystemInstruction)
	}
	if got := payload.SystemInstruction.Parts[0].Text; got != "You are precise." {
		t.Fatalf("unexpected system instruction text %q", got)
	}
	if len(payload.Contents) != 2 {
		t.Fatalf("expected 2 content messages, got %d", len(payload.Contents))
	}
	if payload.Contents[0].Role != "user" || payload.Contents[1].Role != "model" {
		t.Fatalf("unexpected content roles: %+v", payload.Contents)
	}
	if payload.GenerationConfig == nil || payload.GenerationConfig.MaxOutputTokens != 256 {
		t.Fatalf("unexpected generation config: %+v", payload.GenerationConfig)
	}
}

func TestGeminiResponseTextAndDone(t *testing.T) {
	resp := geminiGenerateContentResponse{
		Candidates: []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
			FinishReason string `json:"finishReason"`
		}{
			{
				Content: struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				}{
					Parts: []struct {
						Text string `json:"text"`
					}{
						{Text: "Hello"},
						{Text: " world"},
					},
				},
				FinishReason: "STOP",
			},
		},
	}

	if got := resp.Text(); got != "Hello world" {
		t.Fatalf("unexpected text %q", got)
	}
	if !resp.Done() {
		t.Fatal("expected response to be done")
	}
}
