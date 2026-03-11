package export

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Solvely-Colin/specit/internal/spec"
)

type ClaudeExporter struct{}

func NewClaudeExporter() *ClaudeExporter {
	return &ClaudeExporter{}
}

func (e *ClaudeExporter) Format() Format {
	return FormatClaudeMD
}

func (e *ClaudeExporter) Name() string {
	return "CLAUDE.md"
}

func (e *ClaudeExporter) Export(s *spec.Spec) (*Result, error) {
	if s == nil {
		return nil, fmt.Errorf("spec is nil")
	}

	var b strings.Builder
	b.WriteString("# CLAUDE.md\n\n")

	b.WriteString("## Project Overview\n")
	if strings.TrimSpace(s.Project.Name) != "" {
		b.WriteString("Name: ")
		b.WriteString(strings.TrimSpace(s.Project.Name))
		b.WriteString("\n")
	}
	if strings.TrimSpace(s.Project.Description) != "" {
		b.WriteString("Description: ")
		b.WriteString(strings.TrimSpace(s.Project.Description))
		b.WriteString("\n")
	}
	if len(s.Project.Goals) > 0 {
		b.WriteString("\nGoals:\n")
		for _, goal := range s.Project.Goals {
			trimmed := strings.TrimSpace(goal)
			if trimmed == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}
	if len(s.Project.NonGoals) > 0 {
		b.WriteString("\nNon-Goals:\n")
		for _, nonGoal := range s.Project.NonGoals {
			trimmed := strings.TrimSpace(nonGoal)
			if trimmed == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}
	b.WriteString("\n")

	if s.Stack != nil && hasBuildSectionData(s.Stack) {
		b.WriteString("## Build & Development\n")
		if s.Stack.PackageManager != "" {
			b.WriteString("- Package manager: ")
			b.WriteString(s.Stack.PackageManager)
			b.WriteString("\n")
		}
		if len(s.Stack.BuildTools) > 0 {
			b.WriteString("- Build tools: ")
			b.WriteString(strings.Join(s.Stack.BuildTools, ", "))
			b.WriteString("\n")
		}
		if len(s.Stack.Infrastructure) > 0 {
			b.WriteString("- Infrastructure: ")
			b.WriteString(strings.Join(s.Stack.Infrastructure, ", "))
			b.WriteString("\n")
		}
		if s.Stack.Deployment != "" {
			b.WriteString("- Deployment: ")
			b.WriteString(s.Stack.Deployment)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if s.Stack != nil {
		rows := make([][2]string, 0, 6)
		if len(s.Stack.Languages) > 0 {
			rows = append(rows, [2]string{"Languages", strings.Join(s.Stack.Languages, ", ")})
		}
		if len(s.Stack.Frameworks) > 0 {
			rows = append(rows, [2]string{"Frameworks", strings.Join(s.Stack.Frameworks, ", ")})
		}
		if len(s.Stack.Databases) > 0 {
			rows = append(rows, [2]string{"Databases", strings.Join(s.Stack.Databases, ", ")})
		}
		if len(s.Stack.Infrastructure) > 0 {
			rows = append(rows, [2]string{"Infrastructure", strings.Join(s.Stack.Infrastructure, ", ")})
		}
		if s.Stack.PackageManager != "" {
			rows = append(rows, [2]string{"Package Manager", s.Stack.PackageManager})
		}
		if len(s.Stack.BuildTools) > 0 {
			rows = append(rows, [2]string{"Build Tools", strings.Join(s.Stack.BuildTools, ", ")})
		}
		if len(rows) > 0 {
			b.WriteString("## Tech Stack\n")
			b.WriteString("| Category | Technologies |\n")
			b.WriteString("|----------|--------------|\n")
			for _, row := range rows {
				b.WriteString("| ")
				b.WriteString(row[0])
				b.WriteString(" | ")
				b.WriteString(row[1])
				b.WriteString(" |\n")
			}
			b.WriteString("\n")
		}
	}

	if s.Style != nil && hasStyleData(s.Style) {
		b.WriteString("## Code Style Guidelines\n")
		for _, line := range styleGuidelineLines(s.Style) {
			b.WriteString("- ")
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	writePlanningProfileSection(&b, s.ActivePlanningProfile(), "Planning Profile")

	if s.Constraints != nil && hasConstraintData(s.Constraints) {
		b.WriteString("## Constraints\n")
		if len(s.Constraints.Always) > 0 {
			b.WriteString("### Must Always\n")
			for _, rule := range s.Constraints.Always {
				trimmed := strings.TrimSpace(rule)
				if trimmed == "" {
					continue
				}
				b.WriteString("- ")
				b.WriteString(trimmed)
				b.WriteString("\n")
			}
		}
		if len(s.Constraints.Never) > 0 {
			b.WriteString("### Must Never\n")
			for _, rule := range s.Constraints.Never {
				trimmed := strings.TrimSpace(rule)
				if trimmed == "" {
					continue
				}
				b.WriteString("- ")
				b.WriteString(trimmed)
				b.WriteString("\n")
			}
		}
		if len(s.Constraints.Security) > 0 {
			b.WriteString("### Security Requirements\n")
			for _, rule := range s.Constraints.Security {
				trimmed := strings.TrimSpace(rule)
				if trimmed == "" {
					continue
				}
				b.WriteString("- ")
				b.WriteString(trimmed)
				b.WriteString("\n")
			}
		}
		if len(s.Constraints.Performance) > 0 {
			b.WriteString("### Performance Requirements\n")
			for _, rule := range s.Constraints.Performance {
				trimmed := strings.TrimSpace(rule)
				if trimmed == "" {
					continue
				}
				b.WriteString("- ")
				b.WriteString(trimmed)
				b.WriteString("\n")
			}
		}
		if len(s.Constraints.Accessibility) > 0 {
			b.WriteString("### Accessibility Requirements\n")
			for _, rule := range s.Constraints.Accessibility {
				trimmed := strings.TrimSpace(rule)
				if trimmed == "" {
					continue
				}
				b.WriteString("- ")
				b.WriteString(trimmed)
				b.WriteString("\n")
			}
		}
		if len(s.Constraints.Custom) > 0 {
			b.WriteString("### Custom Rules\n")
			keys := make([]string, 0, len(s.Constraints.Custom))
			for key := range s.Constraints.Custom {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				value := strings.TrimSpace(s.Constraints.Custom[key])
				if strings.TrimSpace(key) == "" || value == "" {
					continue
				}
				b.WriteString("- ")
				b.WriteString(key)
				b.WriteString(": ")
				b.WriteString(value)
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}

	if s.Architecture != nil && hasArchitectureData(s.Architecture) {
		b.WriteString("## Architecture\n")
		if len(s.Architecture.Patterns) > 0 {
			b.WriteString("- Patterns: ")
			b.WriteString(strings.Join(s.Architecture.Patterns, ", "))
			b.WriteString("\n")
		}
		if s.Architecture.Structure != "" {
			b.WriteString("- Structure: ")
			b.WriteString(s.Architecture.Structure)
			b.WriteString("\n")
		}
		if s.Architecture.DataFlow != "" {
			b.WriteString("- Data flow: ")
			b.WriteString(s.Architecture.DataFlow)
			b.WriteString("\n")
		}
		if len(s.Architecture.Modules) > 0 {
			b.WriteString("- Modules:\n")
			for _, module := range s.Architecture.Modules {
				if strings.TrimSpace(module.Name) == "" {
					continue
				}
				b.WriteString("  - ")
				b.WriteString(module.Name)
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
					b.WriteString(". Depends on ")
					b.WriteString(strings.Join(module.DependsOn, ", "))
				}
				b.WriteString("\n")
			}
		}
		if len(s.Architecture.Services) > 0 {
			b.WriteString("- Services:\n")
			for _, service := range s.Architecture.Services {
				if strings.TrimSpace(service.Name) == "" {
					continue
				}
				b.WriteString("  - ")
				b.WriteString(service.Name)
				if service.Path != "" {
					b.WriteString(" (`")
					b.WriteString(service.Path)
					b.WriteString("`)")
				}
				if service.Description != "" {
					b.WriteString(": ")
					b.WriteString(service.Description)
				}
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}

	if s.Domain != nil && hasDomainData(s.Domain) {
		b.WriteString("## Domain Knowledge\n")
		if strings.TrimSpace(s.Domain.Context) != "" {
			b.WriteString(s.Domain.Context)
			b.WriteString("\n\n")
		}
		if len(s.Domain.Concepts) > 0 {
			b.WriteString("Key concepts:\n")
			for _, concept := range s.Domain.Concepts {
				if strings.TrimSpace(concept.Name) == "" {
					continue
				}
				b.WriteString("- ")
				b.WriteString(concept.Name)
				if concept.Description != "" {
					b.WriteString(": ")
					b.WriteString(concept.Description)
				}
				b.WriteString("\n")
			}
		}
		if len(s.Domain.Terminology) > 0 {
			if len(s.Domain.Concepts) > 0 {
				b.WriteString("\n")
			}
			b.WriteString("Terminology:\n")
			keys := make([]string, 0, len(s.Domain.Terminology))
			for key := range s.Domain.Terminology {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				value := strings.TrimSpace(s.Domain.Terminology[key])
				if strings.TrimSpace(key) == "" || value == "" {
					continue
				}
				b.WriteString("- ")
				b.WriteString(key)
				b.WriteString(": ")
				b.WriteString(value)
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}

	return &Result{
		Format: FormatClaudeMD,
		Files: map[string]string{
			"CLAUDE.md": strings.TrimSpace(b.String()) + "\n",
		},
	}, nil
}

func hasBuildSectionData(stack *spec.Stack) bool {
	return stack.PackageManager != "" || len(stack.BuildTools) > 0 || len(stack.Infrastructure) > 0 || stack.Deployment != ""
}

func hasStyleData(style *spec.Style) bool {
	return len(style.Formatting) > 0 || len(style.Naming) > 0 || len(style.FileOrg) > 0 || style.ImportOrdering != "" || len(style.Patterns) > 0
}

func hasConstraintData(constraints *spec.Constraints) bool {
	return len(constraints.Always) > 0 || len(constraints.Never) > 0 || len(constraints.Security) > 0 || len(constraints.Performance) > 0 || len(constraints.Accessibility) > 0 || len(constraints.Custom) > 0
}

func hasArchitectureData(architecture *spec.Architecture) bool {
	return len(architecture.Patterns) > 0 || architecture.Structure != "" || len(architecture.Modules) > 0 || len(architecture.Services) > 0 || architecture.DataFlow != ""
}

func hasDomainData(domain *spec.Domain) bool {
	return strings.TrimSpace(domain.Context) != "" || len(domain.Concepts) > 0 || len(domain.Terminology) > 0
}

func styleGuidelineLines(style *spec.Style) []string {
	lines := make([]string, 0, 16)

	if len(style.Formatting) > 0 {
		keys := make([]string, 0, len(style.Formatting))
		for key := range style.Formatting {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			value := strings.TrimSpace(style.Formatting[key])
			if strings.TrimSpace(key) == "" || value == "" {
				continue
			}
			lines = append(lines, "Formatting for "+key+": "+value)
		}
	}

	if len(style.Naming) > 0 {
		keys := make([]string, 0, len(style.Naming))
		for key := range style.Naming {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			value := strings.TrimSpace(style.Naming[key])
			if strings.TrimSpace(key) == "" || value == "" {
				continue
			}
			lines = append(lines, "Naming for "+key+": "+value)
		}
	}

	if len(style.FileOrg) > 0 {
		for _, rule := range style.FileOrg {
			trimmed := strings.TrimSpace(rule)
			if trimmed == "" {
				continue
			}
			lines = append(lines, "File organization: "+trimmed)
		}
	}

	if style.ImportOrdering != "" {
		lines = append(lines, "Import ordering: "+style.ImportOrdering)
	}

	if len(style.Patterns) > 0 {
		for _, pattern := range style.Patterns {
			trimmed := strings.TrimSpace(pattern)
			if trimmed == "" {
				continue
			}
			lines = append(lines, "Preferred pattern: "+trimmed)
		}
	}

	return lines
}
