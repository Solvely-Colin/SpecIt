package interview

import (
	"strings"

	"github.com/Solvely-Colin/specit/internal/planning"
	"github.com/Solvely-Colin/specit/internal/spec"
	"gopkg.in/yaml.v3"
)

func (e *Engine) ApplyAnswers() *spec.Spec {
	return e.ApplyAnswersFallback()
}

func (e *Engine) ApplyAnswersFallback() *spec.Spec {
	out := cloneCurrentSpec(e.state.Spec)
	if out == nil {
		out = &spec.Spec{
			Version: "1.0",
			Project: spec.Project{},
		}
	}
	if strings.TrimSpace(out.Version) == "" {
		out.Version = "1.0"
	}

	answers := map[string][]Answer{}
	for _, a := range e.answers {
		answers[a.QuestionID] = append(answers[a.QuestionID], a)
	}

	if v := lastValue(answers, "vision_what"); v != "" {
		out.Project.Description = v
		if name := deriveProjectName(v); name != "" {
			out.Project.Name = name
		}
	}
	if v := lastValue(answers, "vision_why"); v != "" {
		out.Project.Goals = append(out.Project.Goals, splitList(v)...)
	}
	if v := lastValue(answers, "vision_who"); v != "" {
		out.Project.Goals = append(out.Project.Goals, "Primary audience: "+v)
	}
	if v := lastValue(answers, "vision_non_goals"); v != "" {
		out.Project.NonGoals = append(out.Project.NonGoals, splitList(v)...)
	}

	stack := &spec.Stack{}
	stack.Languages = splitList(lastValue(answers, "stack_languages"))
	stack.Frameworks = splitList(lastValue(answers, "stack_frameworks"))
	dbAnswer := lastValue(answers, "stack_database")
	if dbAnswer == "" {
		dbAnswer = lastValue(answers, "stack_databases")
	}
	stack.Databases = splitList(dbAnswer)
	stack.Infrastructure = splitList(lastValue(answers, "stack_infrastructure"))
	stack.Deployment = lastValue(answers, "stack_deployment")
	if len(stack.Languages) > 0 || len(stack.Frameworks) > 0 || len(stack.Databases) > 0 || len(stack.Infrastructure) > 0 || stack.Deployment != "" {
		out.Stack = stack
	}

	architecture := &spec.Architecture{}
	architecture.Patterns = splitList(lastValue(answers, "arch_patterns"))
	architecture.Structure = lastValue(answers, "arch_structure")
	architecture.DataFlow = lastValue(answers, "arch_data_flow")
	if v := lastValue(answers, "arch_modules"); v != "" {
		for _, name := range splitList(v) {
			architecture.Modules = append(architecture.Modules, spec.Module{Name: name})
		}
	}
	if len(architecture.Patterns) > 0 || architecture.Structure != "" || len(architecture.Modules) > 0 || architecture.DataFlow != "" {
		out.Architecture = architecture
	}

	style := &spec.Style{}
	if v := lastValue(answers, "style_formatting"); v != "" {
		style.Formatting = map[string]string{"general": v}
	}
	if v := lastValue(answers, "style_naming"); v != "" {
		style.Naming = map[string]string{"general": v}
	}
	style.Patterns = splitList(lastValue(answers, "style_patterns"))
	if len(style.Formatting) > 0 || len(style.Naming) > 0 || len(style.Patterns) > 0 {
		out.Style = style
	}

	constraints := &spec.Constraints{}
	constraints.Always = splitList(lastValue(answers, "constraints_always"))
	constraints.Never = splitList(lastValue(answers, "constraints_never"))
	constraints.Security = splitList(lastValue(answers, "constraints_security"))
	constraints.Performance = splitList(lastValue(answers, "constraints_performance"))
	constraints.Accessibility = splitList(lastValue(answers, "constraints_accessibility"))
	if len(constraints.Always) > 0 || len(constraints.Never) > 0 || len(constraints.Security) > 0 || len(constraints.Performance) > 0 || len(constraints.Accessibility) > 0 {
		out.Constraints = constraints
	}

	domain := &spec.Domain{}
	domain.Context = lastValue(answers, "domain_context")
	domain.Terminology = parseTerminology(lastValue(answers, "domain_terms"))
	if domain.Context != "" || len(domain.Terminology) > 0 {
		out.Domain = domain
	}

	if v := strings.ToLower(strings.TrimSpace(lastValue(answers, "phases_want"))); v == "yes" || v == "y" || v == "true" {
		if len(out.Phases) == 0 {
			out.Phases = []spec.Phase{
				{Name: "Discovery", Status: "planned"},
				{Name: "Core Build", Status: "planned"},
				{Name: "Validation", Status: "planned"},
				{Name: "Launch", Status: "planned"},
			}
		}
	}

	behaviors := buildBehaviorsFromAnswers(out, answers)
	if behaviors != nil {
		out.Behaviors = behaviors
	}

	planning := buildPlanningFromAnswers(out, answers)
	if planning != nil {
		out.Planning = planning
	}

	e.state.Spec = out
	return out
}

