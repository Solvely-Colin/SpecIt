package ui

import (
	"testing"

	"github.com/Solvely-Colin/specit/internal/ai"
)

func TestProviderAvailabilityAcceptsGeminiOAuth(t *testing.T) {
	available, reason := providerAvailability(ai.DetectedProvider{Provider: ai.ProviderGeminiCLI, APIKey: "token"})
	if !available {
		t.Fatalf("expected Gemini provider to be available, got reason %q", reason)
	}
	if reason != "" {
		t.Fatalf("expected no Gemini unavailability reason, got %q", reason)
	}
}

func TestProviderAvailabilityRejectsCopilotWithoutBaseURL(t *testing.T) {
	available, reason := providerAvailability(ai.DetectedProvider{Provider: ai.ProviderCopilot, APIKey: "token"})
	if available {
		t.Fatal("expected Copilot without base URL to be unavailable")
	}
	if reason == "" {
		t.Fatal("expected Copilot unavailability reason")
	}
}

func TestProviderAvailabilityAcceptsCopilotWithEndpoint(t *testing.T) {
	available, reason := providerAvailability(ai.DetectedProvider{
		Provider: ai.ProviderCopilot,
		APIKey:   "token",
		BaseURL:  "https://example.test/v1",
	})
	if !available {
		t.Fatalf("expected Copilot with base URL to be available, got reason %q", reason)
	}
}
