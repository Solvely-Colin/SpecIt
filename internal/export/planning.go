package export

import (
	"fmt"
	"sort"
	"strings"
	"time"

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

	profile := selectPlanningProfile(s, e.framework.ID)
	root := e.framework.Export.Root
	format := Format(e.framework.Export.Format)

	switch e.framework.ID {
	case "gsd":
		return exportGSDv1(s, profile, root, format)
	case "gsd-2":
		return exportGSD2(s, profile, root, format)
	default:
		return exportSpecIt(s, profile, root, format)
	}
}

// ---------------------------------------------------------------------------
// GSD v1 (.planning/)
// ---------------------------------------------------------------------------

func exportGSDv1(s *spec.Spec, profile spec.PlanningProfile, root string, format Format) (*Result, error) {
	now := time.Now().Format("2006-01-02")
	files := map[string]string{
		root + "/PROJECT.md":      renderGSDv1Project(s, profile, now),
		root + "/STATE.md":        renderGSDv1State(s, profile, now),
		root + "/ROADMAP.md":      renderGSDv1Roadmap(s, profile),
		root + "/REQUIREMENTS.md": renderGSDv1Requirements(s, now),
		root + "/config.json":     renderGSDv1Config(),
	}
	mergeExportFiles(files, behaviorArtifactFiles(root, s))
	return &Result{Format: format, Files: files}, nil
}

