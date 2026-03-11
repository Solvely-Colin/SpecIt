package export

import (
	"fmt"
	"strings"

	"github.com/Solvely-Colin/specit/internal/planning"
	"github.com/Solvely-Colin/specit/internal/spec"
)

type PlanningExporter struct {
	framework planning.Framework
}

func NewPlanningExporters() []Exporter {
	exporters := make([]Exporter, 0, len(planning.ExportableFrameworks()))
	for _, framework := range planning.ExportableFrameworks() {
		exporters = append(exporters, &PlanningExporter{framework: framework})
	}
	return exporters
}

func (e *PlanningExporter) Format() Format {
	if e.framework.Export == nil {
		return FormatSpecIt
	}
	return Format(e.framework.Export.Format)
}

func (e *PlanningExporter) Name() string {
	return e.framework.Label
}

func (e *PlanningExporter) Export(s *spec.Spec) (*Result, error) {
	if s == nil {
		return nil, fmt.Errorf("spec is nil")
	}
	if e.framework.Export == nil {
		return nil, fmt.Errorf("framework %q has no export configuration", e.framework.ID)
	}

	cfg := planningBundleConfig{
		format:          Format(e.framework.Export.Format),
		root:            e.framework.Export.Root,
		framework:       e.framework.ID,
		projectTitle:    e.framework.Export.ProjectTitle,
		roadmapTitle:    e.framework.Export.RoadmapTitle,
		stateTitle:      e.framework.Export.StateTitle,
		decisionsTitle:  e.framework.Export.DecisionsTitle,
		executionHeader: e.framework.Export.ExecutionHeader,
	}
	return exportPlanningBundle(s, cfg)
}

type planningBundleConfig struct {
	format          Format
	root            string
	framework       string
	projectTitle    string
	roadmapTitle    string
	stateTitle      string
	decisionsTitle  string
	executionHeader string
}

func exportPlanningBundle(s *spec.Spec, cfg planningBundleConfig) (*Result, error) {
	profile := selectPlanningProfile(s, cfg.framework)
	files := map[string]string{
		cfg.root + "/PROJECT.md":   renderPlanningProjectDoc(s, profile, cfg),
		cfg.root + "/ROADMAP.md":   renderPlanningRoadmapDoc(s, profile, cfg),
		cfg.root + "/STATE.md":     renderPlanningStateDoc(s, profile, cfg),
		cfg.root + "/DECISIONS.md": renderPlanningDecisionsDoc(s, profile, cfg),
	}

	return &Result{Format: cfg.format, Files: files}, nil
}

