package interview

import (
	"testing"

	"github.com/Solvely-Colin/specit/internal/spec"
)

func TestApplyAnswersFallbackPreservesExistingStructuredSpec(t *testing.T) {
	e := New(nil, nil)
	e.state.Spec = &spec.Spec{
		Version: "1.0",
		Project: spec.Project{Name: "Orbit Desk", Description: "Existing description"},
		Architecture: &spec.Architecture{
			Services: []spec.Service{{Name: "api", Path: "services/api"}},
		},
		Planning: &spec.Planning{
			ActiveProfile: "gsd-2",
			Profiles: []spec.PlanningProfile{{
				ID:        "gsd-2",
				Framework: "gsd-2",
				Summary:   "Keep milestone handoff modular.",
			}},
		},
	}

	e.answers = []Answer{
		{QuestionID: "vision_what", Value: "Orbit Desk helps ops teams coordinate releases."},
	}

	out := e.ApplyAnswersFallback()
	if out.Architecture == nil || len(out.Architecture.Services) != 1 {
		t.Fatalf("expected existing architecture services to be preserved, got %+v", out.Architecture)
	}
	if out.Planning == nil || out.Planning.ActiveProfile != "gsd-2" {
		t.Fatalf("expected planning profile to be preserved, got %+v", out.Planning)
	}
}

func TestApplyAnswersFallbackBuildsPlanningProfileFromInterviewAnswers(t *testing.T) {
	e := New(nil, nil)
	e.answers = []Answer{
		{QuestionID: "vision_what", Value: "Shipboard keeps incident plans organized."},
		{QuestionID: "phases_want", Value: "yes"},
		{QuestionID: "planning_framework", Value: "gsd-2"},
		{QuestionID: "planning_preferences", Value: "Optimize for modular AI handoff and milestone tracking."},
		{QuestionID: "planning_deliverables", Value: "project brief, roadmap, runtime state"},
	}

	out := e.ApplyAnswersFallback()
	if len(out.Phases) == 0 {
		t.Fatal("expected roadmap phases to be created")
	}
	if out.Planning == nil {
		t.Fatal("expected planning section to be populated")
	}
	if out.Planning.ActiveProfile != "gsd-2" {
		t.Fatalf("expected active planning profile gsd-2, got %q", out.Planning.ActiveProfile)
	}
	if len(out.Planning.Profiles) != 1 {
		t.Fatalf("expected one planning profile, got %d", len(out.Planning.Profiles))
	}
	profile := out.Planning.Profiles[0]
	if profile.Framework != "gsd-2" {
		t.Fatalf("expected framework gsd-2, got %q", profile.Framework)
	}
	if profile.Summary == "" {
		t.Fatal("expected planning summary to be captured")
	}
	if len(profile.Deliverables) != 3 {
		t.Fatalf("expected deliverables to be parsed, got %+v", profile.Deliverables)
	}
}

func TestApplyAnswersFallbackBuildsBehaviorsFromInterviewAnswers(t *testing.T) {
	e := New(nil, nil)
	e.state.Spec = &spec.Spec{
		Version: "1.0",
		Project: spec.Project{Name: "Shipboard"},
	}
	e.answers = []Answer{
		{QuestionID: "behavior_flows", Value: "Create an incident runbook, assign an incident commander"},
		{QuestionID: "behavior_acceptance", Value: "Persist the runbook, show assignment state in the UI"},
		{QuestionID: "behavior_edge_cases", Value: "Reject duplicate active incident commanders"},
	}

	out := e.ApplyAnswersFallback()
	if out.Behaviors == nil {
		t.Fatal("expected behaviors to be populated")
	}
	if len(out.Behaviors.Features) != 1 {
		t.Fatalf("expected one behavior feature, got %d", len(out.Behaviors.Features))
	}

	feature := out.Behaviors.Features[0]
	if feature.Feature != "Shipboard core flows" {
		t.Fatalf("expected derived feature name, got %q", feature.Feature)
	}
	if len(feature.Scenarios) != 2 {
		t.Fatalf("expected two scenarios from behavior flows, got %d", len(feature.Scenarios))
	}

	first := feature.Scenarios[0]
	if first.Name != "Create an incident runbook" {
		t.Fatalf("expected normalized scenario name, got %q", first.Name)
	}
	if first.TestLevel != "integration" {
		t.Fatalf("expected default integration test level, got %q", first.TestLevel)
	}
	if first.Priority != "critical" {
		t.Fatalf("expected default critical priority, got %q", first.Priority)
	}
	if len(first.AcceptanceCriteria) != 2 {
		t.Fatalf("expected acceptance criteria to be propagated, got %+v", first.AcceptanceCriteria)
	}
	if len(first.Then) != 1 || first.Then[0] != "Reject duplicate active incident commanders" {
		t.Fatalf("expected edge cases to populate then clauses, got %+v", first.Then)
	}
}
