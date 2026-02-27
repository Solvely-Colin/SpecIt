package ui

import (
	"context"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Solvely-Colin/specit/internal/ai"
)

// ---------------------------------------------------------------------------
// Provider info wrapper
// ---------------------------------------------------------------------------

// providerInfo pairs a DetectedProvider with its availability status.
type providerInfo struct {
	detected  ai.DetectedProvider
	available bool
}

// ---------------------------------------------------------------------------
// Model
// ---------------------------------------------------------------------------

// ProviderModel lets the user pick an AI provider from those detected on the
// system. Unavailable providers are shown greyed-out with setup hints.
type ProviderModel struct {
	theme        Theme
	width        int
	height       int
	providers    []providerInfo
	cursor       int
	hasAvailable bool
}

// NewProviderModel creates the provider selection screen.
func NewProviderModel(t Theme, w, h int) *ProviderModel {
	providers := detectProviders()

	hasAvailable := false
	cursor := 0
	for i, p := range providers {
		if p.available {
			if !hasAvailable {
				cursor = i
			}
			hasAvailable = true
		}
	}

	return &ProviderModel{
		theme:        t,
		width:        w,
		height:       h,
		providers:    providers,
		cursor:       cursor,
		hasAvailable: hasAvailable,
	}
}

// Init satisfies ScreenModel.
func (m *ProviderModel) Init() tea.Cmd { return nil }

// Update satisfies ScreenModel.
func (m *ProviderModel) Update(msg tea.Msg) (ScreenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			m.moveCursor(-1)
		case "down", "j":
			m.moveCursor(1)
		case "enter", "ctrl+j", "ctrl+m":
			if m.hasAvailable && m.providers[m.cursor].available {
				selected := m.providers[m.cursor].detected
				return m, func() tea.Msg {
					return providerSelectedMsg{provider: selected}
				}
			}
		case "q", "esc":
			return m, tea.Quit
		}
	}
	return m, nil
}

// View satisfies ScreenModel.
func (m *ProviderModel) View() string {
	if m.width == 0 {
		return ""
	}
	if !m.hasAvailable {
		return m.viewNoProviders()
	}
	return m.viewProviderList()
}

// ---------------------------------------------------------------------------
// View helpers
// ---------------------------------------------------------------------------

func (m *ProviderModel) viewProviderList() string {
	w := m.width

	// Header bar
	headerBar := renderAppHeaderBar(m.theme, w, "Select Provider")

	// Build the provider rows.
	var rows []string
	for i, p := range m.providers {
		rows = append(rows, m.renderProvider(i, p))
	}
	list := strings.Join(rows, "\n")

	header := m.theme.Body.Render("Found these AI providers on your system:")
	oauthHint := m.theme.Dim.Italic(true).Render("  Or run: specit auth login")

	inner := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		list,
		"",
		oauthHint,
	)

	panelWidth := clamp(48, int(0.5*float64(w)), 72)
	panelTop := renderTitledPanelTop("◈ AI Provider", m.theme.Colors.Primary, m.theme.Colors.Primary, panelWidth)
	panelBody := m.theme.Panel.Copy().
		BorderTop(false).
		BorderForeground(m.theme.Colors.Primary).
		Width(panelWidth - m.theme.Panel.GetHorizontalFrameSize()).
		Render(inner)
	panel := lipgloss.JoinVertical(lipgloss.Left, panelTop, panelBody)

	// Status bar
	statusBar := renderAppStatusBar(m.theme, w, [][2]string{
		{"↑↓", "select"},
		{"enter", "confirm"},
		{"esc", "quit"},
	}, "")

	centered := lipgloss.Place(w, m.height-2, lipgloss.Center, lipgloss.Center, panel)

	return lipgloss.JoinVertical(lipgloss.Left, headerBar, centered, statusBar)
}

