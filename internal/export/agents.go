package export

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Solvely-Colin/specit/internal/spec"
)

type AgentsExporter struct{}

func NewAgentsExporter() *AgentsExporter {
	return &AgentsExporter{}
}

func (e *AgentsExporter) Format() Format {
	return FormatAgentsMD
}

func (e *AgentsExporter) Name() string {
	return "AGENTS.md"
}

func (e *AgentsExporter) Export(s *spec.Spec) (*Result, error) {
	if s == nil {
		return nil, fmt.Errorf("spec is nil")
	}

	var b strings.Builder

	name := strings.TrimSpace(s.Project.Name)
	if name == "" {
		name = "Project"
	}
	b.WriteString("# ")
	b.WriteString(name)
	b.WriteString("\n\n")

	if desc := strings.TrimSpace(s.Project.Description); desc != "" {
		b.WriteString(desc)
		b.WriteString("\n\n")
	}

	if len(s.Project.Goals) > 0 {
		b.WriteString("## Goals\n")
		writeBullets(&b, s.Project.Goals)
		b.WriteString("\n")
	}

	if len(s.Project.NonGoals) > 0 {
		b.WriteString("## Non-Goals\n")
		writeBullets(&b, s.Project.NonGoals)
		b.WriteString("\n")
	}

	writeAgentsStack(&b, s.Stack)
	writeAgentsArchitecture(&b, s.Architecture)
	writeAgentsStyle(&b, s.Style)
	writeAgentsConstraints(&b, s.Constraints)
	writeAgentsDomain(&b, s.Domain)
	writePlanningProfileSection(&b, s.ActivePlanningProfile(), "Planning Profile")

	if len(s.Phases) > 0 {
		b.WriteString("## Delivery Phases\n")
		for _, phase := range s.Phases {
			title := strings.TrimSpace(phase.Name)
			if title == "" {
				continue
			}
			b.WriteString("### ")
			b.WriteString(title)
			b.WriteString("\n")
			if phase.Status != "" {
				b.WriteString("- Status: ")
				b.WriteString(phase.Status)
				b.WriteString("\n")
			}
			if phase.Description != "" {
				b.WriteString("- ")
				b.WriteString(phase.Description)
				b.WriteString("\n")
			}
			if len(phase.Tasks) > 0 {
				b.WriteString("- Tasks:\n")
				for _, t := range phase.Tasks {
					if strings.TrimSpace(t) == "" {
						continue
					}
					b.WriteString("  - ")
					b.WriteString(strings.TrimSpace(t))
					b.WriteString("\n")
				}
			}
			b.WriteString("\n")
		}
	}

	if s.Agents != nil && (len(s.Agents.Rules) > 0 || len(s.Agents.Boundaries) > 0) {
		b.WriteString("## Agent Coordination\n")
		if len(s.Agents.Rules) > 0 {
			b.WriteString("### Rules\n")
			writeBullets(&b, s.Agents.Rules)
			b.WriteString("\n")
		}
		if len(s.Agents.Boundaries) > 0 {
			b.WriteString("### Boundaries\n")
			for _, boundary := range s.Agents.Boundaries {
				if strings.TrimSpace(boundary.Name) == "" {
					continue
				}
				b.WriteString("- **")
				b.WriteString(boundary.Name)
				b.WriteString("**")
				if len(boundary.Owns) > 0 {
					b.WriteString(": owns ")
					b.WriteString(strings.Join(boundary.Owns, ", "))
				}
				if len(boundary.Avoids) > 0 {
					if len(boundary.Owns) > 0 {
						b.WriteString("; ")
					} else {
						b.WriteString(": ")
					}
					b.WriteString("avoids ")
					b.WriteString(strings.Join(boundary.Avoids, ", "))
				}
				b.WriteString("\n")
			}
			b.WriteString("\n")
		}
	}

	return &Result{
		Format: FormatAgentsMD,
		Files: map[string]string{
			"AGENTS.md": strings.TrimSpace(b.String()) + "\n",
		},
	}, nil
}

