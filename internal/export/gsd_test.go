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

	projectDoc := result.Files[".planning/PROJECT.md"]
	if !strings.Contains(projectDoc, "Framework: gsd") {
		t.Fatalf("expected gsd framework in project doc, got:\n%s", projectDoc)
	}
	if _, ok := result.Files[".planning/ROADMAP.md"]; !ok {
		t.Fatal("expected roadmap file in .planning bundle")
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

	if _, ok := result.Files[".gsd/PROJECT.md"]; !ok {
		t.Fatal("expected project doc in .gsd bundle")
	}
	if _, ok := result.Files[".planning/PROJECT.md"]; ok {
		t.Fatal("did not expect gsd-2 export to write into .planning")
	}

	roadmapDoc := result.Files[".gsd/ROADMAP.md"]
	if !strings.Contains(roadmapDoc, "Milestone Roadmap") {
		t.Fatalf("expected gsd-2 roadmap title, got:\n%s", roadmapDoc)
	}
}
