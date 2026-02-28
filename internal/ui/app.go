package ui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Solvely-Colin/specit/internal/ai"
	"github.com/Solvely-Colin/specit/internal/detect"
)

const (
	minTermWidth  = 80
	minTermHeight = 24
)

// ---------------------------------------------------------------------------
// Screen state machine
// ---------------------------------------------------------------------------

// Screen identifies which screen the TUI is currently showing.
type Screen int

const (
	ScreenSplash Screen = iota
	ScreenProviderSelect
	ScreenInterview
	ScreenPreview
	ScreenDone
)

// ScreenModel is the interface every screen must implement.
// It mirrors tea.Model but returns ScreenModel instead of tea.Model,
// keeping the type system tight within the screen state machine.
type ScreenModel interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (ScreenModel, tea.Cmd)
	View() string
}

// ---------------------------------------------------------------------------
// Inter-screen messages
// ---------------------------------------------------------------------------

// screenTransitionMsg tells the root model to switch to a new screen.
type screenTransitionMsg struct {
	screen Screen
}

// providerSelectedMsg is sent when the user picks an AI provider.
type providerSelectedMsg struct {
	provider ai.DetectedProvider
}

// providerReadyMsg is sent when the async client build + codebase scan finishes.
type providerReadyMsg struct {
	client   ai.Client
	detected *detect.DetectedStack
	err      error
}

// transitionTo returns a tea.Cmd that emits a screenTransitionMsg.
func transitionTo(s Screen) tea.Cmd {
	return func() tea.Msg {
		return screenTransitionMsg{screen: s}
	}
}

// ---------------------------------------------------------------------------
// Root application model
// ---------------------------------------------------------------------------

// App is the root Bubble Tea model. It owns the screen state machine,
// theme, shared state, and delegates to the active screen's model.
type App struct {
	theme  Theme
	screen Screen
	active ScreenModel
	width  int
	height int
	// Shared state carried between screens.
	provider      *ai.DetectedProvider
	providerLabel string
	client        ai.Client
	detected      *detect.DetectedStack
}

// NewApp creates a fresh App starting on the splash screen.
func NewApp() *App {
	t := DefaultTheme()
	return &App{
		theme:  t,
		screen: ScreenSplash,
		active: NewSplashModel(t),
	}
}

// Init satisfies tea.Model.
func (a *App) Init() tea.Cmd {
	return a.active.Init()
}

// Update satisfies tea.Model. Global keybinds are handled here;
// everything else is delegated to the active screen.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		// Fall through to forward resize to active screen.

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "ctrl+q":
			return a, tea.Quit
		}
		// Non-global keys fall through to active screen.

	case screenTransitionMsg:
		return a, a.switchScreen(msg.screen)

	case providerSelectedMsg:
		a.provider = &msg.provider
		pLabel := providerDisplayName(msg.provider.Provider)
		if msg.provider.AuthType != "" {
			pLabel += " (" + msg.provider.AuthType + ")"
		}
		a.providerLabel = pLabel
		// Show a loading screen while we build the client + scan codebase.
		a.active = NewLoadingModel(a.theme, a.width, a.height, pLabel)
		initCmd := a.active.Init()
		// Run the blocking work asynchronously so the TUI stays responsive.
		provider := msg.provider
		loadCmd := func() tea.Msg {
			client := buildClient(provider)
			d, _ := detect.New(".").Scan()
			return providerReadyMsg{client: client, detected: d}
		}
		return a, tea.Batch(initCmd, loadCmd)

	case providerReadyMsg:
		a.client = msg.client
		a.detected = msg.detected
		return a, a.switchScreen(ScreenInterview)
	}

	// Forward to the active screen.
	var cmd tea.Cmd
	a.active, cmd = a.active.Update(msg)
	return a, cmd
}

// View satisfies tea.Model.
func (a *App) View() string {
	if a.width > 0 && a.height > 0 && (a.width < minTermWidth || a.height < minTermHeight) {
		return a.viewTooSmall()
	}
	return a.active.View()
}

