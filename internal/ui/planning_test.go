package ui

import (
	"testing"

	"github.com/Solvely-Colin/specit/internal/spec"
)

func TestActivateOrCreatePlanningProfileCreatesFrameworkProfile(t *testing.T) {
	m := NewInterviewModel(DefaultTheme(), 120, 40, nil, nil, "demo", "")
	m.engine.BuildSpec().Project.Goals = []string{"Ship faster"}

	m.activateOrCreatePlanningProfile("gsd-2")

	current := m.engine.BuildSpec()
	if current.Planning == nil {
		t.Fatal("expected planning section to exist")
	}
	if current.Planning.ActiveProfile != "gsd-2" {
		t.Fatalf("expected active profile gsd-2, got %q", current.Planning.ActiveProfile)
	}
	if len(current.Planning.Profiles) != 1 {
		t.Fatalf("expected one planning profile, got %d", len(current.Planning.Profiles))
	}
	if current.Planning.Profiles[0].Framework != "gsd-2" {
		t.Fatalf("expected framework gsd-2, got %q", current.Planning.Profiles[0].Framework)
	}
}

func TestSetActivePlanningProfileKeepsExistingProfiles(t *testing.T) {
	m := NewInterviewModel(DefaultTheme(), 120, 40, nil, nil, "demo", "")
	m.engine.BuildSpec().Planning = &spec.Planning{
		ActiveProfile: "gsd",
		Profiles: []spec.PlanningProfile{
			{ID: "gsd", Framework: "gsd"},
			{ID: "gsd-2", Framework: "gsd-2"},
		},
	}

	m.setActivePlanningProfile("gsd-2")

	current := m.engine.BuildSpec()
	if current.Planning.ActiveProfile != "gsd-2" {
		t.Fatalf("expected active profile gsd-2, got %q", current.Planning.ActiveProfile)
	}
	if len(current.Planning.Profiles) != 2 {
		t.Fatalf("expected both profiles to remain, got %d", len(current.Planning.Profiles))
	}
}

func TestSavePlanningEditUpdatesProfileFields(t *testing.T) {
	m := NewInterviewModel(DefaultTheme(), 120, 40, nil, nil, "demo", "")
	m.engine.BuildSpec().Planning = &spec.Planning{
		ActiveProfile: "gsd",
		Profiles: []spec.PlanningProfile{{
			ID:           "gsd",
			Framework:    "gsd",
			Summary:      "Old summary",
			Goals:        []string{"Old goal"},
			Deliverables: []string{"old"},
		}},
	}
	m.planningCenter = true
	m.planningCursor = 0

	m.startPlanningEdit()
	m.planningInput.SetValue("New summary")
	m.shiftPlanningEditField(1)
	m.planningInput.SetValue("Goal one\nGoal two")
	m.shiftPlanningEditField(1)
	m.shiftPlanningEditField(1)
	m.planningInput.SetValue("brief\nroadmap")
	m.savePlanningEdit()

	current := m.engine.BuildSpec()
	profile := current.Planning.Profiles[0]
	if profile.Summary != "New summary" {
		t.Fatalf("expected updated summary, got %q", profile.Summary)
	}
	if len(profile.Goals) != 2 {
		t.Fatalf("expected two goals, got %+v", profile.Goals)
	}
	if len(profile.Deliverables) != 2 {
		t.Fatalf("expected two deliverables, got %+v", profile.Deliverables)
	}
}
