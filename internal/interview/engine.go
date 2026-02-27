// Package interview orchestrates the adaptive AI-powered project interview.
package interview

import (
	"github.com/Solvely-Colin/specit/internal/ai"
	"github.com/Solvely-Colin/specit/internal/detect"
	"github.com/Solvely-Colin/specit/internal/spec"
)

// SectionID identifies a section of the interview.
type SectionID string

const (
	SectionVision       SectionID = "vision"
	SectionDomain       SectionID = "domain"
	SectionArchitecture SectionID = "architecture"
	SectionStack        SectionID = "stack"
	SectionStyle        SectionID = "style"
	SectionConstraints  SectionID = "constraints"
	SectionPhases       SectionID = "phases"
	SectionAgents       SectionID = "agents"
)

// Section defines a scripted section of the interview with core questions.
type Section struct {
	ID          SectionID
	Title       string
	Description string
	Required    bool
	Questions   []Question
}

// Question is a single question in the interview.
type Question struct {
	ID       string
	Text     string
	Help     string // shown on hover/expand
	Type     QuestionType
	Options  []string // for choice questions
	Required bool
}

// QuestionType determines how a question is presented.
type QuestionType string

const (
	QuestionFreeText QuestionType = "free_text"
	QuestionChoice   QuestionType = "choice"
	QuestionMulti    QuestionType = "multi_select"
	QuestionConfirm  QuestionType = "confirm"
)

// Answer captures a user's response to a question.
type Answer struct {
	QuestionID string
	SectionID  SectionID
	Value      string
	Values     []string // for multi-select
}

// Engine orchestrates the interview, combining scripted structure with AI follow-ups.
type Engine struct {
	client   ai.Client
	sections []Section
	answers  []Answer
	detected *detect.DetectedStack
	spec     *spec.Spec
}

// New creates an interview engine.
func New(client ai.Client, detected *detect.DetectedStack) *Engine {
	return &Engine{
		client:   client,
		sections: DefaultSections(),
		detected: detected,
		spec:     &spec.Spec{Version: "1.0"},
	}
}

// Sections returns the ordered list of interview sections.
func (e *Engine) Sections() []Section {
	return e.sections
}

// RecordAnswer saves an answer and updates the building spec.
func (e *Engine) RecordAnswer(a Answer) {
	e.answers = append(e.answers, a)
	e.ApplyAnswers()
}

// BuildSpec returns the current state of the spec being built from answers.
func (e *Engine) BuildSpec() *spec.Spec {
	return e.ApplyAnswers()
}

// DefaultSections returns the scripted section structure.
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
			},
		},
		{
			ID:          SectionStack,
			Title:       "Technology Stack",
			Description: "What technologies are you using (or planning to use)?",
			Required:    true,
			Questions: []Question{
				{ID: "stack_languages", Text: "What programming languages?", Type: QuestionFreeText, Required: true},
				{ID: "stack_frameworks", Text: "What frameworks or libraries?", Type: QuestionFreeText},
				{ID: "stack_database", Text: "What database(s)?", Type: QuestionFreeText},
				{ID: "stack_deployment", Text: "Where will this be deployed?", Type: QuestionFreeText},
			},
		},
		{
			ID:          SectionArchitecture,
			Title:       "Architecture",
			Description: "How is the project structured?",
			Required:    false,
			Questions: []Question{
				{ID: "arch_patterns", Text: "What architectural patterns are you following?", Type: QuestionFreeText, Help: "e.g., MVC, microservices, monolith, serverless, event-driven"},
				{ID: "arch_structure", Text: "Describe your directory structure.", Type: QuestionFreeText},
				{ID: "arch_services", Text: "Is this a monorepo with multiple services?", Type: QuestionConfirm},
			},
		},
		{
			ID:          SectionStyle,
			Title:       "Code Style",
			Description: "How should code be written in this project?",
			Required:    false,
			Questions: []Question{
				{ID: "style_formatting", Text: "Any formatting preferences?", Type: QuestionFreeText, Help: "e.g., 2-space indent, single quotes, trailing commas"},
				{ID: "style_naming", Text: "Naming conventions?", Type: QuestionFreeText, Help: "e.g., camelCase for variables, PascalCase for components"},
				{ID: "style_patterns", Text: "Any component or design patterns to follow?", Type: QuestionFreeText},
			},
		},
		{
			ID:          SectionConstraints,
			Title:       "Constraints & Rules",
			Description: "What should always or never happen?",
			Required:    false,
			Questions: []Question{
				{ID: "constraints_always", Text: "Things that must always be done:", Type: QuestionFreeText, Help: "e.g., always use TypeScript strict mode, always add error handling"},
				{ID: "constraints_never", Text: "Things that must never be done:", Type: QuestionFreeText, Help: "e.g., never use any type, never commit secrets"},
				{ID: "constraints_security", Text: "Any security requirements?", Type: QuestionFreeText},
			},
		},
		{
			ID:          SectionDomain,
			Title:       "Domain Context",
			Description: "What business context does the AI need to know?",
			Required:    false,
			Questions: []Question{
				{ID: "domain_context", Text: "Describe the business domain:", Type: QuestionFreeText},
				{ID: "domain_terms", Text: "Any domain-specific terminology?", Type: QuestionFreeText, Help: "e.g., 'tenant' means a customer organization, 'workflow' means..."},
			},
		},
		{
			ID:          SectionPhases,
			Title:       "Development Roadmap",
			Description: "Want to plan out build phases?",
			Required:    false,
			Questions: []Question{
				{ID: "phases_want", Text: "Would you like me to generate a development roadmap?", Type: QuestionConfirm},
			},
		},
	}
}
