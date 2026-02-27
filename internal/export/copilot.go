package export

import (
	"fmt"
	"strings"

	"github.com/Solvely-Colin/specit/internal/spec"
)

type CopilotExporter struct{}

func NewCopilotExporter() *CopilotExporter {
	return &CopilotExporter{}
}

func (e *CopilotExporter) Format() Format {
	return FormatCopilot
}

func (e *CopilotExporter) Name() string {
	return "GitHub Copilot instructions"
}

func (e *CopilotExporter) Export(s *spec.Spec) (*Result, error) {
	if s == nil {
		return nil, fmt.Errorf("spec is nil")
	}

	var b strings.Builder
	b.WriteString("# GitHub Copilot Instructions\n\n")

	b.WriteString("## Project Context\n")
	name := strings.TrimSpace(s.Project.Name)
	if name == "" {
		name = "Project"
	}
	b.WriteString("- Name: ")
	b.WriteString(name)
	b.WriteString("\n")
	if desc := strings.TrimSpace(s.Project.Description); desc != "" {
		b.WriteString("- Description: ")
		b.WriteString(desc)
		b.WriteString("\n")
	}
	if len(s.Project.Goals) > 0 {
		b.WriteString("- Goals:\n")
		for _, goal := range s.Project.Goals {
			trimmed := strings.TrimSpace(goal)
			if trimmed == "" {
				continue
			}
			b.WriteString("  - ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}
	if len(s.Project.NonGoals) > 0 {
		b.WriteString("- Non-Goals:\n")
		for _, nonGoal := range s.Project.NonGoals {
			trimmed := strings.TrimSpace(nonGoal)
			if trimmed == "" {
				continue
			}
			b.WriteString("  - ")
			b.WriteString(trimmed)
			b.WriteString("\n")
		}
	}
	b.WriteString("\n")

	b.WriteString("## Tech Stack\n")
	if s.Stack != nil {
		if len(s.Stack.Languages) > 0 {
			b.WriteString("- Languages: ")
			b.WriteString(strings.Join(s.Stack.Languages, ", "))
			b.WriteString("\n")
		}
		if len(s.Stack.Frameworks) > 0 {
			b.WriteString("- Frameworks: ")
			b.WriteString(strings.Join(s.Stack.Frameworks, ", "))
			b.WriteString("\n")
		}
		if len(s.Stack.Databases) > 0 {
			b.WriteString("- Databases: ")
			b.WriteString(strings.Join(s.Stack.Databases, ", "))
			b.WriteString("\n")
		}
		if len(s.Stack.Infrastructure) > 0 {
			b.WriteString("- Infrastructure: ")
			b.WriteString(strings.Join(s.Stack.Infrastructure, ", "))
			b.WriteString("\n")
		}
		if s.Stack.PackageManager != "" {
			b.WriteString("- Package Manager: ")
			b.WriteString(s.Stack.PackageManager)
			b.WriteString("\n")
		}
		if len(s.Stack.BuildTools) > 0 {
			b.WriteString("- Build Tools: ")
			b.WriteString(strings.Join(s.Stack.BuildTools, ", "))
			b.WriteString("\n")
		}
		if s.Stack.Deployment != "" {
			b.WriteString("- Deployment: ")
			b.WriteString(s.Stack.Deployment)
			b.WriteString("\n")
		}
	}
	if s.Stack == nil || summarizeStack(s.Stack) == "" && s.Stack.PackageManager == "" && len(s.Stack.BuildTools) == 0 && s.Stack.Deployment == "" {
		b.WriteString("- Stack details are not specified.\n")
	}
	b.WriteString("\n")

	b.WriteString("## Architecture\n")
	if s.Architecture != nil && hasArchitectureData(s.Architecture) {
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
			b.WriteString("- Data Flow: ")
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
	} else {
		b.WriteString("- Architecture details are not specified.\n")
	}
	b.WriteString("\n")

	b.WriteString("## Coding Conventions\n")
	if s.Style != nil && hasStyleData(s.Style) {
		if len(s.Style.Formatting) > 0 {
			b.WriteString("- Formatting:\n")
			writeKeyValueBullets(&b, s.Style.Formatting)
		}
		if len(s.Style.Naming) > 0 {
			b.WriteString("- Naming:\n")
			writeKeyValueBullets(&b, s.Style.Naming)
		}
		if len(s.Style.FileOrg) > 0 {
			b.WriteString("- File Organization:\n")
			writeBullets(&b, s.Style.FileOrg)
		}
		if s.Style.ImportOrdering != "" {
			b.WriteString("- Import Ordering: ")
			b.WriteString(s.Style.ImportOrdering)
			b.WriteString("\n")
		}
		if len(s.Style.Patterns) > 0 {
			b.WriteString("- Preferred Patterns:\n")
			writeBullets(&b, s.Style.Patterns)
		}
	} else {
		b.WriteString("- No explicit style guidance is defined.\n")
	}
	b.WriteString("\n")

	b.WriteString("## Constraints\n")
	if s.Constraints != nil && hasConstraintData(s.Constraints) {
		if len(s.Constraints.Always) > 0 {
			b.WriteString("- Always:\n")
			writeBullets(&b, s.Constraints.Always)
		}
		if len(s.Constraints.Never) > 0 {
			b.WriteString("- Never:\n")
			writeBullets(&b, s.Constraints.Never)
		}
		if len(s.Constraints.Security) > 0 {
			b.WriteString("- Security:\n")
			writeBullets(&b, s.Constraints.Security)
		}
		if len(s.Constraints.Performance) > 0 {
			b.WriteString("- Performance:\n")
			writeBullets(&b, s.Constraints.Performance)
		}
		if len(s.Constraints.Accessibility) > 0 {
			b.WriteString("- Accessibility:\n")
			writeBullets(&b, s.Constraints.Accessibility)
		}
		if len(s.Constraints.Custom) > 0 {
			b.WriteString("- Additional:\n")
			writeKeyValueBullets(&b, s.Constraints.Custom)
		}
	} else {
		b.WriteString("- No explicit constraints are defined.\n")
	}
	b.WriteString("\n")

	b.WriteString("## Domain\n")
	if s.Domain != nil && hasDomainData(s.Domain) {
		if strings.TrimSpace(s.Domain.Context) != "" {
			b.WriteString("- Context: ")
			b.WriteString(strings.TrimSpace(s.Domain.Context))
			b.WriteString("\n")
		}
		if len(s.Domain.Concepts) > 0 {
			b.WriteString("- Concepts:\n")
			for _, concept := range s.Domain.Concepts {
				if strings.TrimSpace(concept.Name) == "" {
					continue
				}
				b.WriteString("  - ")
				b.WriteString(concept.Name)
				if concept.Description != "" {
					b.WriteString(": ")
					b.WriteString(concept.Description)
				}
				b.WriteString("\n")
			}
		}
		if len(s.Domain.Terminology) > 0 {
			b.WriteString("- Terminology:\n")
			writeKeyValueBullets(&b, s.Domain.Terminology)
		}
	} else {
		b.WriteString("- Domain context is not specified.\n")
	}
	b.WriteString("\n")

	b.WriteString("## Delivery Phases\n")
	if len(s.Phases) > 0 {
		for _, phase := range s.Phases {
			title := strings.TrimSpace(phase.Name)
			if title == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(title)
			if phase.Status != "" {
				b.WriteString(" [")
				b.WriteString(phase.Status)
				b.WriteString("]")
			}
			if phase.Description != "" {
				b.WriteString(": ")
				b.WriteString(phase.Description)
			}
			b.WriteString("\n")
			for _, task := range phase.Tasks {
				trimmed := strings.TrimSpace(task)
				if trimmed == "" {
					continue
				}
				b.WriteString("  - ")
				b.WriteString(trimmed)
				b.WriteString("\n")
			}
		}
	} else {
		b.WriteString("- No explicit delivery phases are defined.\n")
	}
	b.WriteString("\n")

	b.WriteString("## Agents\n")
	if s.Agents != nil && (len(s.Agents.Rules) > 0 || len(s.Agents.Boundaries) > 0) {
		if len(s.Agents.Rules) > 0 {
			b.WriteString("- Coordination Rules:\n")
			writeBullets(&b, s.Agents.Rules)
		}
		if len(s.Agents.Boundaries) > 0 {
			b.WriteString("- Boundaries:\n")
			for _, boundary := range s.Agents.Boundaries {
				if strings.TrimSpace(boundary.Name) == "" {
					continue
				}
				b.WriteString("  - ")
				b.WriteString(boundary.Name)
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
		}
	} else {
		b.WriteString("- No multi-agent guidance is defined.\n")
	}

	return &Result{
		Format: FormatCopilot,
		Files: map[string]string{
			".github/copilot-instructions.md": strings.TrimSpace(b.String()) + "\n",
		},
	}, nil
}
