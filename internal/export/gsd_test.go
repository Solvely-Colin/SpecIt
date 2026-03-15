package export

import (
	"strings"
	"testing"

	"github.com/Solvely-Colin/specit/internal/spec"
)

func testPlanningSpec() *spec.Spec {
	return &spec.Spec{
		Version: "1.0",
		Project: spec.Project{
			Name:        "Planner",
			Description: "Plans product work with strong AI handoff.",
			Goals:       []string{"Ship faster", "Keep decisions durable"},
		},
		Stack: &spec.Stack{
			Languages:  []string{"TypeScript"},
			Frameworks: []string{"Next.js"},
		},
		Constraints: &spec.Constraints{
			Always: []string{"Keep docs in sync with code"},
		},
		Behaviors: &spec.Behaviors{
			Features: []spec.BehaviorFeature{
				{
					Feature: "Planning collaboration",
					Summary: "Keep planning intent and execution proof aligned.",
					Actors:  []string{"Founder", "AI agent"},
					Scenarios: []spec.BehaviorScenario{
						{
							Name:               "Capture a roadmap from interview answers",
							Goal:               "Turn high-level answers into an actionable plan.",
							Given:              []string{"The founder has described the product intent"},
							When:               []string{"SpecIt synthesizes the interview"},
							Then:               []string{"A durable roadmap is created"},
							AcceptanceCriteria: []string{"Planning outputs stay aligned across frameworks"},
							TestLevel:          "integration",
							Priority:           "critical",
						},
					},
				},
			},
		},
		Phases: []spec.Phase{{
			Name:        "Discovery",
			Description: "Confirm goals.",
			Status:      "planned",
			Tasks:       []string{"Define scope"},
		}},
		Planning: &spec.Planning{
			ActiveProfile: "specit",
			Profiles: []spec.PlanningProfile{
				{
					ID:           "specit",
					Framework:    "specit",
					Label:        "SpecIt Planning",
					Summary:      "Keep handoff artifacts aligned.",
					Deliverables: []string{"project brief", "implementation roadmap", "handoff state", "decision log"},
				},
				{
					ID:           "gsd",
					Framework:    "gsd",
					Label:        "Get Shit Done",
					Summary:      "Keep execution state explicit.",
					Deliverables: []string{"project brief", "roadmap", "execution state"},
				},
				{
					ID:           "gsd-2",
					Framework:    "gsd-2",
					Label:        "GSD 2",
					Summary:      "Keep plans modular.",
					Deliverables: []string{"system intent", "milestone roadmap", "runtime state"},
				},
			},
		},
	}
}

func exporterFor(format Format) Exporter {
	for _, exporter := range NewPlanningExporters() {
		if exporter.Format() == format {
			return exporter
		}
	}
	return nil
}

func TestSpecItExporterWritesPlanningBundle(t *testing.T) {
	exporter := exporterFor(FormatSpecIt)
	if exporter == nil {
		t.Fatal("expected specit planning exporter")
	}
	result, err := exporter.Export(testPlanningSpec())
	if err != nil {
		t.Fatalf("export specit: %v", err)
	}
	if _, ok := result.Files[".specit/PROJECT.md"]; !ok {
		t.Fatal("expected project doc in .specit bundle")
	}
	projectDoc := result.Files[".specit/PROJECT.md"]
	if !strings.Contains(projectDoc, "Planning Brief") {
		t.Fatal("expected specit project doc to have Planning Brief section")
	}
	behaviorDoc := result.Files[".specit/BEHAVIORS.md"]
	if !strings.Contains(behaviorDoc, "# Behavior Specs") {
		t.Fatal("expected specit behavior artifact index")
	}
	featureDoc := result.Files[".specit/acceptance/01-planning-collaboration.feature"]
	if !strings.Contains(featureDoc, "Feature: Planning collaboration") {
		t.Fatal("expected specit acceptance scaffold")
	}
	if !strings.Contains(featureDoc, "Scenario: Capture a roadmap from interview answers") {
		t.Fatal("expected specit acceptance scaffold scenario")
	}
	if !strings.Contains(projectDoc, "## Behavior Specs") {
		t.Fatal("expected specit project doc to include behavior specs")
	}
	roadmapDoc := result.Files[".specit/ROADMAP.md"]
	if !strings.Contains(roadmapDoc, "## Acceptance Scenarios") {
		t.Fatal("expected specit roadmap to include acceptance scenarios")
	}
	if !strings.Contains(roadmapDoc, "SCN-01") {
		t.Fatal("expected specit roadmap to enumerate acceptance scenarios")
	}
}

