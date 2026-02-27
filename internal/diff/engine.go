package diff

import (
	"fmt"
	"strings"

	"github.com/Solvely-Colin/specit/internal/detect"
	"github.com/Solvely-Colin/specit/internal/spec"
)

const DefaultThreshold = 3

type DriftItem struct {
	Category string
	Message  string
	Severity string
	Current  string
	Specced  string
}

type DriftReport struct {
	Items     []DriftItem
	Threshold int
	Triggered bool
}

func Analyze(s *spec.Spec, projectRoot string) (*DriftReport, error) {
	if s == nil {
		return nil, fmt.Errorf("spec is nil")
	}

	detector := detect.New(projectRoot)
	stack, err := detector.Scan()
	if err != nil {
		return nil, fmt.Errorf("scan project: %w", err)
	}

	var specLanguages, specFrameworks, specDatabases []string
	if s.Stack != nil {
		specLanguages = s.Stack.Languages
		specFrameworks = s.Stack.Frameworks
		specDatabases = s.Stack.Databases
	}

	items := make([]DriftItem, 0)

	for _, language := range stack.Languages {
		if containsFold(specLanguages, language.Name) {
			continue
		}
		items = append(items, DriftItem{
			Category: "language",
			Message:  fmt.Sprintf("Detected language %q is not listed in spec", language.Name),
			Severity: "warning",
			Current:  language.Name,
			Specced:  speccedOrDefault(specLanguages),
		})
	}

	for _, framework := range stack.Frameworks {
		if containsFold(specFrameworks, framework.Name) {
			continue
		}
		items = append(items, DriftItem{
			Category: "framework",
			Message:  fmt.Sprintf("Detected framework %q is not listed in spec", framework.Name),
			Severity: "warning",
			Current:  framework.Name,
			Specced:  speccedOrDefault(specFrameworks),
		})
	}

	for _, database := range stack.Databases {
		if containsFold(specDatabases, database) {
			continue
		}
		items = append(items, DriftItem{
			Category: "database",
			Message:  fmt.Sprintf("Detected database %q is not listed in spec", database),
			Severity: "warning",
			Current:  database,
			Specced:  speccedOrDefault(specDatabases),
		})
	}

	report := &DriftReport{Items: items}
	report.SetThreshold(DefaultThreshold)

	return report, nil
}

func (r *DriftReport) SetThreshold(threshold int) {
	if threshold < 1 {
		threshold = DefaultThreshold
	}
	r.Threshold = threshold
	r.Triggered = len(r.Items) >= threshold
}

func containsFold(values []string, target string) bool {
	needle := strings.TrimSpace(target)
	if needle == "" {
		return false
	}
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(value), needle) {
			return true
		}
	}
	return false
}

func speccedOrDefault(values []string) string {
	if len(values) == 0 {
		return "not in spec"
	}
	clean := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		clean = append(clean, trimmed)
	}
	if len(clean) == 0 {
		return "not in spec"
	}
	return strings.Join(clean, ", ")
}
