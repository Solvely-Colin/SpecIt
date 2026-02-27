package interview

import (
	"strings"

	"github.com/Solvely-Colin/specit/internal/spec"
)

func (e *Engine) ApplyAnswers() *spec.Spec {
	out := &spec.Spec{
		Version: "1.0",
		Project: spec.Project{
			Name: "Project",
		},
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

	stack := &spec.Stack{}
	stack.Languages = splitList(lastValue(answers, "stack_languages"))
	stack.Frameworks = splitList(lastValue(answers, "stack_frameworks"))
	stack.Databases = splitList(lastValue(answers, "stack_database"))
	stack.Deployment = lastValue(answers, "stack_deployment")
	if len(stack.Languages) > 0 || len(stack.Frameworks) > 0 || len(stack.Databases) > 0 || stack.Deployment != "" {
		out.Stack = stack
	}

	architecture := &spec.Architecture{}
	architecture.Patterns = splitList(lastValue(answers, "arch_patterns"))
	architecture.Structure = lastValue(answers, "arch_structure")
	if v := strings.ToLower(strings.TrimSpace(lastValue(answers, "arch_services"))); v == "yes" || v == "y" || v == "true" {
		architecture.Services = []spec.Service{{Name: "service", Path: ".", Description: "Monorepo includes multiple services"}}
	}
	if len(architecture.Patterns) > 0 || architecture.Structure != "" || len(architecture.Services) > 0 {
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
	if len(constraints.Always) > 0 || len(constraints.Never) > 0 || len(constraints.Security) > 0 {
		out.Constraints = constraints
	}

	domain := &spec.Domain{}
	domain.Context = lastValue(answers, "domain_context")
	domain.Terminology = parseTerminology(lastValue(answers, "domain_terms"))
	if domain.Context != "" || len(domain.Terminology) > 0 {
		out.Domain = domain
	}

	if v := strings.ToLower(strings.TrimSpace(lastValue(answers, "phases_want"))); v == "yes" || v == "y" || v == "true" {
		out.Phases = []spec.Phase{
			{Name: "Discovery", Status: "planned"},
			{Name: "Core Build", Status: "planned"},
			{Name: "Validation", Status: "planned"},
			{Name: "Launch", Status: "planned"},
		}
	}

	e.spec = out
	return out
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

func deriveProjectName(desc string) string {
	clean := strings.TrimSpace(desc)
	if clean == "" {
		return ""
	}
	if len(clean) > 48 {
		clean = clean[:48]
	}
	clean = strings.TrimSpace(clean)
	if strings.HasSuffix(clean, ".") {
		clean = strings.TrimSuffix(clean, ".")
	}
	if clean == "" {
		return ""
	}
	return clean
}
