package interview

import (
	"strings"
	"time"

	"github.com/Solvely-Colin/specit/internal/ai"
	"github.com/Solvely-Colin/specit/internal/detect"
	"github.com/Solvely-Colin/specit/internal/spec"
)

type SectionID string

const (
	SectionVision      SectionID = "vision"
	SectionStructure   SectionID = "structure"
	SectionConstraints SectionID = "constraints"
	SectionSynthesis   SectionID = "synthesis"
)

type DepthMode string

const (
	DepthBrief  DepthMode = "brief"
	DepthNormal DepthMode = "normal"
	DepthDeep   DepthMode = "deep"
)

type SectionCard struct {
	ID             SectionID
	Title          string
	Goals          []string
	RequiredFields []string
	MinTurns       int
	StopWhen       string
	Tone           string
	StarterQ       string
	MaxTurns       int
}

type Turn struct {
	Role      string
	Text      string
	Section   SectionID
	Timestamp time.Time
}

type Signals struct {
	Depth                 DepthMode
	AvgAnswerLen          int
	TurnsInSection        int
	MissingFields         []string
	LastAnswerQuality     string
	NeedsFollowUp         bool
	FollowUpReason        string
	AnswerNuggets         []string
	ConsecutiveShortCount int
}

type InterviewState struct {
	Spec       *spec.Spec
	Transcript []Turn
	Memory     Memory
	Section    SectionID
	SectionIdx int
	Signals    Signals
	Detected   *detect.DetectedStack
}

type Section struct {
	ID          SectionID
	Title       string
	Description string
	Required    bool
	Questions   []Question
}

type Question struct {
	ID       string
	Text     string
	Help     string
	Type     QuestionType
	Options  []string
	Required bool
}

type QuestionType string

const (
	QuestionFreeText QuestionType = "free_text"
	QuestionChoice   QuestionType = "choice"
	QuestionMulti    QuestionType = "multi_select"
	QuestionConfirm  QuestionType = "confirm"
)

type Answer struct {
	QuestionID string
	SectionID  SectionID
	Value      string
	Values     []string
}

type Engine struct {
	client           ai.Client
	cards            []SectionCard
	fallbackSections []Section
	answers          []Answer
	state            InterviewState
}

func New(client ai.Client, detected *detect.DetectedStack) *Engine {
	cards := SectionCards()
	state := InterviewState{
		Spec: &spec.Spec{
			Version: "1.0",
			Project: spec.Project{},
		},
		Section:    SectionVision,
		SectionIdx: 0,
		Signals:    Signals{Depth: DepthNormal},
		Detected:   detected,
		Memory: Memory{
			SummaryBySection: map[SectionID]string{},
			OpenThreads:      nil,
			Entities:         map[string]string{},
		},
	}
	if len(cards) > 0 {
		state.Section = cards[0].ID
		state.Signals.MissingFields = missingRequiredForCard(state.Spec, cards[0])
	}

	return &Engine{
		client:           client,
		cards:            cards,
		fallbackSections: DefaultSections(),
		state:            state,
	}
}

func (e *Engine) Client() ai.Client {
	return e.client
}

func (e *Engine) Sections() []Section {
	out := make([]Section, len(e.fallbackSections))
	copy(out, e.fallbackSections)
	return out
}

func SectionCards() []SectionCard {
	out := make([]SectionCard, len(sectionCards))
	copy(out, sectionCards)
	return out
}

func (e *Engine) SectionCards() []SectionCard {
	out := make([]SectionCard, len(e.cards))
	copy(out, e.cards)
	return out
}

func (e *Engine) CurrentCard() *SectionCard {
	if e.state.SectionIdx < 0 || e.state.SectionIdx >= len(e.cards) {
		return nil
	}
	card := e.cards[e.state.SectionIdx]
	return &card
}

func (e *Engine) CurrentCardIndex() int {
	return e.state.SectionIdx
}

func (e *Engine) TotalCards() int {
	return len(e.cards)
}

func (e *Engine) IsComplete() bool {
	return e.state.SectionIdx >= len(e.cards)
}