// viewTooSmall returns a centered message when the terminal is too small.
func (a *App) viewTooSmall() string {
	msg := fmt.Sprintf(
		"Terminal too small (%d×%d)\nSpecIt needs at least %d×%d\n\nResize your terminal to continue.",
		a.width, a.height, minTermWidth, minTermHeight,
	)
	styled := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#f0a500")).
		Bold(true).
		Align(lipgloss.Center).
		Render(msg)
	return lipgloss.Place(a.width, a.height, lipgloss.Center, lipgloss.Center, styled)
}

// switchScreen creates the target screen's model and initialises it.
func (a *App) switchScreen(s Screen) tea.Cmd {
	a.screen = s
	switch s {
	case ScreenProviderSelect:
		a.active = NewProviderModel(a.theme, a.width, a.height)
	case ScreenInterview:
		a.active = NewInterviewModel(a.theme, a.width, a.height, a.client, a.detected, a.providerLabel)
	default:
		// Interview, Preview, and Done all land here for now.
		a.active = NewDoneModel(a.theme, a.width, a.height)
	}
	return a.active.Init()
}

func buildClient(provider ai.DetectedProvider) ai.Client {
	// If the provider carries a resolved API key (from env var or OAuth), use it.
	key := provider.APIKey

	switch provider.Provider {
	case ai.ProviderOpenAI:
		if key == "" {
			key = os.Getenv("OPENAI_API_KEY")
		}
		return ai.NewOpenAIClient(key)

	case ai.ProviderAnthropic:
		if provider.AuthType == "oauth" && key != "" {
			return ai.NewAnthropicClientWithOAuth(key)
		}
		if key == "" {
			key = os.Getenv("ANTHROPIC_API_KEY")
		}
		// OAuth tokens in env vars start with sk-ant-oat — use Bearer auth.
		if strings.HasPrefix(key, "sk-ant-oat") {
			return ai.NewAnthropicClientWithOAuth(key)
		}
		return ai.NewAnthropicClient(key)

	case ai.ProviderOllama:
		host := os.Getenv("OLLAMA_HOST")
		return ai.NewOllamaClient(host)

	case ai.ProviderCopilot:
		// Copilot tokens work with the OpenAI-compatible API
		if key != "" {
			return ai.NewOpenAIClientWithBaseURL(key, provider.BaseURL)
		}
		return nil

	case ai.ProviderOpenAICodex:
		// Codex tokens work with the standard OpenAI API
		if key != "" {
			return ai.NewOpenAIClient(key)
		}
		return nil

	case ai.ProviderGeminiCLI:
		// Gemini CLI tokens — for now we don't have a Gemini client
		// so this is a placeholder that returns nil.
		return nil

	default:
		return nil
	}
}

// RunApp starts the Bubble Tea program in fullscreen mode.
func RunApp() error {
	p := tea.NewProgram(NewApp(), tea.WithAltScreen(), tea.WithMouseAllMotion())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("specit ui: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// DoneModel — placeholder "Coming Soon" screen
// ---------------------------------------------------------------------------

// DoneModel shows a simple message when landing on an unimplemented screen.
type DoneModel struct {
	theme  Theme
	width  int
	height int
}

// NewDoneModel creates the placeholder screen.
func NewDoneModel(t Theme, w, h int) *DoneModel {
	return &DoneModel{theme: t, width: w, height: h}
}

// Init satisfies ScreenModel.
func (m *DoneModel) Init() tea.Cmd { return nil }

// Update satisfies ScreenModel.
func (m *DoneModel) Update(msg tea.Msg) (ScreenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			return m, tea.Quit
		}
	}
	return m, nil
}

// View satisfies ScreenModel.
func (m *DoneModel) View() string {
	if m.width == 0 {
		return ""
	}

	title := m.theme.Title.Render("✨ Coming Soon")
	body := m.theme.Dim.Render("The interview experience is being crafted.")
	hint := m.theme.Dim.Render("Press q to quit")

	content := lipgloss.JoinVertical(lipgloss.Center,
		title,
		"",
		body,
		"",
		hint,
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}
