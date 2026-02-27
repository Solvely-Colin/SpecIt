package diff

import (
	"fmt"
	"strings"
)

func (r *DriftReport) Format() string {
	if r == nil {
		return ""
	}

	if r.Threshold < 1 {
		r.SetThreshold(DefaultThreshold)
	}

	b := strings.Builder{}
	b.WriteString("Drift Report\n")
	b.WriteString("\n")

	if len(r.Items) == 0 {
		b.WriteString("No drift detected.\n")
	} else {
		for _, item := range r.Items {
			fmt.Fprintf(&b, "%s [%s] %s\n", iconForCategory(item.Category), item.Category, item.Message)
			fmt.Fprintf(&b, "   current: %s\n", item.Current)
			fmt.Fprintf(&b, "   specced: %s\n", item.Specced)
		}
	}

	b.WriteString("\n")
	if r.Triggered {
		fmt.Fprintf(&b, "⚠ Drift threshold exceeded (%d/%d)", len(r.Items), r.Threshold)
	} else {
		fmt.Fprintf(&b, "✓ Within threshold (%d/%d)", len(r.Items), r.Threshold)
	}

	return b.String()
}

func iconForCategory(category string) string {
	switch category {
	case "language":
		return "🧩"
	case "framework":
		return "🏗"
	case "database":
		return "🗄"
	default:
		return "•"
	}
}
