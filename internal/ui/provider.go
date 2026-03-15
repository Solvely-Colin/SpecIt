package ui

import (
	"context"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Solvely-Colin/specit/internal/ai"
)

// providerInfo pairs a DetectedProvider with its availability status.
type providerInfo struct {
	detected  ai.DetectedProvider
	available bool
}

// ProviderModel lets the user pick an AI provider from those detected on the
// system. Unavailable providers are shown with a note in the list description.
type ProviderModel struct {
	theme        Theme
	width        int
	height       int
	providers    []providerInfo
	hasAvailable bool
	list         list.Model
}

// NewProviderModel creates the provider selection screen.
func NewProviderModel(t Theme, w, h int) *ProviderModel {
	providers := detectProviders()

	hasAvailable := false
	items := make([]list.Item, 0, len(providers))
	firstAvailable := 0
	for i, p := range providers {
		if p.available && !hasAvailable {
			firstAvailable = i
			hasAvailable = true
		}

		name := providerDisplayName(p.detected.Provider)
		desc := p.detected.Source
		if !p.available {
			desc += " · unavailable"
		}

		items = append(items, bubbleListItem{
			title:  name,
			desc:   desc,
			filter: name + " " + p.detected.Source,
			value:  i,
		})
	}

	lm := newThemedList(t, "Providers", max(28, w-10), max(10, h-10), items)
	lm.SetShowStatusBar(false)
	lm.SetShowPagination(false)
	lm.SetShowHelp(true)
	if len(items) > 0 {
		lm.Select(firstAvailable)
	}

	m := &ProviderModel{
		theme:        t,
		width:        w,
		height:       h,
		providers:    providers,
		hasAvailable: hasAvailable,
		list:         lm,
	}
	m.updateListSize()
	return m
}

// Init satisfies ScreenModel.
func (m *ProviderModel) Init() tea.Cmd {
	return nil
}

// Update satisfies ScreenModel.
func (m *ProviderModel) Update(msg tea.Msg) (ScreenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateListSize()
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "enter", "ctrl+j", "ctrl+m":
			if info, ok := m.selectedProvider(); ok && info.available {
				selected := info.detected
				return m, func() tea.Msg {
					return providerSelectedMsg{provider: selected}
				}
			}
			return m, m.list.NewStatusMessage("Selected provider is not ready yet.")
		case "esc", "q":
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// View satisfies ScreenModel.
func (m *ProviderModel) View() string {
	if m.width == 0 {
		return ""
	}
	if len(m.providers) == 0 {
		return m.viewNoProviders()
	}
	return m.viewProviderList()
}

func (m *ProviderModel) viewProviderList() string {
	w := m.width
	headerBar := renderAppHeaderBar(m.theme, w, "Select Provider")

	headerText := "Found these AI providers on your system:"
	if !m.hasAvailable {
		headerText = "Detected providers on your system, but none are ready for the interactive interview yet:"
	}

	inner := lipgloss.JoinVertical(
		lipgloss.Left,
		m.theme.Body.Render(headerText),
		"",
		m.list.View(),
		"",
		m.theme.Dim.Italic(true).Render("Press enter to continue, or run: specit auth login"),
	)

	panelWidth := clamp(48, int(0.5*float64(w)), 72)
	panelTop := renderTitledPanelTop("◈ AI Provider", m.theme.Colors.Primary, m.theme.Colors.Primary, panelWidth)
	panelBody := m.theme.Panel.Copy().
		BorderTop(false).
		BorderForeground(m.theme.Colors.Primary).
		Width(panelWidth - m.theme.Panel.GetHorizontalFrameSize()).
		Render(inner)
	panel := lipgloss.JoinVertical(lipgloss.Left, panelTop, panelBody)

	centered := lipgloss.Place(w, m.height-2, lipgloss.Center, lipgloss.Center, panel)
	return lipgloss.JoinVertical(lipgloss.Left, headerBar, centered)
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

func (m *ProviderModel) updateListSize() {
	panelWidth := clamp(48, int(0.5*float64(m.width)), 72)
	innerWidth := max(24, panelWidth-m.theme.Panel.GetHorizontalFrameSize())
	bodyHeight := max(10, m.height-12)
	m.list.SetSize(innerWidth, bodyHeight)
}

func (m *ProviderModel) selectedProvider() (providerInfo, bool) {
	selected, ok := m.list.SelectedItem().(bubbleListItem)
	if !ok {
		return providerInfo{}, false
	}
	idx, ok := selected.value.(int)
	if !ok || idx < 0 || idx >= len(m.providers) {
		return providerInfo{}, false
	}
	return m.providers[idx], true
}

// detectProviders uses the centralized ai.DetectProviders and wraps results
// as providerInfo with availability status.
func detectProviders() []providerInfo {
	detected := ai.DetectProviders(context.Background())
	providers := make([]providerInfo, 0, len(detected))
	for _, d := range detected {
		available, reason := providerAvailability(d)
		if reason != "" {
			d.Source = d.Source + " · " + reason
		}
		providers = append(providers, providerInfo{
			detected:  d,
			available: available,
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