func TestGSDExporterWritesPlanningBundle(t *testing.T) {
	exporter := exporterFor(FormatGSD)
	if exporter == nil {
		t.Fatal("expected gsd planning exporter")
	}
	result, err := exporter.Export(testPlanningSpec())
	if err != nil {
		t.Fatalf("export gsd: %v", err)
	}

	// GSD v1 PROJECT.md uses real GSD format
	projectDoc := result.Files[".planning/PROJECT.md"]
	if !strings.Contains(projectDoc, "## What This Is") {
		t.Fatalf("expected GSD v1 project doc with 'What This Is' section, got:\n%s", projectDoc)
	}
	if !strings.Contains(projectDoc, "## Core Value") {
		t.Fatal("expected GSD v1 project doc with 'Core Value' section")
	}
	if !strings.Contains(projectDoc, "## Key Decisions") {
		t.Fatal("expected GSD v1 project doc with 'Key Decisions' table")
	}
	if !strings.Contains(projectDoc, "## Behavior Specs") {
		t.Fatal("expected GSD v1 project doc with behavior specs")
	}
	behaviorDoc := result.Files[".planning/BEHAVIORS.md"]
	if !strings.Contains(behaviorDoc, "# Behavior Specs") {
		t.Fatal("expected GSD v1 behavior artifact index")
	}
	featureDoc := result.Files[".planning/acceptance/01-planning-collaboration.feature"]
	if !strings.Contains(featureDoc, "Feature: Planning collaboration") {
		t.Fatal("expected GSD v1 acceptance scaffold")
	}

	// Roadmap exists with real GSD format
	roadmapDoc := result.Files[".planning/ROADMAP.md"]
	if !strings.Contains(roadmapDoc, "Roadmap: Planner") {
		t.Fatalf("expected GSD v1 roadmap with project name, got:\n%s", roadmapDoc)
	}
	if !strings.Contains(roadmapDoc, "Success Criteria") {
		t.Fatal("expected GSD v1 roadmap with Success Criteria")
	}
	if !strings.Contains(roadmapDoc, "## Acceptance Scenarios") {
		t.Fatal("expected GSD v1 roadmap with acceptance scenarios")
	}

	// STATE.md has YAML frontmatter
	stateDoc := result.Files[".planning/STATE.md"]
	if !strings.Contains(stateDoc, "gsd_state_version: 1.0") {
		t.Fatal("expected GSD v1 state doc with YAML frontmatter")
	}
	if !strings.Contains(stateDoc, "Progress: [") {
		t.Fatal("expected GSD v1 state doc with progress bar")
	}

	// REQUIREMENTS.md exists
	reqDoc := result.Files[".planning/REQUIREMENTS.md"]
	if !strings.Contains(reqDoc, "Requirements: Planner") {
		t.Fatal("expected GSD v1 requirements doc")
	}
	if !strings.Contains(reqDoc, "REQ-01") {
		t.Fatal("expected GSD v1 requirements with REQ-XX IDs")
	}
	if !strings.Contains(reqDoc, "## Executable Acceptance") {
		t.Fatal("expected GSD v1 requirements with executable acceptance section")
	}
	if !strings.Contains(reqDoc, "BDD-01") {
		t.Fatal("expected GSD v1 requirements to enumerate behavior scenarios")
	}

	// config.json exists
	if _, ok := result.Files[".planning/config.json"]; !ok {
		t.Fatal("expected config.json in .planning bundle")
	}
}

