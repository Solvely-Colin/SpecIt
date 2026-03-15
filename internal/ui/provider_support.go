package ui

import (
	"strings"

	"github.com/Solvely-Colin/specit/internal/ai"
)

func providerAvailability(provider ai.DetectedProvider) (bool, string) {
	switch provider.Provider {
	case ai.ProviderCopilot:
		if strings.TrimSpace(provider.APIKey) == "" {
			return false, "Detected, but the Copilot session token is unavailable."
		}
		if strings.TrimSpace(provider.BaseURL) == "" {
			return false, "Detected, but the Copilot chat endpoint is not configured yet."
		}
	}
	return true, ""
}
