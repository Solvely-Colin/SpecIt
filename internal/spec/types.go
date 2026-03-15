// Package spec defines the .spec file format — structured YAML with JSON Schema validation.
package spec

// Spec is the root structure of a .spec file.
// Core sections have strict schema; the Extensions field captures plugin/tool sections.
type Spec struct {
	// Version is the spec format version (e.g., "1.0").
	Version string `yaml:"version" json:"version"`

	// Project defines the high-level project identity.
	Project Project `yaml:"project" json:"project"`

	// Domain captures business context and terminology the AI needs.
	Domain *Domain `yaml:"domain,omitempty" json:"domain,omitempty"`

	// Architecture describes patterns, structure, and module boundaries.
	Architecture *Architecture `yaml:"architecture,omitempty" json:"architecture,omitempty"`

	// Stack defines the technology choices.
	Stack *Stack `yaml:"stack,omitempty" json:"stack,omitempty"`

	// Style captures formatting and coding conventions.
	Style *Style `yaml:"style,omitempty" json:"style,omitempty"`

	// Constraints are rules that must always (or never) be followed.
	Constraints *Constraints `yaml:"constraints,omitempty" json:"constraints,omitempty"`

	// Phases is an optional ordered build plan.
	Phases []Phase `yaml:"phases,omitempty" json:"phases,omitempty"`

	// Behaviors captures user-visible behavior specs and acceptance scenarios.
	Behaviors *Behaviors `yaml:"behaviors,omitempty" json:"behaviors,omitempty"`

	// Planning stores framework-specific planning profiles derived from the same project context.
	Planning *Planning `yaml:"planning,omitempty" json:"planning,omitempty"`

	// Agents defines optional multi-agent boundaries and coordination.
	Agents *Agents `yaml:"agents,omitempty" json:"agents,omitempty"`

	// Extensions holds plugin-defined or tool-specific sections (loose schema).
	Extensions map[string]any `yaml:"extensions,omitempty" json:"extensions,omitempty"`
}

// Project defines the high-level project identity.
type Project struct {
	Name        string   `yaml:"name" json:"name"`
	Description string   `yaml:"description" json:"description"`
	Goals       []string `yaml:"goals,omitempty" json:"goals,omitempty"`
	NonGoals    []string `yaml:"non_goals,omitempty" json:"non_goals,omitempty"`
}

// Domain captures business context, key concepts, and terminology.
type Domain struct {
	Context     string            `yaml:"context,omitempty" json:"context,omitempty"`
	Concepts    []Concept         `yaml:"concepts,omitempty" json:"concepts,omitempty"`
	Terminology map[string]string `yaml:"terminology,omitempty" json:"terminology,omitempty"`
}

// Concept is a named domain concept with a description.
type Concept struct {
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description" json:"description"`
}

// Architecture describes patterns, directory structure, and module boundaries.
type Architecture struct {
	Patterns  []string  `yaml:"patterns,omitempty" json:"patterns,omitempty"`
	Structure string    `yaml:"structure,omitempty" json:"structure,omitempty"`
	Modules   []Module  `yaml:"modules,omitempty" json:"modules,omitempty"`
	Services  []Service `yaml:"services,omitempty" json:"services,omitempty"`
	DataFlow  string    `yaml:"data_flow,omitempty" json:"data_flow,omitempty"`
}

// Module is a logical code boundary within the project.
type Module struct {
	Name        string   `yaml:"name" json:"name"`
	Path        string   `yaml:"path" json:"path"`
	Description string   `yaml:"description,omitempty" json:"description,omitempty"`
	DependsOn   []string `yaml:"depends_on,omitempty" json:"depends_on,omitempty"`
}

