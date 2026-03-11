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

	parts := make([]string, 0, 8)
	if card != nil {
		parts = append(parts, renderCardContext(*card))
	}
	if card != nil && state.Signals.TurnsInSection == 0 && len(state.Transcript) > 0 {
		parts = append(parts, "SECTION_JUST_CHANGED: true\nBridge naturally from the previous topic. Reference something from earlier sections to make the transition feel seamless.")
	}
	parts = append(parts, renderSpecDigest(state, card))
	if planner := BuildQuestionPlanner(card, state); planner != "" {
		parts = append(parts, planner)
	}

	if state.Detected != nil {
		parts = append(parts, "DETECTED IN CODEBASE:\n"+state.Detected.Summary())
	}

	memory := state.Memory.Render()
	if memory != "" {
		parts = append(parts, memory)
	}

	parts = append(parts, renderTranscriptForContext(state.Transcript, state.Section, 4))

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

	minTurns := card.MinTurns
	if minTurns <= 0 {
		minTurns = 1
	}

	base := fmt.Sprintf(
		"CURRENT SECTION: %s\nGOALS: %s\nREQUIRED FIELDS: %s\nSTOP WHEN: %s\nTONE: %s\nMIN TURNS: %d",
		card.Title,
		goals,
		required,
		card.StopWhen,
		card.Tone,
		minTurns,
	)

	return base
}

func renderSpecDigest(state *InterviewState, card *SectionCard) string {
	b, err := yaml.Marshal(state.Spec)
	if err != nil {
		b = []byte("version: 1.0\n")
	}

	missing := append([]string(nil), state.Signals.MissingFields...)
	// For a fresh section, bootstrap missing fields from spec.
	if len(missing) == 0 && card != nil && state.Signals.TurnsInSection == 0 {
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

// renderTranscriptForContext shows ALL turns from the current section plus the
// last `priorLimit` turns from earlier sections, giving the AI full context for
// the active section without losing important cross-section references.
func renderTranscriptForContext(transcript []Turn, currentSection SectionID, priorLimit int) string {
	if len(transcript) == 0 {
		return "RECENT CONVERSATION:\n(none yet)"
	}
	if priorLimit <= 0 {
		priorLimit = 4
	}

	// Collect all current-section turns and the tail of prior-section turns.
	var priorTurns []Turn
	var currentTurns []Turn
	for _, turn := range transcript {
		if currentSection != "" && turn.Section == currentSection {
			currentTurns = append(currentTurns, turn)
		} else {
			priorTurns = append(priorTurns, turn)
		}
	}

	// Take only the last N prior turns.
	if len(priorTurns) > priorLimit {
		priorTurns = priorTurns[len(priorTurns)-priorLimit:]
	}

	lines := make([]string, 0, len(priorTurns)+len(currentTurns)+2)
	if len(priorTurns) > 0 {
		lines = append(lines, "(earlier sections)")
		for _, turn := range priorTurns {
			role := strings.ToUpper(turn.Role)
			if role == "" {
				role = "USER"
			}
			lines = append(lines, role+": "+turn.Text)
		}
		lines = append(lines, "(current section)")
	}
	for _, turn := range currentTurns {
		role := strings.ToUpper(turn.Role)
		if role == "" {
			role = "USER"
		}
		lines = append(lines, role+": "+turn.Text)
	}

	return "RECENT CONVERSATION:\n" + strings.Join(lines, "\n")
}