func TestGSD2ExporterUsesSeparateOutputRoot(t *testing.T) {
	exporter := exporterFor(FormatGSD2)
	if exporter == nil {
		t.Fatal("expected gsd-2 planning exporter")
	}
	result, err := exporter.Export(testPlanningSpec())
	if err != nil {
		t.Fatalf("export gsd-2: %v", err)
	}

	// Outputs to .gsd/, not .planning/
	if _, ok := result.Files[".gsd/PROJECT.md"]; !ok {
		t.Fatal("expected project doc in .gsd bundle")
	}
	if _, ok := result.Files[".planning/PROJECT.md"]; ok {
		t.Fatal("did not expect gsd-2 export to write into .planning")
	}

	// PROJECT.md uses GSD-2 format
	projectDoc := result.Files[".gsd/PROJECT.md"]
	if !strings.Contains(projectDoc, "# Project") {
		t.Fatal("expected GSD-2 project doc with '# Project' title")
	}
	if !strings.Contains(projectDoc, "## Milestone Sequence") {
		t.Fatal("expected GSD-2 project doc with Milestone Sequence")
	}
	if !strings.Contains(projectDoc, "## Capability Contract") {
		t.Fatal("expected GSD-2 project doc with Capability Contract")
	}
	if !strings.Contains(projectDoc, "## Behavior Contract") {
		t.Fatal("expected GSD-2 project doc with behavior contract")
	}
	behaviorDoc := result.Files[".gsd/BEHAVIORS.md"]
	if !strings.Contains(behaviorDoc, "# Behavior Specs") {
		t.Fatal("expected GSD-2 behavior artifact index")
	}
	featureDoc := result.Files[".gsd/acceptance/01-planning-collaboration.feature"]
	if !strings.Contains(featureDoc, "Feature: Planning collaboration") {
		t.Fatal("expected GSD-2 acceptance scaffold")
	}

	// STATE.md uses GSD-2 format
	stateDoc := result.Files[".gsd/STATE.md"]
	if !strings.Contains(stateDoc, "# GSD State") {
		t.Fatal("expected GSD-2 state with '# GSD State' title")
	}
	if !strings.Contains(stateDoc, "**Active Milestone:**") {
		t.Fatal("expected GSD-2 state with Active Milestone field")
	}
	if !strings.Contains(stateDoc, "## Blockers") {
		t.Fatal("expected GSD-2 state with Blockers section")
	}

	// DECISIONS.md uses append-only table
	decisionsDoc := result.Files[".gsd/DECISIONS.md"]
	if !strings.Contains(decisionsDoc, "# Decisions Register") {
		t.Fatal("expected GSD-2 decisions register")
	}
	if !strings.Contains(decisionsDoc, "Append-only") {
		t.Fatal("expected GSD-2 decisions with append-only comment")
	}
	if !strings.Contains(decisionsDoc, "| D001 |") {
		t.Fatal("expected GSD-2 decisions table with numbered rows")
	}

	// REQUIREMENTS.md uses GSD-2 format
	reqDoc := result.Files[".gsd/REQUIREMENTS.md"]
	if !strings.Contains(reqDoc, "# Requirements") {
		t.Fatal("expected GSD-2 requirements doc")
	}
	if !strings.Contains(reqDoc, "## Active") {
		t.Fatal("expected GSD-2 requirements with Active section")
	}
	if !strings.Contains(reqDoc, "R001") {
		t.Fatal("expected GSD-2 requirements with R00X IDs")
	}
	if !strings.Contains(reqDoc, "## Behavior Scenarios") {
		t.Fatal("expected GSD-2 requirements with behavior scenarios")
	}
	if !strings.Contains(reqDoc, "B-01") {
		t.Fatal("expected GSD-2 requirements to enumerate behavior scenarios")
	}
	if !strings.Contains(reqDoc, "## Traceability") {
		t.Fatal("expected GSD-2 requirements with Traceability table")
	}
}
