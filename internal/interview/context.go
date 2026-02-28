package interview

import (
	"fmt"
	"strings"

	"github.com/Solvely-Colin/specit/internal/spec"

	"gopkg.in/yaml.v3"
)

type ContextBundle struct {
	SystemPrompt string
	UserMessage  string
}

func BuildContext(card *SectionCard, state *InterviewState) ContextBundle {
	if state == nil {
		return ContextBundle{SystemPrompt: MasterSystemPrompt, UserMessage: ""}
	}

	parts := make([]string, 0, 5)
	if card != nil {
		parts = append(parts, renderCardContext(*card))
	}
	parts = append(parts, renderSpecDigest(state, card))

	if state.Detected != nil {
		parts = append(parts, "DETECTED IN CODEBASE:\n"+state.Detected.Summary())
	}

	memory := state.Memory.Render()
	if memory != "" {
		parts = append(parts, memory)
	}

	parts = append(parts, renderTranscriptTail(state.Transcript, 8))

	return ContextBundle{
		SystemPrompt: MasterSystemPrompt,
		UserMessage:  strings.Join(parts, "\n\n"),
	}
}

func renderCardContext(card SectionCard) string {
	goals := "none"
	if len(card.Goals) > 0 {
		goals = strings.Join(card.Goals, "; ")
	}
	required := "none"
	if len(card.RequiredFields) > 0 {
		required = strings.Join(card.RequiredFields, ", ")
	}

	return fmt.Sprintf(
		"CURRENT SECTION: %s\nGOALS: %s\nREQUIRED FIELDS: %s\nSTOP WHEN: %s\nTONE: %s",
		card.Title,
		goals,
		required,
		card.StopWhen,
		card.Tone,
	)
}

func renderSpecDigest(state *InterviewState, card *SectionCard) string {
	b, err := yaml.Marshal(state.Spec)
	if err != nil {
		b = []byte("version: 1.0\n")
	}

	missing := state.Signals.MissingFields
	if card != nil {
		missing = missingRequiredForCard(state.Spec, *card)
	}
	missingText := "none"
	if len(missing) > 0 {
		missingText = strings.Join(missing, ", ")
	}

	return "SPEC SO FAR:\n" + strings.TrimSpace(string(b)) + "\nMISSING FIELDS: " + missingText
}

func missingRequiredForCard(currentSpec *spec.Spec, card SectionCard) []string {
	if currentSpec == nil {
		return append([]string(nil), card.RequiredFields...)
	}

	out := make([]string, 0, len(card.RequiredFields))
	for _, path := range card.RequiredFields {
		if !isSpecFieldPopulated(currentSpec, path) {
			out = append(out, path)
		}
	}
	return out
}

func renderTranscriptTail(transcript []Turn, limit int) string {
	if len(transcript) == 0 {
		return "RECENT CONVERSATION:\n(none yet)"
	}
	if limit <= 0 {
		limit = 8
	}
	start := 0
	if len(transcript) > limit {
		start = len(transcript) - limit
	}

	lines := make([]string, 0, len(transcript[start:]))
	for _, turn := range transcript[start:] {
		role := strings.ToUpper(turn.Role)
		if role == "" {
			role = "USER"
		}
		lines = append(lines, role+": "+turn.Text)
	}

	return "RECENT CONVERSATION:\n" + strings.Join(lines, "\n")
}
