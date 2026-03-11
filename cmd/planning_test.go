package cmd

import (
	"testing"

	"github.com/Solvely-Colin/specit/internal/spec"
)

func resetPlanningFlags() {
	planningSaveFramework = ""
	planningSaveID = ""
	planningSaveLabel = ""
	planningSaveSummary = ""
	planningSaveGoals = nil
	planningSaveConstraints = nil
	planningSaveDeliverables = nil
	planningSaveActivate = false
}

func TestBuildPlanningProfileFromFlagsDefaultsFrameworkProfile(t *testing.T) {
	resetPlanningFlags()
	t.Cleanup(resetPlanningFlags)

	planningSaveFramework = "gsd-2"
	planningSaveSummary = "Modular AI handoff."

	profile := buildPlanningProfileFromFlags(&spec.Spec{})
	if profile.ID != "gsd-2" {
		t.Fatalf("expected gsd-2 id, got %q", profile.ID)
	}
	if profile.Framework != "gsd-2" {
		t.Fatalf("expected gsd-2 framework, got %q", profile.Framework)
	}
	if len(profile.Deliverables) == 0 {
		t.Fatal("expected default deliverables")
	}
}

func TestBuildPlanningProfileFromFlagsUpdatesExistingProfile(t *testing.T) {
	resetPlanningFlags()
	t.Cleanup(resetPlanningFlags)

	planningSaveFramework = "gsd"
	planningSaveDeliverables = []string{"project brief", "roadmap"}

	s := &spec.Spec{
		Planning: &spec.Planning{
			Profiles: []spec.PlanningProfile{{
				ID:           "gsd",
				Framework:    "gsd",
				Label:        "Get Shit Done",
				Summary:      "Old summary",
				Deliverables: []string{"old"},
			}},
		},
	}

	profile := buildPlanningProfileFromFlags(s)
	if profile.Summary != "Old summary" {
		t.Fatalf("expected existing summary to be preserved, got %q", profile.Summary)
	}
	if len(profile.Deliverables) != 2 {
		t.Fatalf("expected deliverables override, got %+v", profile.Deliverables)
	}
}

func TestUpsertPlanningProfileReplacesMatchingFramework(t *testing.T) {
	profiles := []spec.PlanningProfile{{
		ID:        "gsd",
		Framework: "gsd",
		Summary:   "old",
	}}

	upsertPlanningProfile(&profiles, spec.PlanningProfile{
		ID:        "gsd",
		Framework: "gsd",
		Summary:   "new",
	})

	if len(profiles) != 1 {
		t.Fatalf("expected one profile, got %d", len(profiles))
	}
	if profiles[0].Summary != "new" {
		t.Fatalf("expected updated summary, got %q", profiles[0].Summary)
	}
}
