package interview

import "strings"

type Memory struct {
	SummaryBySection map[SectionID]string
	OpenThreads      []string
	Entities         map[string]string
}

type MemoryUpdate struct {
	Summary         string   `yaml:"summary"`
	OpenThreads     []string `yaml:"open_threads"`
	ResolvedThreads []string `yaml:"resolved_threads"`
}

func (m *Memory) UpdateFromExtraction(sectionID SectionID, update MemoryUpdate) {
	if m.SummaryBySection == nil {
		m.SummaryBySection = map[SectionID]string{}
	}
	if strings.TrimSpace(update.Summary) != "" {
		m.SummaryBySection[sectionID] = strings.TrimSpace(update.Summary)
	}

	// Remove resolved threads first.
	resolved := map[string]struct{}{}
	for _, item := range update.ResolvedThreads {
		clean := strings.TrimSpace(item)
		if clean != "" {
			resolved[clean] = struct{}{}
			resolved[strings.ToLower(clean)] = struct{}{}
		}
	}

	if len(update.OpenThreads) == 0 && len(resolved) == 0 {
		return
	}

	seen := map[string]struct{}{}
	merged := make([]string, 0, len(m.OpenThreads)+len(update.OpenThreads))
	for _, item := range m.OpenThreads {
		clean := strings.TrimSpace(item)
		if clean == "" {
			continue
		}
		if _, ok := resolved[clean]; ok {
			continue
		}
		if _, ok := resolved[strings.ToLower(clean)]; ok {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		merged = append(merged, clean)
	}
	for _, item := range update.OpenThreads {
		clean := strings.TrimSpace(item)
		if clean == "" {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		merged = append(merged, clean)
	}
	m.OpenThreads = merged
}

func (m Memory) Render() string {
	if len(m.SummaryBySection) == 0 && len(m.OpenThreads) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("CONTEXT FROM PREVIOUS SECTIONS:\n")
	if len(m.SummaryBySection) == 0 {
		b.WriteString("- none yet\n")
	} else {
		for _, sectionID := range []SectionID{SectionVision, SectionStructure, SectionConstraints, SectionSynthesis} {
			summary := strings.TrimSpace(m.SummaryBySection[sectionID])
			if summary == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(string(sectionID))
			b.WriteString(": ")
			b.WriteString(summary)
			b.WriteString("\n")
		}
	}

	b.WriteString("OPEN THREADS:\n")
	if len(m.OpenThreads) == 0 {
		b.WriteString("- none\n")
	} else {
		for _, thread := range m.OpenThreads {
			b.WriteString("- ")
			b.WriteString(thread)
			b.WriteString("\n")
		}
	}

	return strings.TrimSpace(b.String())
}
