package ai

import (
	"context"
	"net/http"
	"os"
	"time"
)

func DetectProviders(ctx context.Context) []DetectedProvider {
	providers := make([]DetectedProvider, 0, 3)

	if os.Getenv("OPENAI_API_KEY") != "" {
		providers = append(providers, DetectedProvider{
			Provider: ProviderOpenAI,
			Source:   "OPENAI_API_KEY env var",
			Models:   []string{defaultOpenAIModel},
		})
	}

	if os.Getenv("ANTHROPIC_API_KEY") != "" {
		providers = append(providers, DetectedProvider{
			Provider: ProviderAnthropic,
			Source:   "ANTHROPIC_API_KEY env var",
			Models:   []string{defaultAnthropicModel},
		})
	}

	if ollamaAvailable(ctx, defaultOllamaBaseURL) {
		providers = append(providers, DetectedProvider{
			Provider: ProviderOllama,
			Source:   "local Ollama service",
			Models:   []string{defaultOllamaModel},
		})
	}

	return providers
}

func ollamaAvailable(ctx context.Context, baseURL string) bool {
	reqCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, baseURL+"/api/tags", nil)
	if err != nil {
		return false
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusBadRequest
}
