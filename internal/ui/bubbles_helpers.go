package ui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

type bubbleListItem struct {
	title  string
	desc   string
	filter string
	value  any
}

func (i bubbleListItem) Title() string {
	return i.title
}

func (i bubbleListItem) Description() string {
	return i.desc
}

func (i bubbleListItem) FilterValue() string {
	if i.filter != "" {
		return i.filter
	}
	return i.title + " " + i.desc
}

type staticHelpKeyMap struct {
	short []key.Binding
	full  [][]key.Binding
}

func (m staticHelpKeyMap) ShortHelp() []key.Binding {
	return m.short
}

func (m staticHelpKeyMap) FullHelp() [][]key.Binding {
	return m.full
}

func newThemedList(t Theme, title string, width, height int, items []list.Item) list.Model {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.NormalTitle = lipgloss.NewStyle().
		Foreground(t.Colors.Text).
		Padding(0, 0, 0, 2)
	delegate.Styles.NormalDesc = lipgloss.NewStyle().
		Foreground(t.Colors.Dim).
		Padding(0, 0, 0, 2)
	delegate.Styles.SelectedTitle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(t.Colors.Primary).
		Foreground(t.Colors.Primary).
		Bold(true).
		Padding(0, 0, 0, 1)
	delegate.Styles.SelectedDesc = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(t.Colors.Primary).
		Foreground(t.Colors.Secondary).
		Padding(0, 0, 0, 1)
	delegate.Styles.DimmedTitle = lipgloss.NewStyle().
		Foreground(t.Colors.Dim).
		Padding(0, 0, 0, 2)
	delegate.Styles.DimmedDesc = lipgloss.NewStyle().
		Foreground(t.Colors.Muted).
		Padding(0, 0, 0, 2)
	delegate.Styles.FilterMatch = lipgloss.NewStyle().
		Foreground(t.Colors.Primary).
		Underline(true)

	lm := list.New(items, delegate, width, height)
	lm.Title = title
	lm.DisableQuitKeybindings()
	lm.SetShowStatusBar(false)
	lm.SetShowPagination(false)
	lm.Styles.Title = lipgloss.NewStyle().
		Background(t.Colors.Primary).
		Foreground(t.Colors.Surface).
		Bold(true).
		Padding(0, 1)
	lm.Styles.TitleBar = lipgloss.NewStyle().Padding(0, 0, 1, 0)
	lm.Styles.FilterPrompt = lipgloss.NewStyle().Foreground(t.Colors.Primary)
	lm.Styles.FilterCursor = lipgloss.NewStyle().Foreground(t.Colors.Primary)
	lm.Styles.HelpStyle = lipgloss.NewStyle().Foreground(t.Colors.Dim).PaddingTop(1)
	lm.Styles.NoItems = lipgloss.NewStyle().Foreground(t.Colors.Dim)
	lm.Styles.ActivePaginationDot = lipgloss.NewStyle().Foreground(t.Colors.Primary).SetString("•")
	lm.Styles.InactivePaginationDot = lipgloss.NewStyle().Foreground(t.Colors.Dim).SetString("•")
	lm.Help = newThemedHelp(t)
	return lm
}

func newThemedHelp(t Theme) help.Model {
	h := help.New()
	h.Styles.ShortKey = lipgloss.NewStyle().Foreground(t.Colors.Primary)
	h.Styles.ShortDesc = lipgloss.NewStyle().Foreground(t.Colors.Dim)
	h.Styles.ShortSeparator = lipgloss.NewStyle().Foreground(t.Colors.Muted)
	h.Styles.FullKey = lipgloss.NewStyle().Foreground(t.Colors.Primary)
	h.Styles.FullDesc = lipgloss.NewStyle().Foreground(t.Colors.Dim)
	h.Styles.FullSeparator = lipgloss.NewStyle().Foreground(t.Colors.Muted)
	h.Styles.Ellipsis = lipgloss.NewStyle().Foreground(t.Colors.Muted)
	return h
}

func renderHelpStatusBar(t Theme, width int, h help.Model, km help.KeyMap, rightText string) string {
	left := " " + h.View(km)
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