func (e *Engine) ApplyPatch(patch *SpecPatch) error {
	if patch == nil {
		return nil
	}
	if e.state.Spec == nil {
		e.state.Spec = &spec.Spec{Version: "1.0", Project: spec.Project{}}
	}
	if err := patch.Apply(e.state.Spec); err != nil {
		return err
	}
	return nil
}

func lastValue(answers map[string][]Answer, id string) string {
	items := answers[id]
	if len(items) == 0 {
		return ""
	}
	for i := len(items) - 1; i >= 0; i-- {
		if strings.TrimSpace(items[i].Value) != "" {
			return strings.TrimSpace(items[i].Value)
		}
		if len(items[i].Values) > 0 {
			return strings.Join(items[i].Values, ", ")
		}
	}
	return ""
}

func splitList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	normalized := strings.NewReplacer("\n", ",", ";", ",", "|", ",").Replace(raw)
	parts := strings.Split(normalized, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		item := strings.TrimSpace(p)
		if item == "" {
			continue
		}
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func parseTerminology(raw string) map[string]string {
	items := splitList(raw)
	if len(items) == 0 {
		return nil
	}
	out := map[string]string{}
	for _, item := range items {
		parts := strings.SplitN(item, ":", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.TrimSpace(parts[1])
		if k == "" || v == "" {
			continue
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// deriveProjectName extracts a project name only from explicit naming signals
// (e.g., "it's called Foo", quoted names, or short 1-4 word answers that look
// like a name). It does NOT truncate long descriptions into names.
func deriveProjectName(desc string) string {
	clean := strings.TrimSpace(desc)
	if clean == "" {
		return ""
	}
	return extractProjectNameCandidate(clean)
}

func cloneCurrentSpec(current *spec.Spec) *spec.Spec {
	if current == nil {
		return nil
	}

	data, err := yaml.Marshal(current)
	if err != nil {
		return nil
	}

	var cloned spec.Spec
	if err := yaml.Unmarshal(data, &cloned); err != nil {
		return nil
	}

	return &cloned
}

func buildPlanningFromAnswers(current *spec.Spec, answers map[string][]Answer) *spec.Planning {
	wantPlan := wantsRoadmap(lastValue(answers, "phases_want"))
	framework := normalizePlanningFramework(lastValue(answers, "planning_framework"))
	summary := strings.TrimSpace(lastValue(answers, "planning_preferences"))
	deliverables := splitList(lastValue(answers, "planning_deliverables"))

	if !wantPlan && framework == "" && summary == "" && len(deliverables) == 0 {
		if current == nil || current.Planning == nil {
			return nil
		}
		return current.Planning
	}

	if framework == "" {
		framework = "specit"
	}

	profile := spec.PlanningProfile{
		ID:           planningProfileID(framework),
		Framework:    framework,
		Label:        planningProfileLabel(framework),
		Summary:      summary,
		Deliverables: deliverables,
	}
	if current != nil {
		profile.Goals = append([]string(nil), current.Project.Goals...)
	}

	if current != nil && current.Constraints != nil {
		profile.Constraints = append(profile.Constraints, current.Constraints.Always...)
	}
	if len(profile.Deliverables) == 0 {
		profile.Deliverables = defaultDeliverablesForFramework(framework)
	}
	if strings.TrimSpace(profile.Summary) == "" {
		profile.Summary = defaultPlanningSummary(framework)
	}

	planning := &spec.Planning{ActiveProfile: profile.ID}
	if current != nil && current.Planning != nil {
		planning.Profiles = append(planning.Profiles, current.Planning.Profiles...)
	}
	replaceOrAppendPlanningProfile(&planning.Profiles, profile)
	return planning
}

func buildBehaviorsFromAnswers(current *spec.Spec, answers map[string][]Answer) *spec.Behaviors {
	flows := splitList(lastValue(answers, "behavior_flows"))
	acceptance := splitList(lastValue(answers, "behavior_acceptance"))
	edgeCases := splitList(lastValue(answers, "behavior_edge_cases"))

	if len(flows) == 0 && len(acceptance) == 0 && len(edgeCases) == 0 {
		if current == nil || current.Behaviors == nil {
			return nil
		}
		return current.Behaviors
	}

	featureName := "Core Behavior"
	if current != nil && strings.TrimSpace(current.Project.Name) != "" {
		featureName = strings.TrimSpace(current.Project.Name) + " core flows"
	}

	featureSummary := ""
	if current != nil {
		featureSummary = strings.TrimSpace(current.Project.Description)
	}

	scenarios := make([]spec.BehaviorScenario, 0, len(flows))
	for _, flow := range flows {
		scenario := spec.BehaviorScenario{
			Name:      flow,
			Goal:      flow,
			TestLevel: "integration",
			Priority:  "critical",
		}
		if len(acceptance) > 0 {
			scenario.AcceptanceCriteria = append([]string(nil), acceptance...)
		}
		if len(edgeCases) > 0 {
			scenario.Then = append([]string(nil), edgeCases...)
		}
		scenarios = append(scenarios, scenario)
	}

	if len(scenarios) == 0 {
		scenario := spec.BehaviorScenario{
			Name:      "Primary acceptance flow",
			TestLevel: "integration",
			Priority:  "critical",
		}
		if len(acceptance) > 0 {
			scenario.AcceptanceCriteria = append([]string(nil), acceptance...)
		}
		if len(edgeCases) > 0 {
			scenario.Then = append([]string(nil), edgeCases...)
		}
		scenarios = append(scenarios, scenario)
	}

	behaviors := &spec.Behaviors{
		Features: []spec.BehaviorFeature{{
			Feature:   featureName,
			Summary:   featureSummary,
			Scenarios: scenarios,
		}},
	}

	if current != nil && current.Behaviors != nil && len(current.Behaviors.Features) > 0 {
		replaceOrAppendBehaviorFeature(&current.Behaviors.Features, behaviors.Features[0])
		return current.Behaviors
	}

	return behaviors
}

func replaceOrAppendBehaviorFeature(features *[]spec.BehaviorFeature, feature spec.BehaviorFeature) {
	if features == nil {
		return
	}
	for i := range *features {
		existing := (*features)[i]
		if strings.EqualFold(strings.TrimSpace(existing.Feature), strings.TrimSpace(feature.Feature)) {
			(*features)[i] = feature
			return
		}
	}
	*features = append(*features, feature)
}

func wantsRoadmap(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "yes", "y", "true":
		return true
	default:
		return false
	}
}

func normalizePlanningFramework(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	return planning.Normalize(raw)
}

func planningProfileID(framework string) string {
	return planning.Normalize(framework)
}

func planningProfileLabel(framework string) string {
	return planning.Label(framework)
}

func defaultPlanningSummary(framework string) string {
	return planning.Summary(framework)
}

func defaultDeliverablesForFramework(framework string) []string {
	return planning.DefaultDeliverables(framework)
}

func sanitizePlanningID(raw string) string {
	return planning.Normalize(raw)
}

func replaceOrAppendPlanningProfile(profiles *[]spec.PlanningProfile, profile spec.PlanningProfile) {
	if profiles == nil {
		return
	}

	for i := range *profiles {
		existing := (*profiles)[i]
		if existing.ID == profile.ID || existing.Framework == profile.Framework {
			(*profiles)[i] = profile
			return
		}
	}

	*profiles = append(*profiles, profile)
}