func writeAgentsStack(b *strings.Builder, stack *spec.Stack) {
	if stack == nil {
		return
	}
	rows := make([]string, 0, 7)
	if len(stack.Languages) > 0 {
		rows = append(rows, "- Languages: "+strings.Join(stack.Languages, ", "))
	}
	if len(stack.Frameworks) > 0 {
		rows = append(rows, "- Frameworks: "+strings.Join(stack.Frameworks, ", "))
	}
	if len(stack.Databases) > 0 {
		rows = append(rows, "- Databases: "+strings.Join(stack.Databases, ", "))
	}
	if len(stack.Infrastructure) > 0 {
		rows = append(rows, "- Infrastructure: "+strings.Join(stack.Infrastructure, ", "))
	}
	if stack.PackageManager != "" {
		rows = append(rows, "- Package Manager: "+stack.PackageManager)
	}
	if len(stack.BuildTools) > 0 {
		rows = append(rows, "- Build Tools: "+strings.Join(stack.BuildTools, ", "))
	}
	if stack.Deployment != "" {
		rows = append(rows, "- Deployment: "+stack.Deployment)
	}
	if len(rows) == 0 {
		return
	}
	b.WriteString("## Tech Stack\n")
	for _, row := range rows {
		b.WriteString(row)
		b.WriteString("\n")
	}
	b.WriteString("\n")
}

func writeAgentsArchitecture(b *strings.Builder, architecture *spec.Architecture) {
	if architecture == nil {
		return
	}
	if len(architecture.Patterns) == 0 && architecture.Structure == "" && len(architecture.Modules) == 0 && len(architecture.Services) == 0 && architecture.DataFlow == "" {
		return
	}
	b.WriteString("## Architecture\n")
	if len(architecture.Patterns) > 0 {
		b.WriteString("- Patterns: ")
		b.WriteString(strings.Join(architecture.Patterns, ", "))
		b.WriteString("\n")
	}
	if architecture.Structure != "" {
		b.WriteString("- Structure: ")
		b.WriteString(architecture.Structure)
		b.WriteString("\n")
	}
	if architecture.DataFlow != "" {
		b.WriteString("- Data Flow: ")
		b.WriteString(architecture.DataFlow)
		b.WriteString("\n")
	}
	if len(architecture.Modules) > 0 {
		b.WriteString("### Modules\n")
		for _, module := range architecture.Modules {
			if strings.TrimSpace(module.Name) == "" {
				continue
			}
			b.WriteString("- **")
			b.WriteString(module.Name)
			b.WriteString("**")
			if module.Path != "" {
				b.WriteString(" (`")
				b.WriteString(module.Path)
				b.WriteString("`)")
			}
			if module.Description != "" {
				b.WriteString(": ")
				b.WriteString(module.Description)
			}
			if len(module.DependsOn) > 0 {
				b.WriteString(". Depends on: ")
				b.WriteString(strings.Join(module.DependsOn, ", "))
			}
			b.WriteString("\n")
		}
	}
	if len(architecture.Services) > 0 {
		b.WriteString("### Services\n")
		for _, service := range architecture.Services {
			if strings.TrimSpace(service.Name) == "" {
				continue
			}
			b.WriteString("- **")
			b.WriteString(service.Name)
			b.WriteString("**")
			if service.Path != "" {
				b.WriteString(" (`")
				b.WriteString(service.Path)
				b.WriteString("`)")
			}
			parts := make([]string, 0, 2)
			if service.Description != "" {
				parts = append(parts, service.Description)
			}
			if service.Stack != nil {
				stackSummary := summarizeStack(service.Stack)
				if stackSummary != "" {
					parts = append(parts, "Stack: "+stackSummary)
				}
			}
			if len(parts) > 0 {
				b.WriteString(": ")
				b.WriteString(strings.Join(parts, ". "))
			}
			b.WriteString("\n")
		}
	}
	b.WriteString("\n")
}