func (e *Engine) RecordTurn(role, text string) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return
	}

	e.state.Transcript = append(e.state.Transcript, Turn{
		Role:      role,
		Text:      trimmed,
		Section:   e.state.Section,
		Timestamp: time.Now(),
	})

	if role == "user" {
		total := 0
		count := 0
		for _, turn := range e.state.Transcript {
			if turn.Role != "user" {
				continue
			}
			total += len(strings.Fields(turn.Text))
			count++
		}
		if count > 0 {
			e.state.Signals.AvgAnswerLen = total / count
		}

		// Track consecutive short answers for fatigue/disengagement detection.
		wordCount := len(strings.Fields(trimmed))
		if wordCount <= 6 {
			e.state.Signals.ConsecutiveShortCount++
		} else {
			e.state.Signals.ConsecutiveShortCount = 0
		}
	}

	if card := e.CurrentCard(); card != nil {
		turns := 0
		for i := len(e.state.Transcript) - 1; i >= 0; i-- {
			if e.state.Transcript[i].Section != card.ID {
				continue
			}
			turns++
		}
		e.state.Signals.TurnsInSection = turns
		// Preserve runtime missing-field hints between assistant turns.
		if role == "user" {
			e.state.Signals.MissingFields = e.missingRequiredFields(*card)
		}
	}
}

func (e *Engine) AdvanceSection() {
	e.state.SectionIdx++
	e.state.Signals.TurnsInSection = 0
	e.state.Signals.MissingFields = nil
	e.state.Signals.LastAnswerQuality = ""
	e.state.Signals.NeedsFollowUp = false
	e.state.Signals.FollowUpReason = ""
	e.state.Signals.AnswerNuggets = nil

	if e.state.SectionIdx >= len(e.cards) {
		e.state.Section = ""
		return
	}

	e.state.Section = e.cards[e.state.SectionIdx].ID
	e.state.Signals.MissingFields = e.missingRequiredFields(e.cards[e.state.SectionIdx])
}

func (e *Engine) SetSectionIndex(idx int) bool {
	if idx < 0 || idx >= len(e.cards) {
		return false
	}
	e.state.SectionIdx = idx
	e.state.Section = e.cards[idx].ID
	e.state.Signals.TurnsInSection = 0
	e.state.Signals.MissingFields = e.missingRequiredFields(e.cards[idx])
	e.state.Signals.LastAnswerQuality = ""
	e.state.Signals.NeedsFollowUp = false
	e.state.Signals.FollowUpReason = ""
	e.state.Signals.AnswerNuggets = nil
	return true
}

func (e *Engine) ShouldAdvance() bool {
	card := e.CurrentCard()
	if card == nil {
		return true
	}

	missing := e.currentMissingForAdvance(*card)
	e.state.Signals.MissingFields = missing
	if len(missing) == 0 {
		minTurns := card.MinTurns
		if minTurns <= 0 {
			minTurns = 2
		}
		return e.state.Signals.TurnsInSection >= minTurns
	}

	maxTurns := card.MaxTurns
	if maxTurns <= 0 {
		maxTurns = 10
	}

	return e.state.Signals.TurnsInSection >= maxTurns
}

func (e *Engine) currentMissingForAdvance(card SectionCard) []string {
	// When we've already asked/answered within this section, trust dynamic
	// missing-field hints captured from metadata and runtime heuristics.
	if e.state.Signals.TurnsInSection > 0 {
		missing := append([]string(nil), e.state.Signals.MissingFields...)
		if len(missing) == 0 {
			return nil
		}
		return missing
	}
	return e.missingRequiredFields(card)
}

func (e *Engine) BuildContext() ContextBundle {
	return BuildContext(e.CurrentCard(), &e.state)
}

func (e *Engine) State() *InterviewState {
	return &e.state
}

func (e *Engine) BuildSpec() *spec.Spec {
	if e.state.Spec == nil {
		e.state.Spec = &spec.Spec{Version: "1.0", Project: spec.Project{}}
	}
	return e.state.Spec
}

func (e *Engine) MissingRequiredForCurrentSection() []string {
	card := e.CurrentCard()
	if card == nil {
		return nil
	}
	missing := e.missingRequiredFields(*card)
	if len(missing) == 0 {
		return nil
	}
	return append([]string(nil), missing...)
}

func (e *Engine) SetDepth(mode DepthMode) {
	e.state.Signals.Depth = mode
}

func (e *Engine) RecordAnswer(a Answer) {
	e.answers = append(e.answers, a)
	e.ApplyAnswersFallback()
}

func (e *Engine) missingRequiredFields(card SectionCard) []string {
	if len(card.RequiredFields) == 0 {
		return nil
	}
	out := make([]string, 0, len(card.RequiredFields))
	for _, path := range card.RequiredFields {
		if !isSpecFieldPopulated(e.BuildSpec(), path) {
			out = append(out, path)
		}
	}
	return out
}

