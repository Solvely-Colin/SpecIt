package export

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Solvely-Colin/specit/internal/spec"
)

type CursorExporter struct{}

func NewCursorExporter() *CursorExporter {
	return &CursorExporter{}
}

func (e *CursorExporter) Format() Format {
	return FormatCursor
}

func (e *CursorExporter) Name() string {
	return "Cursor rules"
}

func (e *CursorExporter) Export(s *spec.Spec) (*Result, error) {
	if s == nil {
		return nil, fmt.Errorf("spec is nil")
	}

	files := map[string]string{}

	basePath := filepath.Join(".cursor", "rules")
	files[filepath.Join(basePath, "project-overview.mdc")] = buildCursorProjectOverview(s)
	files[filepath.Join(basePath, "code-style.mdc")] = buildCursorCodeStyle(s.Style)
	files[filepath.Join(basePath, "constraints.mdc")] = buildCursorConstraints(s.Constraints)

	if s.Architecture != nil && hasArchitectureData(s.Architecture) {
		files[filepath.Join(basePath, "architecture.mdc")] = buildCursorArchitecture(s.Architecture)
	}

	return &Result{
		Format: FormatCursor,
		Files:  files,
	}, nil
}

func buildCursorProjectOverview(s *spec.Spec) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("description: Project overview and goals\n")
	b.WriteString("alwaysApply: true\n")
	b.WriteString("---\n")

	name := strings.TrimSpace(s.Project.Name)
	if name == "" {
		name = "Project"
	}
	b.WriteString("# Project: ")
	b.WriteString(name)
	b.WriteString("\n")

	if strings.TrimSpace(s.Project.Description) != "" {
		b.WriteString(s.Project.Description)
		b.WriteString("\n")
	}

	if len(s.Project.Goals) > 0 {
		b.WriteString("\n## Goals\n")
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
		b.WriteString("\n## Non-Goals\n")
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

	if s.Domain != nil && strings.TrimSpace(s.Domain.Context) != "" {
		b.WriteString("\n## Domain Context\n")
		b.WriteString(strings.TrimSpace(s.Domain.Context))
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func buildCursorCodeStyle(style *spec.Style) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("description: Code style and conventions\n")
	b.WriteString("alwaysApply: true\n")
	b.WriteString("---\n")
	b.WriteString("# Code Style\n")

	if style == nil || !hasStyleData(style) {
		b.WriteString("No explicit style rules are defined in the spec.\n")
		return strings.TrimSpace(b.String()) + "\n"
	}

	if len(style.Formatting) > 0 {
		b.WriteString("\n## Formatting\n")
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
			b.WriteString("- ")
			b.WriteString(key)
			b.WriteString(": ")
			b.WriteString(value)
			b.WriteString("\n")
		}
	}

	if len(style.Naming) > 0 {
		b.WriteString("\n## Naming\n")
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
			b.WriteString("- ")
			b.WriteString(key)
			b.WriteString(": ")
			b.WriteString(value)
			b.WriteString("\n")
		}
	}

	if len(style.FileOrg) > 0 {
		b.WriteString("\n## File Organization\n")
		for _, rule := range style.FileOrg {
			trimmed := strings.TrimSpace(rule)
			if trimmed == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}

	if style.ImportOrdering != "" {
		b.WriteString("\n## Import Ordering\n")
		b.WriteString("- ")
		b.WriteString(style.ImportOrdering)
		b.WriteString("\n")
	}

	if len(style.Patterns) > 0 {
		b.WriteString("\n## Preferred Patterns\n")
		for _, pattern := range style.Patterns {
			trimmed := strings.TrimSpace(pattern)
			if trimmed == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}

	return strings.TrimSpace(b.String()) + "\n"
}

func buildCursorConstraints(constraints *spec.Constraints) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("description: Project constraints and rules\n")
	b.WriteString("alwaysApply: true\n")
	b.WriteString("---\n")
	b.WriteString("# Constraints\n")

	if constraints == nil || !hasConstraintData(constraints) {
		b.WriteString("No explicit constraints are defined in the spec.\n")
		return strings.TrimSpace(b.String()) + "\n"
	}

	if len(constraints.Always) > 0 {
		b.WriteString("\n## Always\n")
		for _, rule := range constraints.Always {
			trimmed := strings.TrimSpace(rule)
			if trimmed == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}

	if len(constraints.Never) > 0 {
		b.WriteString("\n## Never\n")
		for _, rule := range constraints.Never {
			trimmed := strings.TrimSpace(rule)
			if trimmed == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}

	if len(constraints.Security) > 0 {
		b.WriteString("\n## Security\n")
		for _, rule := range constraints.Security {
			trimmed := strings.TrimSpace(rule)
			if trimmed == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}

	if len(constraints.Performance) > 0 {
		b.WriteString("\n## Performance\n")
		for _, rule := range constraints.Performance {
			trimmed := strings.TrimSpace(rule)
			if trimmed == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}

	if len(constraints.Accessibility) > 0 {
		b.WriteString("\n## Accessibility\n")
		for _, rule := range constraints.Accessibility {
			trimmed := strings.TrimSpace(rule)
			if trimmed == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}

	if len(constraints.Custom) > 0 {
		b.WriteString("\n## Custom\n")
		keys := make([]string, 0, len(constraints.Custom))
		for key := range constraints.Custom {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			value := strings.TrimSpace(constraints.Custom[key])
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

	return strings.TrimSpace(b.String()) + "\n"
}

func buildCursorArchitecture(architecture *spec.Architecture) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("description: Architecture patterns and module boundaries\n")
	b.WriteString("alwaysApply: true\n")
	b.WriteString("---\n")
	b.WriteString("# Architecture\n")

	if len(architecture.Patterns) > 0 {
		b.WriteString("\n## Patterns\n")
		for _, pattern := range architecture.Patterns {
			trimmed := strings.TrimSpace(pattern)
			if trimmed == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}

	if architecture.Structure != "" {
		b.WriteString("\n## Structure\n")
		b.WriteString(strings.TrimSpace(architecture.Structure))
		b.WriteString("\n")
	}

	if len(architecture.Modules) > 0 {
		b.WriteString("\n## Modules\n")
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
				b.WriteString(". Depends on ")
				b.WriteString(strings.Join(module.DependsOn, ", "))
			}
			b.WriteString("\n")
		}
	}

	if len(architecture.Services) > 0 {
		b.WriteString("\n## Services\n")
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
			if service.Description != "" {
				b.WriteString(": ")
				b.WriteString(service.Description)
			}
			b.WriteString("\n")
		}
	}

	if architecture.DataFlow != "" {
		b.WriteString("\n## Data Flow\n")
		b.WriteString(strings.TrimSpace(architecture.DataFlow))
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String()) + "\n"
}
