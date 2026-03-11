package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type previewLoadedMsg struct {
	content string
	err     error
}

type PreviewModel struct {
	theme       Theme
	width       int
	height      int
	view        viewport.Model
	content     string
	raw         bool
	err         error
	panelRect   mouseRect
	toggleRect  mouseRect
	reloadRect  mouseRect
	backRect    mouseRect
	actionLineY int
}

func NewPreviewModel(t Theme, w, h int) *PreviewModel {
	v := viewport.New(max(20, w-6), max(8, h-8))
	return &PreviewModel{
		theme:  t,
		width:  w,
		height: h,
		view:   v,
	}
}

func (m *PreviewModel) Init() tea.Cmd {
	return m.loadSpec()
}

func (m *PreviewModel) Update(msg tea.Msg) (ScreenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateLayout()
		m.refresh()
		return m, nil
	case previewLoadedMsg:
		m.content = msg.content
		m.err = msg.err
		m.refresh()
		return m, nil
	case tea.MouseMsg:
		return m, m.handleMouse(msg)
	case tea.KeyMsg:
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "esc":
			return m, transitionTo(ScreenDone)
		case "r":
			return m, m.loadSpec()
		case "t":
			m.raw = !m.raw
			m.refresh()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.view, cmd = m.view.Update(msg)
	return m, cmd
}

func (m *PreviewModel) View() string {
	if m.width == 0 {
		return ""
	}
	headerRight := ".spec preview"
	if m.raw {
		headerRight += " (raw)"
	}
	headerBar := renderAppHeaderBar(m.theme, m.width, headerRight)
	topSep := m.theme.Separator.Render(strings.Repeat("─", m.width))
	actionLine := m.renderActionLine()
	panelWidth := m.width
	panelTop := renderTitledPanelTop("◇ Spec Preview", m.theme.Colors.Text, m.theme.Colors.Muted, panelWidth)
	panelBody := m.theme.PreviewPanel.Copy().
		BorderTop(false).
		Width(panelWidth - m.theme.PreviewPanel.GetHorizontalFrameSize()).
		Height(max(6, m.height-6)).
		Render(m.view.View())
	panel := lipgloss.JoinVertical(lipgloss.Left, panelTop, panelBody)
	m.updateHitZones(panelWidth, panel)
	statusBar := renderAppStatusBar(m.theme, m.width, [][2]string{
		{"↑↓", "scroll"},
		{"t", "toggle style"},
		{"r", "reload"},
		{"esc", "back"},
	}, "")
	return lipgloss.JoinVertical(lipgloss.Left, headerBar, topSep, actionLine, panel, statusBar)
}

func (m *PreviewModel) loadSpec() tea.Cmd {
	return func() tea.Msg {
		data, err := os.ReadFile(".spec")
		if err != nil {
			return previewLoadedMsg{err: fmt.Errorf("read .spec: %w", err)}
		}
		return previewLoadedMsg{content: string(data)}
	}
}

func (m *PreviewModel) updateLayout() {
	m.view.Width = max(20, m.width-m.theme.PreviewPanel.GetHorizontalFrameSize())
	m.view.Height = max(6, m.height-9)
}

func (m *PreviewModel) refresh() {
	if m.err != nil {
		m.view.SetContent(m.theme.Error.Render(m.err.Error()))
		return
	}
	if m.raw {
		m.view.SetContent(m.content)
		return
	}
	lines := strings.Split(strings.TrimRight(m.content, "\n"), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			out = append(out, m.theme.Dim.Render(line))
			continue
		}
		idx := strings.Index(line, ":")
		if idx <= 0 {
			out = append(out, m.theme.Body.Render(line))
			continue
		}
		key := line[:idx+1]
		val := ""
		if idx+1 < len(line) {
			val = line[idx+1:]
		}
		out = append(out, m.theme.Secondary.Render(key)+m.theme.Body.Render(val))
	}
	m.view.SetContent(strings.Join(out, "\n"))
}

func (m *PreviewModel) renderActionLine() string {
	actions := "[Toggle Style]  [Reload]  [Back]"
	return lipgloss.NewStyle().
		Foreground(m.theme.Colors.Secondary).
		Background(m.theme.Colors.Surface).
		Width(m.width).
		PaddingLeft(1).
		Render(actions)
}

func (m *PreviewModel) updateHitZones(panelWidth int, panel string) {
	panelH := lipgloss.Height(panel)
	panelX := 0
	panelY := 3 // header + separator + action line
	m.panelRect = mouseRect{x: panelX, y: panelY, w: panelWidth, h: panelH}

	m.actionLineY = 2
	line := " [Toggle Style]  [Reload]  [Back]"
	toggleLabel := "[Toggle Style]"
	reloadLabel := "[Reload]"
	backLabel := "[Back]"
	toggleX := strings.Index(line, toggleLabel)
	reloadX := strings.Index(line, reloadLabel)
	backX := strings.Index(line, backLabel)
	m.toggleRect = mouseRect{x: max(0, toggleX), y: m.actionLineY, w: len(toggleLabel), h: 1}
	m.reloadRect = mouseRect{x: max(0, reloadX), y: m.actionLineY, w: len(reloadLabel), h: 1}
	m.backRect = mouseRect{x: max(0, backX), y: m.actionLineY, w: len(backLabel), h: 1}
}

func (m *PreviewModel) handleMouse(msg tea.MouseMsg) tea.Cmd {
	if msg.Action != tea.MouseActionPress {
		return nil
	}

	switch msg.Button {
	case tea.MouseButtonWheelUp:
		m.view.LineUp(3)
		return nil
	case tea.MouseButtonWheelDown:
		m.view.LineDown(3)
		return nil
	case tea.MouseButtonLeft:
		switch {
		case m.toggleRect.contains(msg.X, msg.Y):
			m.raw = !m.raw
			m.refresh()
			return nil
		case m.reloadRect.contains(msg.X, msg.Y):
			return m.loadSpec()
		case m.backRect.contains(msg.X, msg.Y):
			return transitionTo(ScreenDone)
		case m.panelRect.contains(msg.X, msg.Y):
			// Click within panel gives focus to content and keeps scroll active.
			return nil
		}
	}
	return nil
}