func (m *ProviderModel) renderProvider(idx int, p providerInfo) string {
	selected := idx == m.cursor

	// Cursor indicator.
	cursor := "   "
	if selected {
		cursor = m.theme.Primary.Render(" ▸ ")
	}

	// Availability bullet with ◆/◇ instead of ●/○.
	var bullet string
	if p.available {
		if selected {
			bullet = m.theme.Primary.Render("◆")
		} else {
			bullet = m.theme.Success.Render("◆")
		}
	} else {
		bullet = m.theme.Dim.Render("◇")
	}

	// Provider display name.
	name := providerDisplayName(p.detected.Provider)
	var styledName string
	if selected && p.available {
		styledName = m.theme.ActiveItem.Render(name)
	} else if p.available {
		styledName = m.theme.Body.Render(name)
	} else {
		styledName = m.theme.Dim.Render(name)
	}

	// Detection source.
	var styledSource string
	if selected && p.available {
		styledSource = m.theme.Secondary.Render(p.detected.Source)
	} else {
		styledSource = m.theme.Dim.Render(p.detected.Source)
	}

	row := cursor + bullet + "  " + styledName + "    " + styledSource

	// Highlight entire row with subtle background tint when selected.
	if selected && p.available {
		row = lipgloss.NewStyle().Background(m.theme.Colors.Surface).Render(row)
	}

	return row
}

func (m *ProviderModel) viewNoProviders() string {
	w := m.width

	headerBar := renderAppHeaderBar(m.theme, w, "No Providers")

	title := m.theme.Warning.Render("◇ No AI providers detected")

	body := lipgloss.JoinVertical(lipgloss.Left,
		m.theme.Body.Render("Set one of these environment variables to get started:"),
		"",
		m.theme.Dim.Render("  export OPENAI_API_KEY=sk-..."),
		m.theme.Dim.Render("  export ANTHROPIC_API_KEY=sk-ant-..."),
		"",
		m.theme.Body.Render("Or start Ollama for local inference:"),
		"",
		m.theme.Dim.Render("  ollama serve"),
		"",
		m.theme.Body.Render("Or log in via OAuth:"),
		"",
		m.theme.Dim.Render("  specit auth login"),
	)

	inner := lipgloss.JoinVertical(lipgloss.Left, title, "", body)

	panelWidth := clamp(48, int(0.5*float64(w)), 72)
	panelTop := renderTitledPanelTop("Setup Required", m.theme.Colors.Warning, m.theme.Colors.Warning, panelWidth)
	panelBody := m.theme.Panel.Copy().
		BorderTop(false).
		BorderForeground(m.theme.Colors.Warning).
		Width(panelWidth - m.theme.Panel.GetHorizontalFrameSize()).
		Render(inner)
	panel := lipgloss.JoinVertical(lipgloss.Left, panelTop, panelBody)

	statusBar := renderAppStatusBar(m.theme, w, [][2]string{
		{"q", "quit"},
	}, "")

	centered := lipgloss.Place(w, m.height-2, lipgloss.Center, lipgloss.Center, panel)

	return lipgloss.JoinVertical(lipgloss.Left, headerBar, centered, statusBar)
}

// ---------------------------------------------------------------------------
// Cursor movement
// ---------------------------------------------------------------------------

func (m *ProviderModel) moveCursor(dir int) {
	if len(m.providers) == 0 {
		return
	}
	m.cursor += dir
	if m.cursor < 0 {
		m.cursor = len(m.providers) - 1
	}
	if m.cursor >= len(m.providers) {
		m.cursor = 0
	}
}

// ---------------------------------------------------------------------------
// Provider detection
// ---------------------------------------------------------------------------

// detectProviders uses the centralized ai.DetectProviders and wraps results
// as providerInfo with availability status.
func detectProviders() []providerInfo {
	detected := ai.DetectProviders(context.Background())
	providers := make([]providerInfo, 0, len(detected))
	for _, d := range detected {
		providers = append(providers, providerInfo{
			detected:  d,
			available: true,
		})
	}
	return providers
}

// providerDisplayName returns a human-friendly label for a provider.
func providerDisplayName(p ai.Provider) string {
	switch p {
	case ai.ProviderOpenAI:
		return "OpenAI (GPT-4o)"
	case ai.ProviderAnthropic:
		return "Anthropic (Claude)"
	case ai.ProviderOllama:
		return "Ollama (Local)"
	case ai.ProviderCopilot:
		return "GitHub Copilot"
	case ai.ProviderGeminiCLI:
		return "Google Gemini CLI"
	case ai.ProviderOpenAICodex:
		return "OpenAI Codex (ChatGPT Plus)"
	default:
		return string(p)
	}
}

// clamp returns v clamped to the range [lo, hi].
func clamp(lo, v, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
