package detect

import (
	"fmt"
	"strconv"
	"strings"
)

func (ds *DetectedStack) Summary() string {
	if ds == nil {
		return "I could not detect a project stack."
	}

	parts := make([]string, 0, 6)

	frameworks := summarizeFrameworks(ds.Frameworks)
	if frameworks != "" {
		parts = append(parts, frameworks)
	}

	languages := summarizeLanguages(ds.Languages)
	if languages != "" {
		parts = append(parts, languages)
	}

	if len(ds.Databases) > 0 {
		parts = append(parts, strings.Join(ds.Databases, ", "))
	}

	if ds.DirStructure != "" {
		parts = append(parts, ds.DirStructure)
	}

	signals := make([]string, 0, 3)
	if ds.HasTests {
		signals = append(signals, "tests")
	}
	if ds.HasCI {
		signals = append(signals, "CI")
	}
	if ds.HasDocker {
		signals = append(signals, "Docker")
	}
	if len(signals) > 0 {
		parts = append(parts, "signals: "+strings.Join(signals, ", "))
	}

	if len(parts) == 0 {
		return "I detected a project, but could not identify specific technologies yet."
	}

	return "I see " + strings.Join(parts, " - ") + "."
}

func summarizeLanguages(languages []Language) string {
	if len(languages) == 0 {
		return ""
	}

	limit := 2
	if len(languages) < limit {
		limit = len(languages)
	}

	parts := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		lang := languages[i]
		parts = append(parts, fmt.Sprintf("%s (%s)", lang.Name, confidencePercent(lang.Confidence)))
	}

	return strings.Join(parts, ", ")
}

func summarizeFrameworks(frameworks []Framework) string {
	if len(frameworks) == 0 {
		return ""
	}

	limit := 3
	if len(frameworks) < limit {
		limit = len(frameworks)
	}

	parts := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		fw := frameworks[i]
		if fw.Version != "" {
			parts = append(parts, fw.Name+" "+majorVersion(fw.Version))
			continue
		}
		parts = append(parts, fw.Name)
	}

	return strings.Join(parts, ", ")
}

func confidencePercent(value float64) string {
	pct := int(value * 100)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return strconv.Itoa(pct) + "%"
}

func majorVersion(version string) string {
	v := cleanVersion(version)
	if v == "" {
		return ""
	}
	if idx := strings.Index(v, "."); idx >= 0 {
		return v[:idx]
	}
	return v
}