func renderPlanningProjectDoc(s *spec.Spec, profile spec.PlanningProfile, cfg planningBundleConfig) string {
	var b strings.Builder
	name := strings.TrimSpace(s.Project.Name)
	if name == "" {
		name = "Project"
	}

	b.WriteString("# ")
	b.WriteString(name)
	b.WriteString("\n\n")
	b.WriteString("## ")
	b.WriteString(cfg.projectTitle)
	b.WriteString("\n")
	if desc := strings.TrimSpace(s.Project.Description); desc != "" {
		b.WriteString(desc)
		b.WriteString("\n\n")
	}

	b.WriteString("## ")
	b.WriteString(cfg.executionHeader)
	b.WriteString("\n")
	b.WriteString("- Framework: ")
	b.WriteString(profile.Framework)
	b.WriteString("\n")
	if strings.TrimSpace(profile.Label) != "" {
		b.WriteString("- Profile: ")
		b.WriteString(strings.TrimSpace(profile.Label))
		b.WriteString("\n")
	}
	if strings.TrimSpace(profile.Summary) != "" {
		b.WriteString("- Summary: ")
		b.WriteString(strings.TrimSpace(profile.Summary))
		b.WriteString("\n")
	}
	if len(profile.Deliverables) > 0 {
		b.WriteString("- Required artifacts: ")
		b.WriteString(strings.Join(profile.Deliverables, ", "))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	if len(s.Project.Goals) > 0 {
		b.WriteString("## Outcomes\n")
		writeBullets(&b, s.Project.Goals)
		b.WriteString("\n")
	}
	if len(s.Project.NonGoals) > 0 {
		b.WriteString("## Out of Scope\n")
		writeBullets(&b, s.Project.NonGoals)
		b.WriteString("\n")
	}
	if s.Stack != nil {
		writeAgentsStack(&b, s.Stack)
	}
	if s.Architecture != nil {
		writeAgentsArchitecture(&b, s.Architecture)
	}
	if len(profile.Goals) > 0 {
		b.WriteString("## Planning Priorities\n")
		writeBullets(&b, profile.Goals)
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func renderPlanningRoadmapDoc(s *spec.Spec, profile spec.PlanningProfile, cfg planningBundleConfig) string {
	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(cfg.roadmapTitle)
	b.WriteString("\n\n")

	if strings.TrimSpace(profile.Summary) != "" {
		b.WriteString(profile.Summary)
		b.WriteString("\n\n")
	}

	phases := s.Phases
	if len(phases) == 0 {
		phases = []spec.Phase{
			{Name: "Discovery", Description: "Confirm scope, success metrics, and unknowns.", Status: "planned"},
			{Name: "Implementation", Description: "Ship the highest-leverage core workflow first.", Status: "planned"},
			{Name: "Verification", Description: "Test key flows and tighten quality gaps.", Status: "planned"},
			{Name: "Launch", Description: "Prepare deployment, docs, and rollout notes.", Status: "planned"},
		}
	}

	for i, phase := range phases {
		name := strings.TrimSpace(phase.Name)
		if name == "" {
			continue
		}
		fmt.Fprintf(&b, "## %d. %s\n", i+1, name)
		if phase.Description != "" {
			b.WriteString(phase.Description)
			b.WriteString("\n")
		}
		if phase.Status != "" {
			b.WriteString("- Status: ")
			b.WriteString(phase.Status)
			b.WriteString("\n")
		}
		if len(phase.Tasks) > 0 {
			b.WriteString("- Tasks:\n")
			for _, task := range phase.Tasks {
				task = strings.TrimSpace(task)
				if task == "" {
					continue
				}
				b.WriteString("  - ")
				b.WriteString(task)
				b.WriteString("\n")
			}
		} else {
			b.WriteString("- Tasks:\n")
			for _, task := range defaultTasksForPhase(phase, s, profile) {
				b.WriteString("  - ")
				b.WriteString(task)
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func renderPlanningStateDoc(s *spec.Spec, profile spec.PlanningProfile, cfg planningBundleConfig) string {
	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(cfg.stateTitle)
	b.WriteString("\n\n")
	b.WriteString("- Active profile: ")
	b.WriteString(profile.ID)
	b.WriteString("\n")
	b.WriteString("- Framework: ")
	b.WriteString(profile.Framework)
	b.WriteString("\n")
	b.WriteString("- Current status: planning\n")
	if len(s.Phases) > 0 {
		b.WriteString("- Next milestone: ")
		b.WriteString(strings.TrimSpace(s.Phases[0].Name))
		b.WriteString("\n")
	}
	if len(profile.Deliverables) > 0 {
		b.WriteString("- Deliverables in play: ")
		b.WriteString(strings.Join(profile.Deliverables, ", "))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	if s.Constraints != nil && hasConstraintData(s.Constraints) {
		b.WriteString("## Non-Negotiables\n")
		for _, rule := range flattenConstraints(s.Constraints) {
			b.WriteString("- ")
			b.WriteString(rule)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if len(profile.Constraints) > 0 {
		b.WriteString("## Planning Guardrails\n")
		writeBullets(&b, profile.Constraints)
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func renderPlanningDecisionsDoc(s *spec.Spec, profile spec.PlanningProfile, cfg planningBundleConfig) string {
	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(cfg.decisionsTitle)
	b.WriteString("\n\n")

	if s.Stack != nil {
		b.WriteString("## Stack Decisions\n")
		for _, line := range stackDecisionLines(s.Stack) {
			b.WriteString("- ")
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if s.Architecture != nil {
		b.WriteString("## Architecture Decisions\n")
		for _, line := range architectureDecisionLines(s.Architecture) {
			b.WriteString("- ")
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if len(profile.Deliverables) > 0 {
		b.WriteString("## Output Contract\n")
		writeBullets(&b, profile.Deliverables)
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func selectPlanningProfile(s *spec.Spec, frameworkID string) spec.PlanningProfile {
	if s != nil && s.Planning != nil {
		for _, profile := range s.Planning.Profiles {
			if profile.Framework == frameworkID || profile.ID == frameworkID {
				return fillPlanningProfileDefaults(profile, frameworkID, s)
			}
		}
		if active := s.ActivePlanningProfile(); active != nil {
			cloned := *active
			cloned.Framework = frameworkID
			return fillPlanningProfileDefaults(cloned, frameworkID, s)
		}
	}

	return fillPlanningProfileDefaults(spec.PlanningProfile{}, frameworkID, s)
}

func fillPlanningProfileDefaults(profile spec.PlanningProfile, frameworkID string, s *spec.Spec) spec.PlanningProfile {
	if strings.TrimSpace(profile.Framework) == "" {
		profile.Framework = planning.Normalize(frameworkID)
	}
	if strings.TrimSpace(profile.ID) == "" {
		profile.ID = planning.Normalize(frameworkID)
	}
	if strings.TrimSpace(profile.Label) == "" {
		profile.Label = planning.Label(frameworkID)
	}
	if strings.TrimSpace(profile.Summary) == "" {
		profile.Summary = planning.Summary(frameworkID)
	}
	if len(profile.Goals) == 0 && s != nil {
		profile.Goals = append(profile.Goals, s.Project.Goals...)
	}
	if len(profile.Deliverables) == 0 {
		profile.Deliverables = planning.DefaultDeliverables(frameworkID)
	}
	if len(profile.Constraints) == 0 && s != nil && s.Constraints != nil {
		profile.Constraints = append(profile.Constraints, s.Constraints.Always...)
	}
	return profile
}

func defaultTasksForPhase(phase spec.Phase, s *spec.Spec, profile spec.PlanningProfile) []string {
	switch strings.ToLower(strings.TrimSpace(phase.Name)) {
	case "discovery":
		return []string{
			"Confirm project scope and success metrics.",
			"Capture the main unknowns blocking implementation.",
			"Lock the planning framework and artifact expectations.",
		}
	case "core build", "implementation":
		return []string{
			"Ship the primary user flow end to end.",
			"Wire the core stack and architecture decisions into code.",
			"Keep decisions and state documents updated as work lands.",
		}
	case "validation", "verification":
		return []string{
			"Test the highest-risk flows first.",
			"Verify constraints, quality bars, and handoff assumptions.",
		}
	case "launch":
		return []string{
			"Prepare rollout notes and operator guidance.",
			"Summarize remaining risks and post-launch follow-ups.",
		}
	default:
		out := []string{"Define concrete implementation tasks for this phase."}
		if len(profile.Deliverables) > 0 {
			out = append(out, "Update "+profile.Deliverables[0]+" as this phase completes.")
		}
		if s != nil && strings.TrimSpace(s.Project.Description) != "" {
			out = append(out, "Tie outputs back to the main product goal: "+s.Project.Description)
		}
		return out
	}
}

func flattenConstraints(c *spec.Constraints) []string {
	if c == nil {
		return nil
	}
	out := make([]string, 0, len(c.Always)+len(c.Never)+len(c.Security)+len(c.Performance)+len(c.Accessibility))
	out = append(out, c.Always...)
	out = append(out, c.Never...)
	out = append(out, c.Security...)
	out = append(out, c.Performance...)
	out = append(out, c.Accessibility...)
	return out
}

func stackDecisionLines(stack *spec.Stack) []string {
	if stack == nil {
		return nil
	}
	lines := make([]string, 0, 6)
	if len(stack.Languages) > 0 {
		lines = append(lines, "Languages: "+strings.Join(stack.Languages, ", "))
	}
	if len(stack.Frameworks) > 0 {
		lines = append(lines, "Frameworks: "+strings.Join(stack.Frameworks, ", "))
	}
	if len(stack.Databases) > 0 {
		lines = append(lines, "Databases: "+strings.Join(stack.Databases, ", "))
	}
	if len(stack.Infrastructure) > 0 {
		lines = append(lines, "Infrastructure: "+strings.Join(stack.Infrastructure, ", "))
	}
	if stack.PackageManager != "" {
		lines = append(lines, "Package manager: "+stack.PackageManager)
	}
	if stack.Deployment != "" {
		lines = append(lines, "Deployment: "+stack.Deployment)
	}
	return lines
}

func architectureDecisionLines(architecture *spec.Architecture) []string {
	if architecture == nil {
		return nil
	}
	lines := make([]string, 0, 5)
	if len(architecture.Patterns) > 0 {
		lines = append(lines, "Patterns: "+strings.Join(architecture.Patterns, ", "))
	}
	if architecture.Structure != "" {
		lines = append(lines, "Structure: "+architecture.Structure)
	}
	if architecture.DataFlow != "" {
		lines = append(lines, "Data flow: "+architecture.DataFlow)
	}
	if len(architecture.Modules) > 0 {
		lines = append(lines, fmt.Sprintf("Modules: %d defined", len(architecture.Modules)))
	}
	if len(architecture.Services) > 0 {
		lines = append(lines, fmt.Sprintf("Services: %d defined", len(architecture.Services)))
	}
	return lines
}

func writePlanningProfileSection(b *strings.Builder, profile *spec.PlanningProfile, title string) {
	if b == nil || profile == nil {
		return
	}

	if strings.TrimSpace(title) == "" {
		title = "Planning Profile"
	}
	b.WriteString("## ")
	b.WriteString(title)
	b.WriteString("\n")
	b.WriteString("- Framework: ")
	b.WriteString(strings.TrimSpace(profile.Framework))
	b.WriteString("\n")
	if strings.TrimSpace(profile.Label) != "" {
		b.WriteString("- Label: ")
		b.WriteString(strings.TrimSpace(profile.Label))
		b.WriteString("\n")
	}
	if strings.TrimSpace(profile.Summary) != "" {
		b.WriteString("- Summary: ")
		b.WriteString(strings.TrimSpace(profile.Summary))
		b.WriteString("\n")
	}
	if len(profile.Deliverables) > 0 {
		b.WriteString("- Deliverables: ")
		b.WriteString(strings.Join(profile.Deliverables, ", "))
		b.WriteString("\n")
	}
	if len(profile.Constraints) > 0 {
		b.WriteString("- Guardrails: ")
		b.WriteString(strings.Join(profile.Constraints, ", "))
		b.WriteString("\n")
	}
	b.WriteString("\n")
}
