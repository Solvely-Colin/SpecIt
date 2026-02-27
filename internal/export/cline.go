package export

import (
	"fmt"
	"strings"

	"github.com/Solvely-Colin/specit/internal/spec"
)

type ClineExporter struct{}

func NewClineExporter() *ClineExporter {
	return &ClineExporter{}
}

func (e *ClineExporter) Format() Format {
	return FormatCline
}

func (e *ClineExporter) Name() string {
	return "Cline rules"
}

func (e *ClineExporter) Export(s *spec.Spec) (*Result, error) {
	if s == nil {
		return nil, fmt.Errorf("spec is nil")
	}

	var b strings.Builder

	b.WriteString("# .clinerules\n\n")

	name := strings.TrimSpace(s.Project.Name)
	if name == "" {
		name = "Project"
	}
	b.WriteString("## Project Context\n")
	b.WriteString("- Name: ")
	b.WriteString(name)
	b.WriteString("\n")
	if desc := strings.TrimSpace(s.Project.Description); desc != "" {
		b.WriteString("- Description: ")
		b.WriteString(desc)
		b.WriteString("\n")
	}
	if len(s.Project.Goals) > 0 {
		b.WriteString("### Goals\n")
		writeBullets(&b, s.Project.Goals)
	}
	if len(s.Project.NonGoals) > 0 {
		b.WriteString("### Non-Goals\n")
		writeBullets(&b, s.Project.NonGoals)
	}
	if len(s.Project.Goals) == 0 && len(s.Project.NonGoals) == 0 {
		b.WriteString("- No explicit goals or non-goals provided.\n")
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
			b.WriteString("### Modules\n")
			for _, module := range s.Architecture.Modules {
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
		if len(s.Architecture.Services) > 0 {
			b.WriteString("### Services\n")
			for _, service := range s.Architecture.Services {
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
	} else {
		b.WriteString("- Architecture details are not specified.\n")
	}
	b.WriteString("\n")

	b.WriteString("## Style\n")
	if s.Style != nil && hasStyleData(s.Style) {
		if len(s.Style.Formatting) > 0 {
			b.WriteString("### Formatting\n")
			writeKeyValueBullets(&b, s.Style.Formatting)
		}
		if len(s.Style.Naming) > 0 {
			b.WriteString("### Naming\n")
			writeKeyValueBullets(&b, s.Style.Naming)
		}
		if len(s.Style.FileOrg) > 0 {
			b.WriteString("### File Organization\n")
			writeBullets(&b, s.Style.FileOrg)
		}
		if s.Style.ImportOrdering != "" {
			b.WriteString("### Import Ordering\n")
			b.WriteString("- ")
			b.WriteString(s.Style.ImportOrdering)
			b.WriteString("\n")
		}
		if len(s.Style.Patterns) > 0 {
			b.WriteString("### Preferred Patterns\n")
			writeBullets(&b, s.Style.Patterns)
		}
	} else {
		b.WriteString("- No explicit style guidance is defined.\n")
	}
	b.WriteString("\n")

	b.WriteString("## Rules (Hard Constraints)\n")
	if s.Constraints != nil && hasConstraintData(s.Constraints) {
		if len(s.Constraints.Always) > 0 {
			b.WriteString("### Must Always\n")
			writeBullets(&b, s.Constraints.Always)
		}
		if len(s.Constraints.Never) > 0 {
			b.WriteString("### Must Never\n")
			writeBullets(&b, s.Constraints.Never)
		}
		if len(s.Constraints.Security) > 0 {
			b.WriteString("### Security Rules\n")
			writeBullets(&b, s.Constraints.Security)
		}
		if len(s.Constraints.Performance) > 0 {
			b.WriteString("### Performance Rules\n")
			writeBullets(&b, s.Constraints.Performance)
		}
		if len(s.Constraints.Accessibility) > 0 {
			b.WriteString("### Accessibility Rules\n")
			writeBullets(&b, s.Constraints.Accessibility)
		}
		if len(s.Constraints.Custom) > 0 {
			b.WriteString("### Additional Rules\n")
			writeKeyValueBullets(&b, s.Constraints.Custom)
		}
	} else {
		b.WriteString("- No explicit hard rules are defined.\n")
	}
	b.WriteString("\n")

	b.WriteString("## Domain\n")
	if s.Domain != nil && hasDomainData(s.Domain) {
		if strings.TrimSpace(s.Domain.Context) != "" {
			b.WriteString(s.Domain.Context)
			b.WriteString("\n\n")
		}
		if len(s.Domain.Concepts) > 0 {
			b.WriteString("### Key Concepts\n")
			for _, concept := range s.Domain.Concepts {
				if strings.TrimSpace(concept.Name) == "" {
					continue
				}
				b.WriteString("- **")
				b.WriteString(concept.Name)
				b.WriteString("**")
				if concept.Description != "" {
					b.WriteString(": ")
					b.WriteString(concept.Description)
				}
				b.WriteString("\n")
			}
		}
		if len(s.Domain.Terminology) > 0 {
			b.WriteString("### Terminology\n")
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
		}
	} else {
		b.WriteString("- No explicit delivery phases are defined.\n")
	}
	b.WriteString("\n")

	b.WriteString("## Agents\n")
	if s.Agents != nil && (len(s.Agents.Rules) > 0 || len(s.Agents.Boundaries) > 0) {
		if len(s.Agents.Rules) > 0 {
			b.WriteString("### Coordination Rules\n")
			writeBullets(&b, s.Agents.Rules)
		}
		if len(s.Agents.Boundaries) > 0 {
			b.WriteString("### Ownership Boundaries\n")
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
		}
	} else {
		b.WriteString("- No multi-agent rules are defined.\n")
	}

	return &Result{
		Format: FormatCline,
		Files: map[string]string{
			".clinerules": strings.TrimSpace(b.String()) + "\n",
		},
	}, nil
}
