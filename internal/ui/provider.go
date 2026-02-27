package ui

import (
	"os"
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
		case "enter":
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
	// Build the provider rows.
	var rows []string
	for i, p := range m.providers {
		rows = append(rows, m.renderProvider(i, p))
	}
	list := strings.Join(rows, "\n")

	header := m.theme.Body.Render("Found these AI providers on your system:")
	helpKeys := []string{
		m.theme.HelpKey.Render("↑↓") + m.theme.HelpBar.Render(" select"),
		m.theme.HelpKey.Render("enter") + m.theme.HelpBar.Render(" confirm"),
		m.theme.HelpKey.Render("esc") + m.theme.HelpBar.Render(" quit"),
	}
	hint := strings.Join(helpKeys, "  ·  ")

	inner := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		list,
		"",
		hint,
	)

	panelWidth := clamp(48, int(0.5*float64(m.width)), 72)
	panel := m.theme.Panel.
		BorderForeground(m.theme.Colors.Primary).
		Width(panelWidth).
		Render(inner)

	title := m.theme.PanelTitle.Render("◈ AI Provider")

	composed := lipgloss.JoinVertical(lipgloss.Left, title, panel)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, composed)
}

func (m *ProviderModel) renderProvider(idx int, p providerInfo) string {
	selected := idx == m.cursor

	// Cursor indicator.
	cursor := "   "
	if selected {
		cursor = m.theme.Primary.Render(" ▸ ")
	}

	// Availability bullet.
	var bullet string
	if p.available {
		if selected {
			bullet = m.theme.Primary.Render("●")
		} else {
			bullet = m.theme.Success.Render("●")
		}
	} else {
		bullet = m.theme.Dim.Render("○")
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

	return cursor + bullet + "  " + styledName + "    " + styledSource
}

func (m *ProviderModel) viewNoProviders() string {
	title := m.theme.Warning.Render("No AI providers detected")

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
		m.theme.Dim.Render("Press q to quit"),
	)

	inner := lipgloss.JoinVertical(lipgloss.Left, title, "", body)

	panelWidth := clamp(48, int(0.5*float64(m.width)), 72)
	panel := m.theme.Panel.
		BorderForeground(m.theme.Colors.Warning).
		Width(panelWidth).
		Render(inner)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, panel)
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

// detectProviders checks the system for available AI providers by inspecting
// environment variables. This is fast and non-blocking.
func detectProviders() []providerInfo {
	var providers []providerInfo

	// OpenAI
	openaiKey := os.Getenv("OPENAI_API_KEY")
	providers = append(providers, providerInfo{
		detected: ai.DetectedProvider{
			Provider: ai.ProviderOpenAI,
			Source:   "OPENAI_API_KEY",
			Models:   []string{"gpt-4o"},
		},
		available: openaiKey != "",
	})

	// Anthropic
	anthropicKey := os.Getenv("ANTHROPIC_API_KEY")
	providers = append(providers, providerInfo{
		detected: ai.DetectedProvider{
			Provider: ai.ProviderAnthropic,
			Source:   "ANTHROPIC_API_KEY",
			Models:   []string{"claude-sonnet-4-20250514"},
		},
		available: anthropicKey != "",
	})

	// Ollama — check OLLAMA_HOST env var as a proxy for availability.
	ollamaHost := os.Getenv("OLLAMA_HOST")
	ollamaSource := "not running"
	if ollamaHost != "" {
		ollamaSource = "OLLAMA_HOST"
	}
	providers = append(providers, providerInfo{
		detected: ai.DetectedProvider{
			Provider: ai.ProviderOllama,
			Source:   ollamaSource,
		},
		available: ollamaHost != "",
	})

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