func writeAgentsStyle(b *strings.Builder, style *spec.Style) {
	if style == nil {
		return
	}
	if len(style.Formatting) == 0 && len(style.Naming) == 0 && len(style.FileOrg) == 0 && style.ImportOrdering == "" && len(style.Patterns) == 0 {
		return
	}
	b.WriteString("## Code Style\n")
	if len(style.Formatting) > 0 {
		b.WriteString("### Formatting\n")
		writeKeyValueBullets(b, style.Formatting)
	}
	if len(style.Naming) > 0 {
		b.WriteString("### Naming\n")
		writeKeyValueBullets(b, style.Naming)
	}
	if len(style.FileOrg) > 0 {
		b.WriteString("### File Organization\n")
		writeBullets(b, style.FileOrg)
	}
	if style.ImportOrdering != "" {
		b.WriteString("### Import Ordering\n")
		b.WriteString("- ")
		b.WriteString(style.ImportOrdering)
		b.WriteString("\n")
	}
	if len(style.Patterns) > 0 {
		b.WriteString("### Preferred Patterns\n")
		writeBullets(b, style.Patterns)
	}
	b.WriteString("\n")
}

func writeAgentsConstraints(b *strings.Builder, constraints *spec.Constraints) {
	if constraints == nil {
		return
	}
	if len(constraints.Always) == 0 && len(constraints.Never) == 0 && len(constraints.Security) == 0 && len(constraints.Performance) == 0 && len(constraints.Accessibility) == 0 && len(constraints.Custom) == 0 {
		return
	}
	b.WriteString("## Constraints\n")
	if len(constraints.Always) > 0 {
		b.WriteString("### Always\n")
		writeBullets(b, constraints.Always)
	}
	if len(constraints.Never) > 0 {
		b.WriteString("### Never\n")
		writeBullets(b, constraints.Never)
	}
	if len(constraints.Security) > 0 {
		b.WriteString("### Security\n")
		writeBullets(b, constraints.Security)
	}
	if len(constraints.Performance) > 0 {
		b.WriteString("### Performance\n")
		writeBullets(b, constraints.Performance)
	}
	if len(constraints.Accessibility) > 0 {
		b.WriteString("### Accessibility\n")
		writeBullets(b, constraints.Accessibility)
	}
	if len(constraints.Custom) > 0 {
		b.WriteString("### Additional Rules\n")
		writeKeyValueBullets(b, constraints.Custom)
	}
	b.WriteString("\n")
}

func writeAgentsDomain(b *strings.Builder, domain *spec.Domain) {
	if domain == nil {
		return
	}
	if strings.TrimSpace(domain.Context) == "" && len(domain.Concepts) == 0 && len(domain.Terminology) == 0 {
		return
	}
	b.WriteString("## Domain Context\n")
	if domain.Context != "" {
		b.WriteString(domain.Context)
		b.WriteString("\n\n")
	}
	if len(domain.Concepts) > 0 {
		b.WriteString("### Key Concepts\n")
		for _, c := range domain.Concepts {
			if strings.TrimSpace(c.Name) == "" {
				continue
			}
			b.WriteString("- **")
			b.WriteString(c.Name)
			b.WriteString("**")
			if c.Description != "" {
				b.WriteString(": ")
				b.WriteString(c.Description)
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if len(domain.Terminology) > 0 {
		b.WriteString("### Terminology\n")
		writeKeyValueBullets(b, domain.Terminology)
		b.WriteString("\n")
	}
}

func writeBullets(b *strings.Builder, values []string) {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		b.WriteString("- ")
		b.WriteString(trimmed)
		b.WriteString("\n")
	}
}

func writeKeyValueBullets(b *strings.Builder, values map[string]string) {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := strings.TrimSpace(values[key])
		if strings.TrimSpace(key) == "" || value == "" {
			continue
		}
		b.WriteString("- **")
		b.WriteString(key)
		b.WriteString("**: ")
		b.WriteString(value)
		b.WriteString("\n")
	}
}

func summarizeStack(stack *spec.Stack) string {
	parts := make([]string, 0, 4)
	if len(stack.Languages) > 0 {
		parts = append(parts, strings.Join(stack.Languages, ", "))
	}
	if len(stack.Frameworks) > 0 {
		parts = append(parts, strings.Join(stack.Frameworks, ", "))
	}
	if len(stack.Databases) > 0 {
		parts = append(parts, strings.Join(stack.Databases, ", "))
	}
	if len(stack.Infrastructure) > 0 {
		parts = append(parts, strings.Join(stack.Infrastructure, ", "))
	}
	return strings.Join(parts, " | ")
}
