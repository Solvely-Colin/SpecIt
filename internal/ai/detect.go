package ai

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/Solvely-Colin/specit/internal/auth"
)

// DetectProviders checks the system for available AI providers by inspecting
// environment variables and stored OAuth credentials. API-key providers are
// listed first, then OAuth providers.
func DetectProviders(ctx context.Context) []DetectedProvider {
	providers := make([]DetectedProvider, 0, 6)

	// ----- API key based providers -----

	if key := os.Getenv("OPENAI_API_KEY"); key != "" {
		providers = append(providers, DetectedProvider{
			Provider: ProviderOpenAI,
			Source:   "OPENAI_API_KEY env var",
			Models:   []string{defaultOpenAIModel},
			AuthType: "api_key",
			APIKey:   key,
		})
	}

	if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
		providers = append(providers, DetectedProvider{
			Provider: ProviderAnthropic,
			Source:   "ANTHROPIC_API_KEY env var",
			Models:   []string{defaultAnthropicModel},
			AuthType: "api_key",
			APIKey:   key,
		})
	}

	if ollamaAvailable(ctx, defaultOllamaBaseURL) {
		providers = append(providers, DetectedProvider{
			Provider: ProviderOllama,
			Source:   "local Ollama service",
			Models:   []string{defaultOllamaModel},
			AuthType: "api_key",
		})
	}

	// ----- OAuth based providers -----

	oauthProviders := detectOAuthProviders()
	providers = append(providers, oauthProviders...)

	return providers
}

// detectOAuthProviders checks the credential store for valid OAuth tokens.
// If a token is expired but a refresh token is available, it will attempt to
// auto-refresh the token and update the store.
func detectOAuthProviders() []DetectedProvider {
	store, err := auth.NewStore()
	if err != nil {
		return nil
	}

	creds, err := store.ListAll()
	if err != nil {
		return nil
	}

	var providers []DetectedProvider

	for id, cred := range creds {
		if cred.Access == "" && cred.Refresh == "" {
			continue
		}

		// Auto-refresh expired tokens.
		if cred.IsExpired() && cred.Refresh != "" {
			refreshed := refreshCredential(id, cred, store)
			if refreshed == nil {
				continue
			}
			cred = *refreshed
		} else if cred.IsExpired() {
			// Expired with no refresh token — skip.
			continue
		}

		p := DetectedProvider{
			AuthType:  "oauth",
			AccountID: cred.AccountID,
			ProjectID: firstNonEmpty(cred.ProjectID, os.Getenv("GOOGLE_CLOUD_PROJECT"), os.Getenv("GCLOUD_PROJECT"), os.Getenv("GCP_PROJECT")),
		}

		switch id {
		case auth.ProviderAnthropic:
			p.Provider = ProviderAnthropic
			p.Source = "OAuth token"
			p.Models = []string{defaultAnthropicModel}
			p.APIKey = cred.Access

		case auth.ProviderCopilot:
			p.Provider = ProviderCopilot
			p.Source = "OAuth token"
			p.Models = []string{"gpt-4o"}
			p.APIKey = cred.Access
			p.BaseURL = cred.BaseURL

		case auth.ProviderGeminiCLI:
			p.Provider = ProviderGeminiCLI
			p.Source = "OAuth token"
			p.Models = []string{defaultGeminiModel}
			p.APIKey = cred.Access

		case auth.ProviderOpenAICodex:
			p.Provider = ProviderOpenAICodex
			p.Source = "OAuth token"
			p.Models = []string{"gpt-4o"}
			p.APIKey = cred.Access
			p.AccountID = cred.AccountID

		default:
			continue
		}

		providers = append(providers, p)
	}

	return providers
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// refreshCredential attempts to refresh an expired OAuth credential.
// On success, it saves the new credential to the store and returns it.
// On failure, it returns nil.
func refreshCredential(id auth.ProviderID, cred auth.Credential, store *auth.Store) *auth.Credential {
	var provider auth.OAuthProvider
	for _, p := range auth.AllProviders() {
		if p.ID() == id {
			provider = p
			break
		}
	}
	if provider == nil {
		return nil
	}

	result, err := provider.Refresh(cred)
	if err != nil {
		return nil
	}

	// Persist the refreshed credential.
	_ = store.Save(id, result.Credential)
	return &result.Credential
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
