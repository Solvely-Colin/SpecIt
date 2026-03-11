package export

import (
	"sort"
	"strings"

	"github.com/Solvely-Colin/specit/internal/spec"
)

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

func hasConstraintData(constraints *spec.Constraints) bool {
	return len(constraints.Always) > 0 || len(constraints.Never) > 0 || len(constraints.Security) > 0 || len(constraints.Performance) > 0 || len(constraints.Accessibility) > 0 || len(constraints.Custom) > 0
}
