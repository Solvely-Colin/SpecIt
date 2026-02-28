package interview

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/Solvely-Colin/specit/internal/ai"
	"gopkg.in/yaml.v3"
)

var (
	specPatchBlockRe = regexp.MustCompile("(?s)SPEC_PATCH:\\s*```(?:yaml)?\\s*(.*?)\\s*```")
	memoryBlockRe    = regexp.MustCompile("(?s)MEMORY_UPDATE:\\s*```(?:yaml)?\\s*(.*?)\\s*```")
)

type Extractor struct {
	client ai.Client
}

func NewExtractor(client ai.Client) *Extractor {
	return &Extractor{client: client}
}

func (e *Extractor) ExtractSection(ctx context.Context, state *InterviewState) (*SpecPatch, *MemoryUpdate, error) {
	if e == nil || e.client == nil {
		return nil, nil, fmt.Errorf("extractor client not configured")
	}
	if state == nil {
		return nil, nil, fmt.Errorf("nil interview state")
	}

	specYAML, err := yaml.Marshal(state.Spec)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal current spec: %w", err)
	}

	transcript := renderSectionTranscript(state.Transcript, state.Section)
	userPrompt := fmt.Sprintf(
		"SECTION: %s\n\nSECTION TRANSCRIPT:\n%s\n\nCURRENT SPEC:\n```yaml\n%s\n```",
		state.Section,
		transcript,
		strings.TrimSpace(string(specYAML)),
	)

	resp, err := e.client.Chat(ctx, ai.Request{
		Model: e.client.Model(),
		Messages: []ai.Message{
			{Role: "system", Content: ExtractorSystemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Stream: false,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("extract section: %w", err)
	}

	patchYAML, memoryYAML, err := splitExtractionBlocks(resp)
	if err != nil {
		return nil, nil, err
	}

	patch, err := ParsePatch(patchYAML)
	if err != nil {
		return nil, nil, err
	}

	var mem MemoryUpdate
	if err := yaml.Unmarshal([]byte(memoryYAML), &mem); err != nil {
		return nil, nil, fmt.Errorf("parse memory update yaml: %w", err)
	}

	return patch, &mem, nil
}

func splitExtractionBlocks(raw string) (string, string, error) {
	patchMatch := specPatchBlockRe.FindStringSubmatch(raw)
	if len(patchMatch) < 2 {
		return "", "", fmt.Errorf("extractor response missing SPEC_PATCH yaml block")
	}
	memoryMatch := memoryBlockRe.FindStringSubmatch(raw)
	if len(memoryMatch) < 2 {
		return "", "", fmt.Errorf("extractor response missing MEMORY_UPDATE yaml block")
	}

	return strings.TrimSpace(patchMatch[1]), strings.TrimSpace(memoryMatch[1]), nil
}

func renderSectionTranscript(transcript []Turn, section SectionID) string {
	lines := make([]string, 0, len(transcript))
	for _, turn := range transcript {
		if turn.Section != section {
			continue
		}
		role := strings.ToUpper(turn.Role)
		if role == "" {
			role = "USER"
		}
		lines = append(lines, role+": "+turn.Text)
	}
	if len(lines) == 0 {
		return "(no transcript for this section)"
	}
	return strings.Join(lines, "\n")
}
