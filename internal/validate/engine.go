// Package validate checks a codebase against its .spec definition.
package validate

import (
	"github.com/Solvely-Colin/specit/internal/spec"
)

// Severity indicates how serious a violation is.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// Violation is a single spec-vs-codebase mismatch.
type Violation struct {
	Severity Severity `json:"severity"`
	Rule     string   `json:"rule"`
	Message  string   `json:"message"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
}

// Report is the full output of a validation run.
type Report struct {
	Violations []Violation `json:"violations"`
	Passed     bool        `json:"passed"`
	Summary    string      `json:"summary"`
}

// Rule is a single validation check.
type Rule interface {
	// Name returns the rule identifier (e.g., "language-mismatch").
	Name() string
	// Description returns a human-readable description.
	Description() string
	// Check runs the rule against a spec and project root, returning any violations.
	Check(s *spec.Spec, projectRoot string) ([]Violation, error)
}

// Engine runs validation rules against a spec.
type Engine struct {
	rules []Rule
}

// NewEngine creates a validation engine.
func NewEngine() *Engine {
	return &Engine{}
}

// AddRule registers a rule.
func (e *Engine) AddRule(r Rule) {
	e.rules = append(e.rules, r)
}

// Validate runs all rules and returns a report.
func (e *Engine) Validate(s *spec.Spec, projectRoot string) (*Report, error) {
	var violations []Violation

	for _, rule := range e.rules {
		vv, err := rule.Check(s, projectRoot)
		if err != nil {
			return nil, err
		}
		violations = append(violations, vv...)
	}

	passed := true
	for _, v := range violations {
		if v.Severity == SeverityError {
			passed = false
			break
		}
	}

	return &Report{
		Violations: violations,
		Passed:     passed,
	}, nil
}