func renderGSDv1Project(s *spec.Spec, profile spec.PlanningProfile, date string) string {
	var b strings.Builder
	name := projectName(s)

	b.WriteString("# ")
	b.WriteString(name)
	b.WriteString("\n\n")

	// What This Is
	b.WriteString("## What This Is\n")
	if desc := strings.TrimSpace(s.Project.Description); desc != "" {
		b.WriteString(desc)
		b.WriteString("\n")
	} else {
		b.WriteString(name + " — describe the product and its target user.\n")
	}
	b.WriteString("\n")

	// Core Value
	b.WriteString("## Core Value\n")
	if len(s.Project.Goals) > 0 {
		b.WriteString(strings.TrimSpace(s.Project.Goals[0]))
		b.WriteString("\n")
	} else {
		b.WriteString("Define the ONE thing this product must do well.\n")
	}
	b.WriteString("\n")

	// Requirements
	b.WriteString("## Requirements\n\n")
	b.WriteString("### Active\n")
	if len(s.Project.Goals) > 0 {
		for _, goal := range s.Project.Goals {
			b.WriteString("- [ ] ")
			b.WriteString(strings.TrimSpace(goal))
			b.WriteString("\n")
		}
	} else {
		b.WriteString("- [ ] Define active requirements\n")
	}
	b.WriteString("\n")

	b.WriteString("### Out of Scope\n")
	if len(s.Project.NonGoals) > 0 {
		for _, ng := range s.Project.NonGoals {
			b.WriteString("- ")
			b.WriteString(strings.TrimSpace(ng))
			b.WriteString("\n")
		}
	} else {
		b.WriteString("- Define explicit boundaries\n")
	}
	b.WriteString("\n")

	writeBehaviorFeatureSections(&b, "## Behavior Specs", behaviorFeatures(s), true)

	// Context
	if s.Domain != nil && strings.TrimSpace(s.Domain.Context) != "" {
		b.WriteString("## Context\n")
		b.WriteString(strings.TrimSpace(s.Domain.Context))
		b.WriteString("\n\n")
	}

	// Constraints
	if s.Constraints != nil && hasConstraintData(s.Constraints) {
		b.WriteString("## Constraints\n")
		for _, rule := range flattenConstraintsLabeled(s.Constraints) {
			b.WriteString("- ")
			b.WriteString(rule)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// Key Decisions
	b.WriteString("## Key Decisions\n\n")
	b.WriteString("| Decision | Rationale | Outcome |\n")
	b.WriteString("|----------|-----------|--------|\n")
	if s.Stack != nil {
		for _, line := range stackDecisionRows(s.Stack) {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	if s.Architecture != nil {
		for _, line := range architectureDecisionRows(s.Architecture) {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	b.WriteString("\n")

	fmt.Fprintf(&b, "*Last updated: %s after specit export*\n", date)
	return strings.TrimSpace(b.String()) + "\n"
}

func renderGSDv1State(s *spec.Spec, profile spec.PlanningProfile, date string) string {
	var b strings.Builder
	name := projectName(s)
	coreValue := "Define core value"
	if len(s.Project.Goals) > 0 {
		coreValue = strings.TrimSpace(s.Project.Goals[0])
	}

	b.WriteString("---\n")
	b.WriteString("gsd_state_version: 1.0\n")
	b.WriteString("milestone: v1.0\n")
	fmt.Fprintf(&b, "milestone_name: %s\n", name)
	b.WriteString("status: unknown\n")
	fmt.Fprintf(&b, "last_updated: \"%sT00:00:00Z\"\n", date)
	b.WriteString("progress:\n")
	fmt.Fprintf(&b, "  total_phases: %d\n", len(s.Phases))
	b.WriteString("  completed_phases: 0\n")
	b.WriteString("  total_plans: 0\n")
	b.WriteString("  completed_plans: 0\n")
	b.WriteString("---\n\n")

	b.WriteString("# Project State\n\n")

	b.WriteString("## Project Reference\n\n")
	fmt.Fprintf(&b, "See: .planning/PROJECT.md (updated %s)\n\n", date)
	fmt.Fprintf(&b, "**Core value:** %s\n", coreValue)
	b.WriteString("**Current focus:** Initial planning\n\n")

	b.WriteString("## Current Position\n\n")
	totalPhases := len(s.Phases)
	if totalPhases == 0 {
		totalPhases = 4
	}
	fmt.Fprintf(&b, "Phase: 0 of %d (Not started)\n", totalPhases)
	b.WriteString("Plan: 0 of 0 in current phase\n")
	b.WriteString("Status: Ready to plan\n")
	fmt.Fprintf(&b, "Last activity: %s — specit export\n\n", date)
	b.WriteString("Progress: [░░░░░░░░░░] 0%\n\n")

	b.WriteString("## Accumulated Context\n\n")
	b.WriteString("### Decisions\n\n")
	b.WriteString("No decisions yet.\n\n")

	b.WriteString("### Blockers/Concerns\n\n")
	b.WriteString("None.\n\n")

	b.WriteString("## Session Continuity\n\n")
	fmt.Fprintf(&b, "Last session: %s\n", date)
	b.WriteString("Stopped at: Initial export from specit\n")
	b.WriteString("Resume file: None\n")

	return strings.TrimSpace(b.String()) + "\n"
}

func renderGSDv1Roadmap(s *spec.Spec, profile spec.PlanningProfile) string {
	var b strings.Builder
	name := projectName(s)

	fmt.Fprintf(&b, "# Roadmap: %s\n\n", name)

	b.WriteString("## Overview\n\n")
	if desc := strings.TrimSpace(s.Project.Description); desc != "" {
		b.WriteString(desc)
	} else {
		b.WriteString("Describe the journey from start to finish.")
	}
	b.WriteString("\n\n")

	writeBehaviorScenarioSections(&b, "## Acceptance Scenarios", behaviorFeatures(s), "SCN")

	phases := s.Phases
	if len(phases) == 0 {
		phases = defaultGSDPhases()
	}

	// Phase checklist
	b.WriteString("## Phases\n\n")
	for i, phase := range phases {
		name := strings.TrimSpace(phase.Name)
		if name == "" {
			continue
		}
		desc := strings.TrimSpace(phase.Description)
		if desc == "" {
			desc = "Define phase scope"
		}
		fmt.Fprintf(&b, "- [ ] **Phase %d: %s** - %s\n", i+1, name, desc)
	}
	b.WriteString("\n")

	// Phase details
	b.WriteString("## Phase Details\n\n")
	for i, phase := range phases {
		name := strings.TrimSpace(phase.Name)
		if name == "" {
			continue
		}
		fmt.Fprintf(&b, "### Phase %d: %s\n", i+1, name)
		if desc := strings.TrimSpace(phase.Description); desc != "" {
			fmt.Fprintf(&b, "**Goal**: %s\n", desc)
		}
		if i == 0 {
			b.WriteString("**Depends on**: Nothing (first phase)\n")
		} else {
			fmt.Fprintf(&b, "**Depends on**: Phase %d\n", i)
		}
		b.WriteString("**Success Criteria** (what must be TRUE):\n")
		if len(phase.Tasks) > 0 {
			for j, task := range phase.Tasks {
				task = strings.TrimSpace(task)
				if task == "" {
					continue
				}
				fmt.Fprintf(&b, "  %d. %s\n", j+1, task)
			}
		} else {
			b.WriteString("  1. Define observable success criteria\n")
		}
		b.WriteString("**Plans**: TBD\n\n")
	}

	// Progress table
	b.WriteString("## Progress\n\n")
	b.WriteString("| Phase | Plans Complete | Status | Completed |\n")
	b.WriteString("|-------|---------------|--------|-----------|\n")
	for i, phase := range phases {
		name := strings.TrimSpace(phase.Name)
		if name == "" {
			continue
		}
		fmt.Fprintf(&b, "| %d. %s | 0/0 | Not started | - |\n", i+1, name)
	}
	b.WriteString("\n")

	return strings.TrimSpace(b.String()) + "\n"
}

func renderGSDv1Requirements(s *spec.Spec, date string) string {
	var b strings.Builder
	name := projectName(s)
	coreValue := "Define core value"
	if len(s.Project.Goals) > 0 {
		coreValue = strings.TrimSpace(s.Project.Goals[0])
	}

	fmt.Fprintf(&b, "# Requirements: %s\n\n", name)
	fmt.Fprintf(&b, "**Defined:** %s\n", date)
	fmt.Fprintf(&b, "**Core Value:** %s\n\n", coreValue)

	// v1 Requirements from goals + constraints
	b.WriteString("## v1 Requirements\n\n")
	reqID := 1
	type reqEntry struct {
		id   string
		text string
	}
	var reqs []reqEntry

	for _, goal := range s.Project.Goals {
		id := fmt.Sprintf("REQ-%02d", reqID)
		reqs = append(reqs, reqEntry{id, strings.TrimSpace(goal)})
		reqID++
	}
	if s.Constraints != nil {
		for _, rule := range s.Constraints.Always {
			id := fmt.Sprintf("REQ-%02d", reqID)
			reqs = append(reqs, reqEntry{id, strings.TrimSpace(rule)})
			reqID++
		}
	}

	if len(reqs) > 0 {
		for _, req := range reqs {
			fmt.Fprintf(&b, "- [ ] **%s**: %s\n", req.id, req.text)
		}
	} else {
		b.WriteString("- [ ] **REQ-01**: Define requirements\n")
	}
	b.WriteString("\n")

	writeBehaviorScenarioSections(&b, "## Executable Acceptance", behaviorFeatures(s), "BDD")

	// Out of Scope
	b.WriteString("## Out of Scope\n\n")
	b.WriteString("| Feature | Reason |\n")
	b.WriteString("|---------|--------|\n")
	if len(s.Project.NonGoals) > 0 {
		for _, ng := range s.Project.NonGoals {
			fmt.Fprintf(&b, "| %s | Explicitly out of scope |\n", strings.TrimSpace(ng))
		}
	} else {
		b.WriteString("| — | No exclusions defined |\n")
	}
	b.WriteString("\n")

	// Traceability
	b.WriteString("## Traceability\n\n")
	b.WriteString("| Requirement | Phase | Status |\n")
	b.WriteString("|-------------|-------|--------|\n")
	for _, req := range reqs {
		fmt.Fprintf(&b, "| %s | TBD | Pending |\n", req.id)
	}
	b.WriteString("\n")

	total := len(reqs)
	if total == 0 {
		total = 1
	}
	fmt.Fprintf(&b, "**Coverage:**\n")
	fmt.Fprintf(&b, "- v1 requirements: %d total\n", total)
	b.WriteString("- Mapped to phases: 0\n")
	fmt.Fprintf(&b, "- Unmapped: %d\n\n", total)

	fmt.Fprintf(&b, "*Requirements defined: %s*\n", date)
	return strings.TrimSpace(b.String()) + "\n"
}

func renderGSDv1Config() string {
	return `{
  "mode": "interactive",
  "depth": "standard",
  "parallelization": true,
  "commit_docs": true,
  "model_profile": "quality",
  "workflow": {
    "research": true,
    "plan_check": true,
    "verifier": true,
    "auto_advance": false
  }
}
`
}

// ---------------------------------------------------------------------------
// GSD-2 (.gsd/)
// ---------------------------------------------------------------------------

func exportGSD2(s *spec.Spec, profile spec.PlanningProfile, root string, format Format) (*Result, error) {
	files := map[string]string{
		root + "/PROJECT.md":      renderGSD2Project(s, profile),
		root + "/STATE.md":        renderGSD2State(s),
		root + "/DECISIONS.md":    renderGSD2Decisions(s),
		root + "/REQUIREMENTS.md": renderGSD2Requirements(s),
	}
	mergeExportFiles(files, behaviorArtifactFiles(root, s))
	return &Result{Format: format, Files: files}, nil
}

func renderGSD2Project(s *spec.Spec, profile spec.PlanningProfile) string {
	var b strings.Builder

	b.WriteString("# Project\n\n")

	// What This Is
	b.WriteString("## What This Is\n\n")
	if desc := strings.TrimSpace(s.Project.Description); desc != "" {
		b.WriteString(desc)
		b.WriteString("\n")
	} else {
		b.WriteString("Describe the product and its target user.\n")
	}
	b.WriteString("\n")

	// Core Value
	b.WriteString("## Core Value\n\n")
	if len(s.Project.Goals) > 0 {
		b.WriteString(strings.TrimSpace(s.Project.Goals[0]))
		b.WriteString("\n")
	} else {
		b.WriteString("Define the ONE thing this product must do well.\n")
	}
	b.WriteString("\n")

	// Current State
	b.WriteString("## Current State\n\n")
	b.WriteString("New project. No milestones completed yet.\n\n")

	// Architecture / Key Patterns
	if s.Architecture != nil || s.Stack != nil {
		b.WriteString("## Architecture / Key Patterns\n\n")
		if s.Architecture != nil {
			if len(s.Architecture.Patterns) > 0 {
				b.WriteString("Patterns: ")
				b.WriteString(strings.Join(s.Architecture.Patterns, ", "))
				b.WriteString(". ")
			}
			if s.Architecture.Structure != "" {
				b.WriteString("Structure: ")
				b.WriteString(s.Architecture.Structure)
				b.WriteString(". ")
			}
			if s.Architecture.DataFlow != "" {
				b.WriteString("Data flow: ")
				b.WriteString(s.Architecture.DataFlow)
				b.WriteString(". ")
			}
		}
		if s.Stack != nil {
			parts := make([]string, 0, 4)
			if len(s.Stack.Languages) > 0 {
				parts = append(parts, strings.Join(s.Stack.Languages, ", "))
			}
			if len(s.Stack.Frameworks) > 0 {
				parts = append(parts, strings.Join(s.Stack.Frameworks, ", "))
			}
			if len(s.Stack.Databases) > 0 {
				parts = append(parts, strings.Join(s.Stack.Databases, ", "))
			}
			if len(parts) > 0 {
				b.WriteString("Stack: ")
				b.WriteString(strings.Join(parts, ", "))
				b.WriteString(". ")
			}
			if s.Stack.Deployment != "" {
				b.WriteString("Deployment: ")
				b.WriteString(s.Stack.Deployment)
				b.WriteString(".")
			}
		}
		b.WriteString("\n\n")
	}

	// Capability Contract
	b.WriteString("## Capability Contract\n\n")
	b.WriteString("See `.gsd/REQUIREMENTS.md` for the explicit capability contract, requirement status, and coverage mapping.\n\n")

	writeBehaviorFeatureSections(&b, "## Behavior Contract", behaviorFeatures(s), true)

	// Milestone Sequence
	b.WriteString("## Milestone Sequence\n\n")
	if len(s.Phases) > 0 {
		for _, phase := range s.Phases {
			name := strings.TrimSpace(phase.Name)
			if name == "" {
				continue
			}
			b.WriteString("- [ ] ")
			b.WriteString(name)
			if desc := strings.TrimSpace(phase.Description); desc != "" {
				b.WriteString(" — ")
				b.WriteString(desc)
			}
			b.WriteString("\n")
		}
	} else {
		b.WriteString("- [ ] M001: Define first milestone\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func renderGSD2State(s *spec.Spec) string {
	var b strings.Builder

	b.WriteString("# GSD State\n\n")
	b.WriteString("**Active Milestone:** none\n")
	b.WriteString("**Active Slice:** none\n")
	b.WriteString("**Active Task:** Initial planning\n")
	b.WriteString("**Phase:** New project exported from specit. Ready for milestone planning.\n\n")

	// Recent Decisions
	b.WriteString("## Recent Decisions\n")
	if s.Stack != nil {
		if len(s.Stack.Languages) > 0 {
			b.WriteString("- Stack: ")
			b.WriteString(strings.Join(s.Stack.Languages, ", "))
			if len(s.Stack.Frameworks) > 0 {
				b.WriteString(" with ")
				b.WriteString(strings.Join(s.Stack.Frameworks, ", "))
			}
			b.WriteString("\n")
		}
		if s.Stack.Deployment != "" {
			b.WriteString("- Deployment: ")
			b.WriteString(s.Stack.Deployment)
			b.WriteString("\n")
		}
	}
	if s.Constraints != nil {
		for _, rule := range s.Constraints.Always {
			b.WriteString("- Constraint: ")
			b.WriteString(strings.TrimSpace(rule))
			b.WriteString("\n")
		}
	}
	if s.Stack == nil && (s.Constraints == nil || len(s.Constraints.Always) == 0) {
		b.WriteString("- No decisions recorded yet.\n")
	}
	b.WriteString("\n")

	// Blockers
	b.WriteString("## Blockers\n")
	b.WriteString("- None.\n\n")

	// Next Action
	b.WriteString("## Next Action\n")
	if len(s.Phases) > 0 {
		b.WriteString("Plan first milestone: ")
		b.WriteString(strings.TrimSpace(s.Phases[0].Name))
		b.WriteString("\n")
	} else {
		b.WriteString("Define milestones and begin planning.\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func renderGSD2Decisions(s *spec.Spec) string {
	var b strings.Builder

	b.WriteString("# Decisions Register\n\n")
	b.WriteString("<!-- Append-only. Never edit or remove existing rows.\n")
	b.WriteString("     To reverse a decision, add a new row that supersedes it.\n")
	b.WriteString("     Read this file at the start of any planning or research phase. -->\n\n")

	b.WriteString("| # | When | Scope | Decision | Choice | Rationale | Revisable? |\n")
	b.WriteString("|---|------|-------|----------|--------|-----------|------------|\n")

	decisionNum := 1

	if s.Stack != nil {
		if len(s.Stack.Languages) > 0 {
			fmt.Fprintf(&b, "| D%03d | init | arch | Primary language | %s | Selected during specit interview | Yes |\n",
				decisionNum, strings.Join(s.Stack.Languages, ", "))
			decisionNum++
		}
		if len(s.Stack.Frameworks) > 0 {
			fmt.Fprintf(&b, "| D%03d | init | arch | Framework choice | %s | Selected during specit interview | Yes |\n",
				decisionNum, strings.Join(s.Stack.Frameworks, ", "))
			decisionNum++
		}
		if len(s.Stack.Databases) > 0 {
			fmt.Fprintf(&b, "| D%03d | init | arch | Database choice | %s | Selected during specit interview | Yes |\n",
				decisionNum, strings.Join(s.Stack.Databases, ", "))
			decisionNum++
		}
		if s.Stack.Deployment != "" {
			fmt.Fprintf(&b, "| D%03d | init | arch | Deployment target | %s | Selected during specit interview | Yes |\n",
				decisionNum, s.Stack.Deployment)
			decisionNum++
		}
	}
	if s.Architecture != nil {
		if len(s.Architecture.Patterns) > 0 {
			fmt.Fprintf(&b, "| D%03d | init | arch | Architecture patterns | %s | Selected during specit interview | Yes |\n",
				decisionNum, strings.Join(s.Architecture.Patterns, ", "))
			decisionNum++
		}
		if s.Architecture.Structure != "" {
			fmt.Fprintf(&b, "| D%03d | init | arch | Project structure | %s | Selected during specit interview | Yes |\n",
				decisionNum, s.Architecture.Structure)
			decisionNum++
		}
	}
	if s.Constraints != nil {
		for _, rule := range s.Constraints.Never {
			fmt.Fprintf(&b, "| D%03d | init | scope | Hard constraint | Never: %s | User-defined constraint | No |\n",
				decisionNum, strings.TrimSpace(rule))
			decisionNum++
		}
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func renderGSD2Requirements(s *spec.Spec) string {
	var b strings.Builder
	name := projectName(s)

	b.WriteString("# Requirements\n\n")
	b.WriteString("This file is the explicit capability and coverage contract for the project.\n\n")
	b.WriteString("Use it to track what is actively in scope, what has been validated by completed work, what is intentionally deferred, and what is explicitly out of scope.\n\n")
	b.WriteString("Guidelines:\n")
	b.WriteString("- Keep requirements capability-oriented, not a giant feature wishlist.\n")
	b.WriteString("- Requirements should be atomic, testable, and stated in plain language.\n")
	b.WriteString("- Every **Active** requirement should be mapped to a slice, deferred, blocked with reason, or moved out of scope.\n\n")

	// Active
	b.WriteString("## Active\n\n")
	type gsd2Req struct {
		id    string
		class string
		desc  string
	}
	var activeReqs []gsd2Req
	reqNum := 1

	for _, goal := range s.Project.Goals {
		id := fmt.Sprintf("R%03d", reqNum)
		activeReqs = append(activeReqs, gsd2Req{id, "core-capability", strings.TrimSpace(goal)})
		reqNum++
	}
	if s.Constraints != nil {
		for _, rule := range s.Constraints.Always {
			id := fmt.Sprintf("R%03d", reqNum)
			activeReqs = append(activeReqs, gsd2Req{id, "quality-attribute", strings.TrimSpace(rule)})
			reqNum++
		}
		for _, rule := range s.Constraints.Security {
			id := fmt.Sprintf("R%03d", reqNum)
			activeReqs = append(activeReqs, gsd2Req{id, "security", strings.TrimSpace(rule)})
			reqNum++
		}
		for _, rule := range s.Constraints.Performance {
			id := fmt.Sprintf("R%03d", reqNum)
			activeReqs = append(activeReqs, gsd2Req{id, "performance", strings.TrimSpace(rule)})
			reqNum++
		}
	}

	if len(activeReqs) > 0 {
		for _, req := range activeReqs {
			fmt.Fprintf(&b, "### %s — %s\n", req.id, req.desc)
			fmt.Fprintf(&b, "- Class: %s\n", req.class)
			b.WriteString("- Status: active\n")
			fmt.Fprintf(&b, "- Description: %s\n", req.desc)
			b.WriteString("- Source: specit interview\n")
			b.WriteString("- Primary owning slice: TBD\n")
			b.WriteString("- Validation: unmapped\n\n")
		}
	} else {
		b.WriteString("No active requirements defined yet.\n\n")
	}

	writeBehaviorScenarioSections(&b, "## Behavior Scenarios", behaviorFeatures(s), "B")

	// Out of Scope
	b.WriteString("## Out of Scope\n\n")
	if len(s.Project.NonGoals) > 0 {
		for i, ng := range s.Project.NonGoals {
			id := fmt.Sprintf("R%03d", reqNum+i)
			fmt.Fprintf(&b, "### %s — %s\n", id, strings.TrimSpace(ng))
			b.WriteString("- Class: constraint\n")
			b.WriteString("- Status: out-of-scope\n")
			fmt.Fprintf(&b, "- Description: %s\n", strings.TrimSpace(ng))
			b.WriteString("- Source: specit interview\n")
			b.WriteString("- Validation: n/a\n\n")
		}
	} else {
		b.WriteString("No explicit exclusions defined.\n\n")
	}

	// Traceability
	b.WriteString("## Traceability\n\n")
	b.WriteString("| ID | Class | Status | Primary owner | Proof |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, req := range activeReqs {
		fmt.Fprintf(&b, "| %s | %s | active | TBD | unmapped |\n", req.id, req.class)
	}
	b.WriteString("\n")

	// Coverage Summary
	b.WriteString("## Coverage Summary\n\n")
	fmt.Fprintf(&b, "- Active requirements: %d\n", len(activeReqs))
	b.WriteString("- Mapped to slices: 0\n")
	fmt.Fprintf(&b, "- Unmapped active requirements: %d\n", len(activeReqs))

	_ = name // used by callers if needed
	return strings.TrimSpace(b.String()) + "\n"
}

// ---------------------------------------------------------------------------
// SpecIt (.specit/) — our own native format
// ---------------------------------------------------------------------------

func exportSpecIt(s *spec.Spec, profile spec.PlanningProfile, root string, format Format) (*Result, error) {
	now := time.Now().Format("2006-01-02")
	files := map[string]string{
		root + "/PROJECT.md":   renderSpecItProject(s, profile),
		root + "/ROADMAP.md":   renderSpecItRoadmap(s, profile),
		root + "/STATE.md":     renderSpecItState(s, profile, now),
		root + "/DECISIONS.md": renderSpecItDecisions(s, profile),
	}
	mergeExportFiles(files, behaviorArtifactFiles(root, s))
	return &Result{Format: format, Files: files}, nil
}

func renderSpecItProject(s *spec.Spec, profile spec.PlanningProfile) string {
	var b strings.Builder
	name := projectName(s)

	b.WriteString("# ")
	b.WriteString(name)
	b.WriteString("\n\n")

	b.WriteString("## Planning Brief\n")
	if desc := strings.TrimSpace(s.Project.Description); desc != "" {
		b.WriteString(desc)
		b.WriteString("\n\n")
	}

	b.WriteString("## SpecIt Execution Contract\n")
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
	writeBehaviorFeatureSections(&b, "## Behavior Specs", behaviorFeatures(s), true)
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

func renderSpecItRoadmap(s *spec.Spec, profile spec.PlanningProfile) string {
	var b strings.Builder

	b.WriteString("# Implementation Roadmap\n\n")

	if strings.TrimSpace(profile.Summary) != "" {
		b.WriteString(profile.Summary)
		b.WriteString("\n\n")
	}

	writeBehaviorScenarioSections(&b, "## Acceptance Scenarios", behaviorFeatures(s), "SCN")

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
		}
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func renderSpecItState(s *spec.Spec, profile spec.PlanningProfile, date string) string {
	var b strings.Builder

	b.WriteString("# Handoff State\n\n")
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

func renderSpecItDecisions(s *spec.Spec, profile spec.PlanningProfile) string {
	var b strings.Builder

	b.WriteString("# Decision Log\n\n")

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

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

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

func projectName(s *spec.Spec) string {
	name := strings.TrimSpace(s.Project.Name)
	if name == "" {
		name = "Project"
	}
	return name
}

func defaultGSDPhases() []spec.Phase {
	return []spec.Phase{
		{Name: "Foundation", Description: "Set up project scaffolding, core dependencies, and baseline architecture.", Status: "planned"},
		{Name: "Core Build", Description: "Ship the primary user flow end to end.", Status: "planned"},
		{Name: "Validation", Description: "Test the highest-risk flows and tighten quality gaps.", Status: "planned"},
		{Name: "Launch", Description: "Prepare deployment, docs, and rollout notes.", Status: "planned"},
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

func flattenConstraintsLabeled(c *spec.Constraints) []string {
	if c == nil {
		return nil
	}
	var out []string
	for _, r := range c.Always {
		out = append(out, "**Always**: "+strings.TrimSpace(r))
	}
	for _, r := range c.Never {
		out = append(out, "**Never**: "+strings.TrimSpace(r))
	}
	for _, r := range c.Security {
		out = append(out, "**Security**: "+strings.TrimSpace(r))
	}
	for _, r := range c.Performance {
		out = append(out, "**Performance**: "+strings.TrimSpace(r))
	}
	for _, r := range c.Accessibility {
		out = append(out, "**Accessibility**: "+strings.TrimSpace(r))
	}
	if len(c.Custom) > 0 {
		keys := make([]string, 0, len(c.Custom))
		for k := range c.Custom {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			out = append(out, "**"+k+"**: "+strings.TrimSpace(c.Custom[k]))
		}
	}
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

func stackDecisionRows(stack *spec.Stack) []string {
	if stack == nil {
		return nil
	}
	var rows []string
	if len(stack.Languages) > 0 {
		rows = append(rows, fmt.Sprintf("| Primary language: %s | Selected during specit interview | — |", strings.Join(stack.Languages, ", ")))
	}
	if len(stack.Frameworks) > 0 {
		rows = append(rows, fmt.Sprintf("| Framework: %s | Selected during specit interview | — |", strings.Join(stack.Frameworks, ", ")))
	}
	if len(stack.Databases) > 0 {
		rows = append(rows, fmt.Sprintf("| Database: %s | Selected during specit interview | — |", strings.Join(stack.Databases, ", ")))
	}
	if stack.Deployment != "" {
		rows = append(rows, fmt.Sprintf("| Deployment: %s | Selected during specit interview | — |", stack.Deployment))
	}
	return rows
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

func architectureDecisionRows(architecture *spec.Architecture) []string {
	if architecture == nil {
		return nil
	}
	var rows []string
	if len(architecture.Patterns) > 0 {
		rows = append(rows, fmt.Sprintf("| Architecture: %s | Selected during specit interview | — |", strings.Join(architecture.Patterns, ", ")))
	}
	if architecture.Structure != "" {
		rows = append(rows, fmt.Sprintf("| Structure: %s | Selected during specit interview | — |", architecture.Structure))
	}
	return rows
}

func behaviorFeatures(s *spec.Spec) []spec.BehaviorFeature {
	if s == nil || s.Behaviors == nil || len(s.Behaviors.Features) == 0 {
		return nil
	}

	out := make([]spec.BehaviorFeature, 0, len(s.Behaviors.Features))
	for _, feature := range s.Behaviors.Features {
		name := strings.TrimSpace(feature.Feature)
		summary := strings.TrimSpace(feature.Summary)
		actors := compactStrings(feature.Actors)
		scenarios := make([]spec.BehaviorScenario, 0, len(feature.Scenarios))
		for _, scenario := range feature.Scenarios {
			if isEmptyBehaviorScenario(scenario) {
				continue
			}
			scenario.Name = strings.TrimSpace(scenario.Name)
			scenario.Goal = strings.TrimSpace(scenario.Goal)
			scenario.Given = compactStrings(scenario.Given)
			scenario.When = compactStrings(scenario.When)
			scenario.Then = compactStrings(scenario.Then)
			scenario.AcceptanceCriteria = compactStrings(scenario.AcceptanceCriteria)
			scenario.TestLevel = strings.TrimSpace(scenario.TestLevel)
			scenario.Priority = strings.TrimSpace(scenario.Priority)
			scenarios = append(scenarios, scenario)
		}
		if name == "" && summary == "" && len(actors) == 0 && len(scenarios) == 0 {
			continue
		}
		feature.Feature = name
		feature.Summary = summary
		feature.Actors = actors
		feature.Scenarios = scenarios
		out = append(out, feature)
	}

	return out
}

func writeBehaviorFeatureSections(b *strings.Builder, heading string, features []spec.BehaviorFeature, includeScenarios bool) {
	if len(features) == 0 {
		return
	}

	b.WriteString(heading)
	b.WriteString("\n\n")
	for _, feature := range features {
		title := feature.Feature
		if title == "" {
			title = "Behavior Area"
		}
		b.WriteString("### ")
		b.WriteString(title)
		b.WriteString("\n")
		if feature.Summary != "" {
			b.WriteString(feature.Summary)
			b.WriteString("\n")
		}
		if len(feature.Actors) > 0 {
			b.WriteString("- Actors: ")
			b.WriteString(strings.Join(feature.Actors, ", "))
			b.WriteString("\n")
		}
		if includeScenarios && len(feature.Scenarios) > 0 {
			b.WriteString("- Scenarios:\n")
			for _, scenario := range feature.Scenarios {
				b.WriteString("  - ")
				b.WriteString(scenario.Name)
				if scenario.Goal != "" {
					b.WriteString(": ")
					b.WriteString(scenario.Goal)
				}
				if scenario.TestLevel != "" || scenario.Priority != "" {
					parts := make([]string, 0, 2)
					if scenario.TestLevel != "" {
						parts = append(parts, "level "+scenario.TestLevel)
					}
					if scenario.Priority != "" {
						parts = append(parts, "priority "+scenario.Priority)
					}
					b.WriteString(" (")
					b.WriteString(strings.Join(parts, ", "))
					b.WriteString(")")
				}
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}
}

func writeBehaviorScenarioSections(b *strings.Builder, heading string, features []spec.BehaviorFeature, prefix string) {
	if len(features) == 0 {
		return
	}

	scenarioNumber := 1
	b.WriteString(heading)
	b.WriteString("\n\n")
	for _, feature := range features {
		for _, scenario := range feature.Scenarios {
			id := fmt.Sprintf("%s-%02d", prefix, scenarioNumber)
			title := scenario.Name
			if title == "" {
				title = "Acceptance scenario"
			}
			fmt.Fprintf(b, "### %s — %s\n", id, title)
			if feature.Feature != "" {
				b.WriteString("- Feature: ")
				b.WriteString(feature.Feature)
				b.WriteString("\n")
			}
			if scenario.Goal != "" {
				b.WriteString("- Goal: ")
				b.WriteString(scenario.Goal)
				b.WriteString("\n")
			}
			if scenario.TestLevel != "" {
				b.WriteString("- Test level: ")
				b.WriteString(scenario.TestLevel)
				b.WriteString("\n")
			}
			if scenario.Priority != "" {
				b.WriteString("- Priority: ")
				b.WriteString(scenario.Priority)
				b.WriteString("\n")
			}
			writeBehaviorList(b, "Given", scenario.Given)
			writeBehaviorList(b, "When", scenario.When)
			writeBehaviorList(b, "Then", scenario.Then)
			writeBehaviorList(b, "Acceptance criteria", scenario.AcceptanceCriteria)
			b.WriteString("\n")
			scenarioNumber++
		}
	}
}

func writeBehaviorList(b *strings.Builder, label string, values []string) {
	if len(values) == 0 {
		return
	}
	b.WriteString("- ")
	b.WriteString(label)
	b.WriteString(":\n")
	for _, value := range values {
		b.WriteString("  - ")
		b.WriteString(value)
		b.WriteString("\n")
	}
}

func compactStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
	}
	return out
}

func isEmptyBehaviorScenario(scenario spec.BehaviorScenario) bool {
	return strings.TrimSpace(scenario.Name) == "" &&
		strings.TrimSpace(scenario.Goal) == "" &&
		len(compactStrings(scenario.Given)) == 0 &&
		len(compactStrings(scenario.When)) == 0 &&
		len(compactStrings(scenario.Then)) == 0 &&
		len(compactStrings(scenario.AcceptanceCriteria)) == 0 &&
		strings.TrimSpace(scenario.TestLevel) == "" &&
		strings.TrimSpace(scenario.Priority) == ""
}

func behaviorArtifactFiles(root string, s *spec.Spec) map[string]string {
	features := behaviorFeatures(s)
	if len(features) == 0 {
		return nil
	}

	files := map[string]string{
		root + "/BEHAVIORS.md": renderBehaviorArtifactIndex(features),
	}

	for i, feature := range features {
		fileName := fmt.Sprintf("%s/acceptance/%02d-%s.feature", root, i+1, slugifyBehaviorName(feature.Feature))
		files[fileName] = renderFeatureFile(feature)
	}

	return files
}

func renderBehaviorArtifactIndex(features []spec.BehaviorFeature) string {
	var b strings.Builder

	b.WriteString("# Behavior Specs\n\n")
	b.WriteString("This file is the shared acceptance contract for the planning bundle.\n\n")
	b.WriteString("Artifacts:\n")
	b.WriteString("- `acceptance/*.feature` contains lightweight executable-style behavior scaffolds.\n")
	b.WriteString("- Keep scenarios focused on user-visible outcomes and acceptance boundaries.\n")
	b.WriteString("- Expand runner-specific implementation later without changing the behavior contract.\n\n")

	for i, feature := range features {
		title := feature.Feature
		if title == "" {
			title = fmt.Sprintf("Behavior Area %d", i+1)
		}
		b.WriteString("## ")
		b.WriteString(title)
		b.WriteString("\n")
		if feature.Summary != "" {
			b.WriteString(feature.Summary)
			b.WriteString("\n")
		}
		if len(feature.Actors) > 0 {
			b.WriteString("- Actors: ")
			b.WriteString(strings.Join(feature.Actors, ", "))
			b.WriteString("\n")
		}
		b.WriteString("- Scaffold: `acceptance/")
		fmt.Fprintf(&b, "%02d-%s.feature`\n", i+1, slugifyBehaviorName(feature.Feature))
		if len(feature.Scenarios) > 0 {
			b.WriteString("- Scenarios:\n")
			for _, scenario := range feature.Scenarios {
				b.WriteString("  - ")
				b.WriteString(scenario.Name)
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func renderFeatureFile(feature spec.BehaviorFeature) string {
	var b strings.Builder

	title := feature.Feature
	if title == "" {
		title = "Behavior Area"
	}
	b.WriteString("Feature: ")
	b.WriteString(title)
	b.WriteString("\n")
	if feature.Summary != "" {
		b.WriteString("  ")
		b.WriteString(feature.Summary)
		b.WriteString("\n")
	}
	if len(feature.Actors) > 0 {
		b.WriteString("  # Actors: ")
		b.WriteString(strings.Join(feature.Actors, ", "))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	for _, scenario := range feature.Scenarios {
		title := scenario.Name
		if title == "" {
			title = "Acceptance scenario"
		}
		b.WriteString("  Scenario: ")
		b.WriteString(title)
		b.WriteString("\n")
		if scenario.Goal != "" {
			b.WriteString("    # Goal: ")
			b.WriteString(scenario.Goal)
			b.WriteString("\n")
		}
		if scenario.TestLevel != "" || scenario.Priority != "" {
			parts := make([]string, 0, 2)
			if scenario.TestLevel != "" {
				parts = append(parts, "level="+scenario.TestLevel)
			}
			if scenario.Priority != "" {
				parts = append(parts, "priority="+scenario.Priority)
			}
			b.WriteString("    # ")
			b.WriteString(strings.Join(parts, ", "))
			b.WriteString("\n")
		}
		writeFeatureSteps(&b, "Given", scenario.Given)
		writeFeatureSteps(&b, "When", scenario.When)
		writeFeatureSteps(&b, "Then", scenario.Then)
		if len(scenario.AcceptanceCriteria) > 0 {
			for i, criterion := range scenario.AcceptanceCriteria {
				keyword := "And"
				if len(scenario.Then) == 0 && i == 0 {
					keyword = "Then"
				}
				b.WriteString("    ")
				b.WriteString(keyword)
				b.WriteString(" ")
				b.WriteString(criterion)
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func writeFeatureSteps(b *strings.Builder, keyword string, values []string) {
	for i, value := range values {
		stepKeyword := keyword
		if i > 0 {
			stepKeyword = "And"
		}
		b.WriteString("    ")
		b.WriteString(stepKeyword)
		b.WriteString(" ")
		b.WriteString(value)
		b.WriteString("\n")
	}
}

func slugifyBehaviorName(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return "behavior-area"
	}

	var b strings.Builder
	lastDash := false
	for _, r := range raw {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if lastDash || b.Len() == 0 {
				continue
			}
			b.WriteByte('-')
			lastDash = true
		}
	}

	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "behavior-area"
	}
	return out
}

func mergeExportFiles(dst, src map[string]string) {
	for path, content := range src {
		dst[path] = content
	}
}