// Service represents a distinct deployable unit (for monorepos/microservices).
type Service struct {
	Name        string `yaml:"name" json:"name"`
	Path        string `yaml:"path" json:"path"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
	Stack       *Stack `yaml:"stack,omitempty" json:"stack,omitempty"`
}

// Stack defines technology choices.
type Stack struct {
	Languages      []string `yaml:"languages,omitempty" json:"languages,omitempty"`
	Frameworks     []string `yaml:"frameworks,omitempty" json:"frameworks,omitempty"`
	Databases      []string `yaml:"databases,omitempty" json:"databases,omitempty"`
	Infrastructure []string `yaml:"infrastructure,omitempty" json:"infrastructure,omitempty"`
	PackageManager string   `yaml:"package_manager,omitempty" json:"package_manager,omitempty"`
	BuildTools     []string `yaml:"build_tools,omitempty" json:"build_tools,omitempty"`
	Deployment     string   `yaml:"deployment,omitempty" json:"deployment,omitempty"`
}

// Style captures formatting and coding conventions.
type Style struct {
	Formatting     map[string]string `yaml:"formatting,omitempty" json:"formatting,omitempty"`
	Naming         map[string]string `yaml:"naming,omitempty" json:"naming,omitempty"`
	FileOrg        []string          `yaml:"file_organization,omitempty" json:"file_organization,omitempty"`
	ImportOrdering string            `yaml:"import_ordering,omitempty" json:"import_ordering,omitempty"`
	Patterns       []string          `yaml:"patterns,omitempty" json:"patterns,omitempty"`
}

// Constraints are rules that must always (or never) be followed.
type Constraints struct {
	Always        []string          `yaml:"always,omitempty" json:"always,omitempty"`
	Never         []string          `yaml:"never,omitempty" json:"never,omitempty"`
	Security      []string          `yaml:"security,omitempty" json:"security,omitempty"`
	Performance   []string          `yaml:"performance,omitempty" json:"performance,omitempty"`
	Accessibility []string          `yaml:"accessibility,omitempty" json:"accessibility,omitempty"`
	Custom        map[string]string `yaml:"custom,omitempty" json:"custom,omitempty"`
}

// Phase is an ordered milestone in the build plan.
type Phase struct {
	Name        string   `yaml:"name" json:"name"`
	Description string   `yaml:"description,omitempty" json:"description,omitempty"`
	Tasks       []string `yaml:"tasks,omitempty" json:"tasks,omitempty"`
	Status      string   `yaml:"status,omitempty" json:"status,omitempty"` // planned, in_progress, done
}

// Behaviors stores framework-agnostic behavior specs and acceptance scenarios.
type Behaviors struct {
	Features []BehaviorFeature `yaml:"features,omitempty" json:"features,omitempty"`
}

// BehaviorFeature groups related acceptance scenarios under one product area.
type BehaviorFeature struct {
	Feature   string             `yaml:"feature" json:"feature"`
	Summary   string             `yaml:"summary,omitempty" json:"summary,omitempty"`
	Actors    []string           `yaml:"actors,omitempty" json:"actors,omitempty"`
	Scenarios []BehaviorScenario `yaml:"scenarios,omitempty" json:"scenarios,omitempty"`
}

// BehaviorScenario describes a business-relevant outcome and its acceptance boundaries.
type BehaviorScenario struct {
	Name               string   `yaml:"name" json:"name"`
	Goal               string   `yaml:"goal,omitempty" json:"goal,omitempty"`
	Given              []string `yaml:"given,omitempty" json:"given,omitempty"`
	When               []string `yaml:"when,omitempty" json:"when,omitempty"`
	Then               []string `yaml:"then,omitempty" json:"then,omitempty"`
	AcceptanceCriteria []string `yaml:"acceptance_criteria,omitempty" json:"acceptance_criteria,omitempty"`
	TestLevel          string   `yaml:"test_level,omitempty" json:"test_level,omitempty"`
	Priority           string   `yaml:"priority,omitempty" json:"priority,omitempty"`
}

// Planning stores named planning profiles so users can switch frameworks without re-interviewing.
type Planning struct {
	ActiveProfile string            `yaml:"active_profile,omitempty" json:"active_profile,omitempty"`
	Profiles      []PlanningProfile `yaml:"profiles,omitempty" json:"profiles,omitempty"`
}

// PlanningProfile captures framework-specific plan preferences and handoff outputs.
type PlanningProfile struct {
	ID           string   `yaml:"id,omitempty" json:"id,omitempty"`
	Framework    string   `yaml:"framework" json:"framework"`
	Label        string   `yaml:"label,omitempty" json:"label,omitempty"`
	Summary      string   `yaml:"summary,omitempty" json:"summary,omitempty"`
	Goals        []string `yaml:"goals,omitempty" json:"goals,omitempty"`
	Constraints  []string `yaml:"constraints,omitempty" json:"constraints,omitempty"`
	Deliverables []string `yaml:"deliverables,omitempty" json:"deliverables,omitempty"`
}

// Agents defines multi-agent boundaries and coordination rules.
type Agents struct {
	Boundaries []AgentBoundary `yaml:"boundaries,omitempty" json:"boundaries,omitempty"`
	Rules      []string        `yaml:"rules,omitempty" json:"rules,omitempty"`
}

// AgentBoundary defines which modules/paths an agent owns.
type AgentBoundary struct {
	Name   string   `yaml:"name" json:"name"`
	Owns   []string `yaml:"owns,omitempty" json:"owns,omitempty"`
	Avoids []string `yaml:"avoids,omitempty" json:"avoids,omitempty"`
}

func (s *Spec) ActivePlanningProfile() *PlanningProfile {
	if s == nil || s.Planning == nil || len(s.Planning.Profiles) == 0 {
		return nil
	}

	active := s.Planning.ActiveProfile
	if active != "" {
		for i := range s.Planning.Profiles {
			profile := &s.Planning.Profiles[i]
			if profile.ID == active {
				return profile
			}
		}
	}

	return &s.Planning.Profiles[0]
}