func isSpecFieldPopulated(s *spec.Spec, path string) bool {
	if s == nil {
		return false
	}

	switch path {
	case "project.name":
		return strings.TrimSpace(s.Project.Name) != ""
	case "project.description":
		return strings.TrimSpace(s.Project.Description) != ""
	case "stack.languages":
		return s.Stack != nil && len(s.Stack.Languages) > 0
	default:
		return false
	}
}

func DefaultSections() []Section {
	return []Section{
		{
			ID:          SectionVision,
			Title:       "Project Vision",
			Description: "Let's start with what you're building.",
			Required:    true,
			Questions: []Question{
				{ID: "vision_what", Text: "What are you building?", Type: QuestionFreeText, Required: true},
				{ID: "vision_who", Text: "Who is it for?", Type: QuestionFreeText},
				{ID: "vision_why", Text: "What problem does it solve?", Type: QuestionFreeText},
				{ID: "vision_non_goals", Text: "What should we avoid building in v1?", Type: QuestionFreeText},
			},
		},
		{
			ID:          SectionStructure,
			Title:       "Structure",
			Description: "Let's define the stack and architecture.",
			Required:    true,
			Questions: []Question{
				{ID: "stack_languages", Text: "What programming languages?", Type: QuestionFreeText, Required: true},
				{ID: "stack_frameworks", Text: "What frameworks or libraries?", Type: QuestionFreeText},
				{ID: "stack_databases", Text: "What database(s)?", Type: QuestionFreeText},
				{ID: "stack_infrastructure", Text: "Any infrastructure choices to lock in?", Type: QuestionFreeText},
				{ID: "stack_deployment", Text: "Where will this be deployed?", Type: QuestionFreeText},
				{ID: "arch_patterns", Text: "What architectural patterns are you following?", Type: QuestionFreeText, Help: "e.g., MVC, microservices, monolith, serverless, event-driven"},
				{ID: "arch_structure", Text: "Describe your directory structure.", Type: QuestionFreeText},
				{ID: "arch_data_flow", Text: "How does data flow through the system?", Type: QuestionFreeText},
				{ID: "arch_modules", Text: "Which modules or services are most important?", Type: QuestionFreeText},
			},
		},
		{
			ID:          SectionConstraints,
			Title:       "Constraints & Style",
			Description: "Capture hard rules and quality expectations.",
			Required:    false,
			Questions: []Question{
				{ID: "constraints_always", Text: "Things that must always be done:", Type: QuestionFreeText},
				{ID: "constraints_never", Text: "Things that must never be done:", Type: QuestionFreeText},
				{ID: "constraints_security", Text: "Any security requirements?", Type: QuestionFreeText},
				{ID: "constraints_performance", Text: "Any performance requirements?", Type: QuestionFreeText},
				{ID: "constraints_accessibility", Text: "Any accessibility requirements?", Type: QuestionFreeText},
				{ID: "style_formatting", Text: "Any formatting preferences?", Type: QuestionFreeText},
				{ID: "style_naming", Text: "Naming conventions?", Type: QuestionFreeText},
				{ID: "style_patterns", Text: "Any component or design patterns to follow?", Type: QuestionFreeText},
				{ID: "domain_context", Text: "Describe the business domain:", Type: QuestionFreeText},
				{ID: "domain_terms", Text: "Any domain-specific terminology?", Type: QuestionFreeText},
			},
		},
		{
			ID:          SectionSynthesis,
			Title:       "Synthesis",
			Description: "Review and close out.",
			Required:    false,
			Questions: []Question{
				{ID: "synthesis_confirm", Text: "What did I miss or misunderstand?", Type: QuestionFreeText},
				{ID: "behavior_flows", Text: "What user-visible flows do we absolutely need to get right first?", Type: QuestionFreeText},
				{ID: "behavior_acceptance", Text: "For the most important flow, what must be true for us to call it done?", Type: QuestionFreeText},
				{ID: "behavior_edge_cases", Text: "Which edge cases or failure modes need explicit coverage?", Type: QuestionFreeText},
				{ID: "phases_want", Text: "Would you like me to generate a development roadmap?", Type: QuestionConfirm},
				{ID: "planning_framework", Text: "Which planning framework should that roadmap fit best?", Type: QuestionFreeText},
				{ID: "planning_preferences", Text: "What should the plan optimize for when an AI builder picks it up?", Type: QuestionFreeText},
				{ID: "planning_deliverables", Text: "Which planning artifacts should always be produced?", Type: QuestionFreeText},
			},
		},
	}
}
