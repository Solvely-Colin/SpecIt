package ui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ---------------------------------------------------------------------------
// Animation tuning
// ---------------------------------------------------------------------------

const (
	splashCharsPerTick = 6                     // Non-newline characters revealed per tick.
	splashTickDuration = 40 * time.Millisecond // Time between animation frames.
	taglineFadeSteps   = 5                     // Brightness steps for the tagline fade-in.
	splashHoldTicks    = 12                    // Ticks to hold after full reveal before auto-transition.
)

// ---------------------------------------------------------------------------
// ASCII art — standard figlet font, lightly trimmed
// ---------------------------------------------------------------------------

var splashLogo = strings.Trim(`
   ____                  ___ _
  / ___| _ __   ___  ___|_ _| |_
  \___ \| '_ \ / _ \/ __|| || __|
   ___) | |_) |  __/ (__ | || |_
  |____/| .__/ \___|\___|___|\__|
        |_|`, "\n")

const splashTagline = "The intuitive project spec"

// ---------------------------------------------------------------------------
// Tick message
// ---------------------------------------------------------------------------

// splashTickMsg drives the frame-based animation.
type splashTickMsg time.Time

func tickSplash() tea.Cmd {
	return tea.Tick(splashTickDuration, func(t time.Time) tea.Msg {
		return splashTickMsg(t)
	})
}

// ---------------------------------------------------------------------------
// Model
// ---------------------------------------------------------------------------

// SplashModel renders the animated SpecIt logo with a typewriter reveal,
// tagline fade-in, and auto-transition to the provider selection screen.
type SplashModel struct {
	theme  Theme
	width  int
	height int
	ready  bool // true after first WindowSizeMsg

	// Animation state.
	revealedChars int // How many non-newline logo characters are visible.
	logoCharCount int // Total non-newline rune count in the logo.
	taglinePhase  int // 0 = hidden, 1..taglineFadeSteps = fading in.
	holdCounter   int // Ticks remaining after full reveal.
	done          bool
}

// NewSplashModel creates the splash screen model.
func NewSplashModel(t Theme) *SplashModel {
	// Count non-newline runes — these are the characters the typewriter reveals.
	charCount := 0
	for _, r := range splashLogo {
		if r != '\n' {
			charCount++
		}
	}
	return &SplashModel{
		theme:         t,
		logoCharCount: charCount,
	}
}

// Init satisfies ScreenModel. We wait for WindowSizeMsg before starting the
// animation so the first frame is correctly centred.
func (m *SplashModel) Init() tea.Cmd { return nil }

// Update satisfies ScreenModel.
func (m *SplashModel) Update(msg tea.Msg) (ScreenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if !m.ready {
			m.ready = true
			return m, tickSplash() // Start the animation.
		}
		return m, nil

	case tea.KeyMsg:
		// Any key skips the splash.
		if !m.done {
			m.done = true
			return m, transitionTo(ScreenProviderSelect)
		}

	case splashTickMsg:
		if m.done {
			return m, nil
		}
		return m, m.advance()
	}

	return m, nil
}

// View satisfies ScreenModel.
func (m *SplashModel) View() string {
	if !m.ready {
		return ""
	}

	// Build the partially-revealed logo with a block cursor.
	showCursor := m.revealedChars > 0 && m.revealedChars < m.logoCharCount
	logo := revealString(splashLogo, m.revealedChars, showCursor)
	styledLogo := m.theme.Primary.Bold(true).Render(logo)

	// Tagline with progressive fade-in.
	var tagline string
	if m.taglinePhase > 0 {
		tagline = m.renderTagline()
	}

	// Compose vertically: logo, gap, tagline, gap, skip hint.
	parts := []string{styledLogo}
	if tagline != "" {
		parts = append(parts, "", tagline)
	}

	skipHint := m.theme.Dim.Render("press any key to skip")
	content := lipgloss.JoinVertical(lipgloss.Center, parts...)
	composed := lipgloss.JoinVertical(lipgloss.Center, content, "", "", skipHint)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, composed)
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

// advance moves the animation forward by one frame.
func (m *SplashModel) advance() tea.Cmd {
	// Phase 1: Reveal logo characters.
	if m.revealedChars < m.logoCharCount {
		m.revealedChars += splashCharsPerTick
		if m.revealedChars > m.logoCharCount {
			m.revealedChars = m.logoCharCount
		}
		return tickSplash()
	}

	// Phase 2: Fade in tagline.
	if m.taglinePhase < taglineFadeSteps {
		m.taglinePhase++
		return tickSplash()
	}

	// Phase 3: Hold, then auto-transition.
	m.holdCounter++
	if m.holdCounter >= splashHoldTicks {
		m.done = true
		return transitionTo(ScreenProviderSelect)
	}
	return tickSplash()
}

// renderTagline returns the tagline styled at the current fade brightness.
func (m *SplashModel) renderTagline() string {
	// Progressively brighter grays for the fade-in effect.
	fadeColors := []lipgloss.Color{
		lipgloss.Color("#3d3e56"),
		lipgloss.Color("#5a5b6e"),
		lipgloss.Color("#7778a0"),
		lipgloss.Color("#8889a0"),
		lipgloss.Color("#b0b1c8"),
	}
	idx := m.taglinePhase - 1
	if idx >= len(fadeColors) {
		idx = len(fadeColors) - 1
	}
	style := lipgloss.NewStyle().
		Foreground(fadeColors[idx]).
		Italic(true)
	return style.Render(splashTagline)
}

// revealString returns s with only the first n non-newline characters visible.
// Unrevealed characters are replaced with spaces to preserve the rectangular
// layout. If showCursor is true a block cursor (█) is placed at position n.
func revealString(s string, n int, showCursor bool) string {
	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s) + 4)

	count := 0
	cursorPlaced := false
	for _, r := range runes {
		if r == '\n' {
			b.WriteRune('\n')
			continue
		}
		if count < n {
			b.WriteRune(r)
		} else if showCursor && !cursorPlaced {
			b.WriteRune('█')
			cursorPlaced = true
		} else {
			b.WriteRune(' ')
		}
		count++
	}
	return b.String()
}
