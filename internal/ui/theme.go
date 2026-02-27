// Package ui implements the SpecIt terminal user interface using the Charm ecosystem.
package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ThemeColors holds raw color values for the "Obsidian Ember" palette.
// Deep blue-tinted darks with warm amber-gold accents.
type ThemeColors struct {
	Bg        lipgloss.Color
	Surface   lipgloss.Color
	Primary   lipgloss.Color
	Secondary lipgloss.Color
	Accent    lipgloss.Color
	Success   lipgloss.Color
	Error     lipgloss.Color
	Warning   lipgloss.Color
	Text      lipgloss.Color
	Dim       lipgloss.Color
	Border    lipgloss.Color
	Muted     lipgloss.Color
}

// Theme holds pre-built Lip Gloss styles for the entire TUI.
type Theme struct {
	// Raw colors for dynamic style creation.
	Colors ThemeColors

	// Typography
	Title    lipgloss.Style
	Subtitle lipgloss.Style
	Heading  lipgloss.Style
	Body     lipgloss.Style
	Dim      lipgloss.Style

	// Accent text
	Primary   lipgloss.Style
	Secondary lipgloss.Style
	Accent    lipgloss.Style

	// Messages
	Success lipgloss.Style
	Error   lipgloss.Style
	Warning lipgloss.Style

	// Layout
	Panel        lipgloss.Style
	ActiveItem   lipgloss.Style
	InactiveItem lipgloss.Style

	// Input
	InputField lipgloss.Style
	InputLabel lipgloss.Style

	// Code
	CodeBlock lipgloss.Style

	// Progress
	ProgressFilled lipgloss.Style
	ProgressEmpty  lipgloss.Style

	// Section
	SectionHeader lipgloss.Style

	// Help bar
	HelpBar lipgloss.Style
	HelpKey lipgloss.Style

	// Panel titles
	PanelTitle lipgloss.Style

	// Focus indicators
	FocusedBorder lipgloss.Style

	// Chat styling
	ChatQuestion lipgloss.Style
	ChatAnswer   lipgloss.Style

	// Streaming indicator
	StreamingDot lipgloss.Style

	// Header/status bar
	HeaderBar    lipgloss.Style
	HeaderTitle  lipgloss.Style
	StatusBar    lipgloss.Style

	// Chat bubbles
	ChatBubbleQ lipgloss.Style
	ChatBubbleA lipgloss.Style

	// Visual separators
	Separator lipgloss.Style

	// Preview panel (different border color)
	PreviewPanel lipgloss.Style
}

// DefaultTheme returns the "Obsidian Ember" theme —
// deep blue-tinted darks with warm amber-gold accents.
func DefaultTheme() Theme {
	c := ThemeColors{
		Bg:        lipgloss.Color("#1a1b2e"),
		Surface:   lipgloss.Color("#232438"),
		Primary:   lipgloss.Color("#f0a500"),
		Secondary: lipgloss.Color("#9d7cff"),
		Accent:    lipgloss.Color("#ff6b6b"),
		Success:   lipgloss.Color("#34d399"),
		Error:     lipgloss.Color("#f43f5e"),
		Warning:   lipgloss.Color("#fbbf24"),
		Text:      lipgloss.Color("#f5f0eb"),
		Dim:       lipgloss.Color("#8889a0"),
		Border:    lipgloss.Color("#3d3e56"),
		Muted:     lipgloss.Color("#5a5b6e"),
	}

	return Theme{
		Colors: c,

		// ── Typography ──────────────────────────────────────────
		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Primary),

		Subtitle: lipgloss.NewStyle().
			Foreground(c.Dim).
			Italic(true),

		Heading: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Text),

		Body: lipgloss.NewStyle().
			Foreground(c.Text),

		Dim: lipgloss.NewStyle().
			Foreground(c.Dim),

		// ── Accent text ─────────────────────────────────────────
		Primary: lipgloss.NewStyle().
			Foreground(c.Primary),

		Secondary: lipgloss.NewStyle().
			Foreground(c.Secondary),

		Accent: lipgloss.NewStyle().
			Foreground(c.Accent),

		// ── Messages ────────────────────────────────────────────
		Success: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Success),

		Error: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Error),

		Warning: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Warning),

		// ── Layout ──────────────────────────────────────────────
		Panel: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(c.Border).
			Padding(1, 2),

		ActiveItem: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Primary),

		InactiveItem: lipgloss.NewStyle().
			Foreground(c.Dim),

		// ── Input ───────────────────────────────────────────────
		InputField: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(c.Muted).
			Padding(1, 2).
			Foreground(c.Text),

		InputLabel: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Secondary),

		// ── Code ────────────────────────────────────────────────
		CodeBlock: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#cdd6f4")).
			Background(lipgloss.Color("#1e1e2e")).
			Padding(1, 2).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(c.Muted),

		// ── Progress ────────────────────────────────────────────
		ProgressFilled: lipgloss.NewStyle().
			Foreground(c.Primary),

		ProgressEmpty: lipgloss.NewStyle().
			Foreground(c.Muted),

		// ── Section ─────────────────────────────────────────────
		SectionHeader: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Secondary).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(c.Border).
			PaddingTop(1).
			PaddingBottom(1),
		// ── Help bar ────────────────────────────────────────────
		HelpBar: lipgloss.NewStyle().
			Foreground(c.Dim),

		HelpKey: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Primary),

		// ── Panel titles ────────────────────────────────────────
		PanelTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Text).
			PaddingBottom(1),

		// ── Focus indicators ────────────────────────────────────
		FocusedBorder: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(c.Primary).
			Padding(0, 1),

		// ── Chat styling ────────────────────────────────────────
		ChatQuestion: lipgloss.NewStyle().
			Foreground(c.Accent).
			Bold(true),

		ChatAnswer: lipgloss.NewStyle().
			Foreground(c.Text),

		// ── Streaming indicator ──────────────────────────────────
		StreamingDot: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Primary),

		// ── Header/status bar ────────────────────────────────────
		HeaderBar: lipgloss.NewStyle().
			Background(c.Surface),

		HeaderTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(c.Primary).
			Background(c.Surface),

		StatusBar: lipgloss.NewStyle().
			Background(c.Surface).
			Foreground(c.Dim),

		// ── Chat bubbles ────────────────────────────────────────
		ChatBubbleQ: lipgloss.NewStyle().
			Foreground(c.Accent).
			Bold(true),

		ChatBubbleA: lipgloss.NewStyle().
			Foreground(c.Dim),

		// ── Visual separators ────────────────────────────────────
		Separator: lipgloss.NewStyle().
			Foreground(c.Border),

		// ── Preview panel ────────────────────────────────────────
		PreviewPanel: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(c.Muted).
			Padding(1, 2),
	}
}


