package planning

import "strings"

type ExportConfig struct {
	Format          string
	Root            string
	ProjectTitle    string
	RoadmapTitle    string
	StateTitle      string
	DecisionsTitle  string
	ExecutionHeader string
}

type Framework struct {
	ID                  string
	Label               string
	Aliases             []string
	Summary             string
	DefaultDeliverables []string
	ShowInUI            bool
	Export              *ExportConfig
}

var frameworks = []Framework{
	{
		ID:                  "specit",
		Label:               "SpecIt Planning",
		Aliases:             []string{"specit", "generic", "default", "our own"},
		Summary:             "Optimize for a strong project brief, implementation roadmap, and clean AI handoff state.",
		DefaultDeliverables: []string{"project brief", "implementation roadmap", "handoff state", "decision log"},
		ShowInUI:            true,
		Export: &ExportConfig{
			Format:          "specit",
			Root:            ".specit",
			ProjectTitle:    "Planning Brief",
			RoadmapTitle:    "Implementation Roadmap",
			StateTitle:      "Handoff State",
			DecisionsTitle:  "Decision Log",
			ExecutionHeader: "SpecIt Execution Contract",
		},
	},
	{
		ID:                  "gsd",
		Label:               "Get Shit Done",
		Aliases:             []string{"gsd", "get-shit-done", "get shit done"},
		Summary:             "Optimize for strong project context, an explicit roadmap, and a live execution state.",
		DefaultDeliverables: []string{"project brief", "roadmap", "execution state"},
		ShowInUI:            true,
		Export: &ExportConfig{
			Format:          "gsd",
			Root:            ".planning",
			ProjectTitle:    "Project Brief",
			RoadmapTitle:    "Execution Roadmap",
			StateTitle:      "Execution State",
			DecisionsTitle:  "Delivery Decisions",
			ExecutionHeader: "Execution Contract",
		},
	},
	{
		ID:                  "gsd-2",
		Label:               "GSD 2",
		Aliases:             []string{"gsd-2", "gsd 2", "get shit done 2", "get-shit-done-2"},
		Summary:             "Optimize for modular AI handoff, durable decisions, and milestone-driven execution.",
		DefaultDeliverables: []string{"system intent", "milestone roadmap", "runtime state", "decision register"},
		ShowInUI:            true,
		Export: &ExportConfig{
			Format:          "gsd-2",
			Root:            ".gsd",
			ProjectTitle:    "System Intent",
			RoadmapTitle:    "Milestone Roadmap",
			StateTitle:      "Runtime State",
			DecisionsTitle:  "Decision Register",
			ExecutionHeader: "Agent Handoff Contract",
		},
	},
}

func BuiltIn() []Framework {
	out := make([]Framework, len(frameworks))
	copy(out, frameworks)
	return out
}

func UIFrameworks() []Framework {
	out := make([]Framework, 0, len(frameworks))
	for _, framework := range frameworks {
		if framework.ShowInUI {
			out = append(out, framework)
		}
	}
	return out
}

func ExportableFrameworks() []Framework {
	out := make([]Framework, 0, len(frameworks))
	for _, framework := range frameworks {
		if framework.Export != nil {
			out = append(out, framework)
		}
	}
	return out
}

func Find(raw string) (Framework, bool) {
	value := strings.TrimSpace(strings.ToLower(raw))
	if value == "" {
		return Framework{}, false
	}
	for _, framework := range frameworks {
		if framework.ID == value {
			return framework, true
		}
		for _, alias := range framework.Aliases {
			if strings.ToLower(strings.TrimSpace(alias)) == value {
				return framework, true
			}
		}
	}
	return Framework{}, false
}

func Normalize(raw string) string {
	if framework, ok := Find(raw); ok {
		return framework.ID
	}
	return sanitizeID(raw)
}

func Label(raw string) string {
	if framework, ok := Find(raw); ok {
		return framework.Label
	}
	return strings.ToUpper(Normalize(raw))
}

func Summary(raw string) string {
	if framework, ok := Find(raw); ok {
		return framework.Summary
	}
	return "Optimize for a clear, implementation-ready roadmap that an AI builder can execute."
}

func DefaultDeliverables(raw string) []string {
	if framework, ok := Find(raw); ok {
		out := make([]string, len(framework.DefaultDeliverables))
		copy(out, framework.DefaultDeliverables)
		return out
	}
	return []string{"project brief", "roadmap"}
}

func HasBuiltIn(raw string) bool {
	_, ok := Find(raw)
	return ok
}

func sanitizeID(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	lastDash := false
	for _, r := range raw {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case r == '-' || r == '_' || r == ' ' || r == '/':
			if lastDash || b.Len() == 0 {
				continue
			}
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "specit"
	}
	return out
}
