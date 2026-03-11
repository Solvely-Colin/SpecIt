package ui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var loadingFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
var loadingStages = []string{
	"Authenticating provider session",
	"Inspecting repo structure",
	"Detecting languages, frameworks, and data stores",
	"Building interview context",
}

// tickMsg drives the spinner animation.
type tickMsg time.Time

// LoadingModel shows an animated spinner while the provider client is being
// built and the codebase is scanned. This keeps the TUI responsive instead of
// freezing during blocking I/O.
type LoadingModel struct {
	theme    Theme
	width    int
	height   int
	provider string
	frame    int
	stage    int
}

// NewLoadingModel creates a loading screen that shows while connecting.
func NewLoadingModel(t Theme, w, h int, provider string) *LoadingModel {
	return &LoadingModel{
		theme:    t,
		width:    w,
		height:   h,
		provider: provider,
	}
}

// Init satisfies ScreenModel — starts the spinner tick.
func (m *LoadingModel) Init() tea.Cmd {
	return tickCmd()
}

// Update satisfies ScreenModel.
func (m *LoadingModel) Update(msg tea.Msg) (ScreenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		m.frame++
		if m.frame%7 == 0 {
			m.stage = (m.stage + 1) % len(loadingStages)
		}
		return m, tickCmd()

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "ctrl+q":
			return m, tea.Quit
		}
	}
	return m, nil
}

// View satisfies ScreenModel.
func (m *LoadingModel) View() string {
	if m.width == 0 {
		return ""
	}

	headerBar := renderAppHeaderBar(m.theme, m.width, "Connecting")

	spinner := m.theme.Primary.Render(loadingFrames[m.frame%len(loadingFrames)])

	line1 := spinner + "  " + m.theme.Body.Render("Connecting to "+m.provider+"...")
	line2 := m.theme.Dim.Render(loadingStages[m.stage])
	progress := m.renderProgressBar()

	content := lipgloss.JoinVertical(lipgloss.Center, line1, "", line2, "", progress)

	panelWidth := clamp(48, int(0.5*float64(m.width)), 72)
	panelTop := renderTitledPanelTop("◈ Initializing", m.theme.Colors.Primary, m.theme.Colors.Primary, panelWidth)
	panelBody := m.theme.Panel.Copy().
		BorderTop(false).
		BorderForeground(m.theme.Colors.Primary).
		Width(panelWidth - m.theme.Panel.GetHorizontalFrameSize()).
		Render(content)
	panel := lipgloss.JoinVertical(lipgloss.Left, panelTop, panelBody)

	statusBar := renderAppStatusBar(m.theme, m.width, [][2]string{
		{"ctrl+c", "quit"},
	}, "")

	centered := lipgloss.Place(m.width, m.height-2, lipgloss.Center, lipgloss.Center, panel)
	return lipgloss.JoinVertical(lipgloss.Left, headerBar, centered, statusBar)
}

func (m *LoadingModel) renderProgressBar() string {
	total := len(loadingFrames)
	idx := m.frame % total
	if total <= 1 {
		return ""
	}
	filled := int(float64(idx+1) / float64(total) * 20)
	if filled < 1 {
		filled = 1
	}
	if filled > 20 {
		filled = 20
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", 20-filled)
	return m.theme.Secondary.Render(bar)
}

// tickCmd returns a tea.Cmd that fires a tickMsg after a short interval.
func tickCmd() tea.Cmd {
	return tea.Tick(80*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}