// ── Bar rendering helpers ────────────────────────────────────────────

// barText renders text with explicit foreground and surface background.
func barText(t Theme, fg lipgloss.Color, bold bool, text string) string {
	s := lipgloss.NewStyle().Foreground(fg).Background(t.Colors.Surface)
	if bold {
		s = s.Bold(true)
	}
	return s.Render(text)
}

// barPad renders n spaces with the surface background.
func barPad(t Theme, n int) string {
	if n <= 0 {
		return ""
	}
	return lipgloss.NewStyle().Background(t.Colors.Surface).Render(strings.Repeat(" ", n))
}

// renderAppHeaderBar renders the SpecIt header bar with brand left and info right.
func renderAppHeaderBar(t Theme, width int, rightText string) string {
	left := barText(t, t.Colors.Primary, true, " ◈ SpecIt")
	right := barText(t, t.Colors.Secondary, false, rightText+" ")
	leftW := lipgloss.Width(left)
	rightW := lipgloss.Width(right)
	gap := max(0, width-leftW-rightW)
	return left + barPad(t, gap) + right
}

// renderAppStatusBar renders the SpecIt status bar with help keys left and info right.
func renderAppStatusBar(t Theme, width int, helpPairs [][2]string, rightText string) string {
	parts := make([]string, len(helpPairs))
	for i, pair := range helpPairs {
		parts[i] = barText(t, t.Colors.Primary, true, pair[0]) +
			barText(t, t.Colors.Dim, false, " "+pair[1])
	}
	dot := barText(t, t.Colors.Muted, false, " · ")
	left := barPad(t, 1) + strings.Join(parts, dot)
	var right string
	if rightText != "" {
		right = barText(t, t.Colors.Dim, false, rightText+" ") + barText(t, t.Colors.Primary, true, "◈ ")
	} else {
		right = barText(t, t.Colors.Primary, true, "◈ ")
	}
	leftW := lipgloss.Width(left)
	rightW := lipgloss.Width(right)
	gap := max(0, width-leftW-rightW)
	return left + barPad(t, gap) + right
}

// renderTitledPanelTop renders a titled top border line: ╭─ Title ─────╮
func renderTitledPanelTop(title string, titleColor, borderColor lipgloss.Color, totalWidth int) string {
	styledTitle := lipgloss.NewStyle().Bold(true).Foreground(titleColor).Render(title)
	titleVisLen := lipgloss.Width(styledTitle)
	borderStyle := lipgloss.NewStyle().Foreground(borderColor)
	leftPart := borderStyle.Render("╭─ ")
	rightPadLen := max(0, totalWidth-3-titleVisLen-2)
	rightPart := borderStyle.Render(" " + strings.Repeat("─", rightPadLen) + "╮")
	return leftPart + styledTitle + rightPart
}