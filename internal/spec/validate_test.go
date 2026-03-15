package spec

import "testing"

func TestValidateSpecAcceptsBehaviors(t *testing.T) {
	s := &Spec{
		Version: "1.0",
		Project: Project{
			Name:        "Planner",
			Description: "Behavior-aware planning",
		},
		Behaviors: &Behaviors{
			Features: []BehaviorFeature{
				{
					Feature: "Planning collaboration",
					Summary: "Capture product behavior as durable acceptance scenarios.",
					Actors:  []string{"Founder", "AI agent"},
					Scenarios: []BehaviorScenario{
						{
							Name:               "Turn interview answers into acceptance criteria",
							Goal:               "Keep planning intent explicit and testable.",
							Given:              []string{"The project interview is complete"},
							When:               []string{"SpecIt synthesizes a planning bundle"},
							Then:               []string{"Behavior scenarios appear in the exported docs"},
							AcceptanceCriteria: []string{"Scenario structure remains framework-agnostic"},
							TestLevel:          "integration",
							Priority:           "critical",
						},
					},
				},
			},
		},
	}

	errs, err := ValidateSpec(s)
	if err != nil {
		t.Fatalf("validate spec: %v", err)
	}
	if len(errs) > 0 {
		t.Fatalf("expected no validation errors, got %+v", errs)
	}
}
