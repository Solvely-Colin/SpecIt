package validate

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorGreen  = "\033[32m"
)

func (r *Report) FormatHuman() string {
	if r == nil {
		return ""
	}

	errors, warnings, infos := countBySeverity(r.Violations)
	r.Passed = errors == 0

	if len(r.Violations) == 0 {
		r.Summary = "✓ All checks passed"
		return colorGreen + r.Summary + colorReset
	}

	b := strings.Builder{}
	b.WriteString("Validation Report\n")
	b.WriteString("\n")

	writeSeveritySection(&b, SeverityError, r.Violations)
	writeSeveritySection(&b, SeverityWarning, r.Violations)
	writeSeveritySection(&b, SeverityInfo, r.Violations)

	summaryParts := []string{}
	if errors > 0 {
		summaryParts = append(summaryParts, fmt.Sprintf("%d errors", errors))
	}
	if warnings > 0 {
		summaryParts = append(summaryParts, fmt.Sprintf("%d warnings", warnings))
	}
	if infos > 0 {
		summaryParts = append(summaryParts, fmt.Sprintf("%d info", infos))
	}

	r.Summary = strings.Join(summaryParts, ", ") + " found"
	b.WriteString("\n")
	b.WriteString(r.Summary)

	return b.String()
}

func (r *Report) FormatJSON() ([]byte, error) {
	if r == nil {
		return json.Marshal(&Report{})
	}
	return json.MarshalIndent(r, "", "  ")
}

func (r *Report) FormatCI() string {
	if r == nil {
		return "PASS"
	}

	b := strings.Builder{}
	errors := 0
	for _, v := range r.Violations {
		if v.Severity == SeverityError {
			errors++
		}
		location := v.File
		if location == "" {
			location = "-"
		}
		if v.Line > 0 {
			location = fmt.Sprintf("%s:%d", location, v.Line)
		}
		b.WriteString(fmt.Sprintf("%s: [%s] %s - %s\n", strings.ToUpper(string(v.Severity)), v.Rule, location, v.Message))
	}

	if errors == 0 {
		b.WriteString("PASS")
		return b.String()
	}

	b.WriteString(fmt.Sprintf("FAIL (%d errors)", errors))
	return b.String()
}

func writeSeveritySection(b *strings.Builder, sev Severity, violations []Violation) {
	items := []Violation{}
	for _, v := range violations {
		if v.Severity == sev {
			items = append(items, v)
		}
	}
	if len(items) == 0 {
		return
	}

	var color string
	var title string
	switch sev {
	case SeverityError:
		color = colorRed
		title = "Errors"
	case SeverityWarning:
		color = colorYellow
		title = "Warnings"
	default:
		color = colorBlue
		title = "Info"
	}

	b.WriteString(color)
	b.WriteString(title)
	b.WriteString(colorReset)
	b.WriteString("\n")
	for _, v := range items {
		location := v.File
		if location == "" {
			location = "-"
		}
		if v.Line > 0 {
			location = fmt.Sprintf("%s:%d", location, v.Line)
		}
		b.WriteString(fmt.Sprintf("  - [%s] %s: %s\n", v.Rule, location, v.Message))
	}
	b.WriteString("\n")
}

func countBySeverity(violations []Violation) (errors int, warnings int, infos int) {
	for _, v := range violations {
		switch v.Severity {
		case SeverityError:
			errors++
		case SeverityWarning:
			warnings++
		case SeverityInfo:
			infos++
		}
	}
	return errors, warnings, infos
}
