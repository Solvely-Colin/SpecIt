package auth

import "time"

type ProviderID string

const (
	ProviderAnthropic   ProviderID = "anthropic"
	ProviderCopilot     ProviderID = "github-copilot"
	ProviderGeminiCLI   ProviderID = "google-gemini-cli"
	ProviderOpenAICodex ProviderID = "openai-codex"
)

type Credential struct {
	Refresh       string `json:"refresh"`
	Access        string `json:"access"`
	Expires       int64  `json:"expires"`
	ProjectID     string `json:"projectId,omitempty"`
	AccountID     string `json:"accountId,omitempty"`
	BaseURL       string `json:"baseUrl,omitempty"`
	EnterpriseURL string `json:"enterpriseUrl,omitempty"`
}

func (c Credential) IsExpired() bool {
	if c.Expires <= 0 {
		return true
	}
	nowMillis := time.Now().UnixMilli()
	return nowMillis >= c.Expires-60_000
}

type AuthResult struct {
	ProviderID ProviderID
	Credential Credential
	APIKey     string
	BaseURL    string
}

type OAuthProvider interface {
	ID() ProviderID
	DisplayName() string
	Login() (*AuthResult, error)
	Refresh(cred Credential) (*AuthResult, error)
}

func AllProviders() []OAuthProvider {
	return []OAuthProvider{
		AnthropicProvider{},
		CopilotProvider{},
		GeminiProvider{},
		OpenAICodexProvider{},
	}
}
