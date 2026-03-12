package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Solvely-Colin/specit/internal/ai"
	"github.com/Solvely-Colin/specit/internal/detect"
	"github.com/Solvely-Colin/specit/internal/interview"
	"github.com/Solvely-Colin/specit/internal/planning"
	"github.com/Solvely-Colin/specit/internal/spec"
)

type interviewMode int

const (
	modeStreaming interviewMode = iota
	modeWaiting
	modeExtracting
	modeComplete
)

const interviewInputCharLimit = 20000

type interviewFocus int

const (
	focusInput interviewFocus = iota
	focusHistory
	focusPreview
)

type chatEntry struct {
	question bool
	text     string
}

type aiStreamChunkMsg struct {
	text string
}

type aiStreamDoneMsg struct {
	err error
}

type aiStreamClosedMsg struct{}

type completeDelayMsg struct{}
type demoAdvanceMsg struct{}
type demoTypeMsg struct{}
type demoSubmitMsg struct{}

var metaCommentRe = regexp.MustCompile(`(?s)<!--META\s*(\{.*?\})\s*-->\s*$`)
var demoSpaceRe = regexp.MustCompile(`\s+`)

type extractionDoneMsg struct {
	patch  *interview.SpecPatch
	memory *interview.MemoryUpdate
	err    error
}

type questionMeta struct {
	Section        string   `json:"section"`
	Missing        []string `json:"missing"`
	ReadyToAdvance bool     `json:"ready_to_advance"`
	TargetField    string   `json:"target_field"`
}

type commandAction struct {
	id          string
	title       string
	shortcut    string
	description string
}

type planningMenuItem struct {
	id          string
	title       string
	description string
	profileID   string
	framework   string
	create      bool
}

type planningEditorField struct {
	label       string
	description string
	key         string
}

var planningEditorFields = []planningEditorField{
	{label: "Summary", description: "Short handoff summary", key: "summary"},
	{label: "Goals", description: "One per line", key: "goals"},
	{label: "Constraints", description: "One per line", key: "constraints"},
	{label: "Deliverables", description: "One per line", key: "deliverables"},
}

var interviewCommandActions = []commandAction{
	{id: "save", title: "Save snapshot", shortcut: "ctrl+s", description: "Write current .spec immediately"},
	{id: "planning", title: "Manage planning profile", shortcut: "ctrl+l", description: "Switch or create planning frameworks"},
	{id: "toggle_preview", title: "Toggle preview mode", shortcut: "ctrl+p", description: "Switch styled/raw preview"},
	{id: "toggle_intent", title: "Toggle AI intent hints", shortcut: "/intent", description: "Show/hide advanced intent hints"},
	{id: "next", title: "Advance section", shortcut: "/next", description: "Extract and move to next section"},
	{id: "done", title: "Finish interview", shortcut: "/done", description: "Finalize and save .spec now"},
	{id: "show_help", title: "Show shortcuts", shortcut: "ctrl+/", description: "Open full keyboard + mouse help"},
	{id: "open_preview", title: "Open full preview", shortcut: "ctrl+o", description: "Open the dedicated preview screen"},
}

type InterviewModel struct {
	theme    Theme
	width    int
	height   int
	client   ai.Client
	detected *detect.DetectedStack

	engine           *interview.Engine
	cards            []interview.SectionCard
	fallbackSections []interview.Section
	extractor        *interview.Extractor

	sectionIdx  int
	questionIdx int
	mode        interviewMode

	currentQuestion     string
	currentMeta         *questionMeta
	offlineStarterAsked map[interview.SectionID]bool
	streamingText       strings.Builder
	streamCh            <-chan tea.Msg

	chat     []chatEntry
	history  viewport.Model
	preview  viewport.Model
	input    textarea.Model
	progress progress.Model
	spinner  spinner.Model
	focus    interviewFocus

	savedSpec       bool
	saveErr         error
	providerLabel   string
	compactMode     bool
	helpVisible     bool
	quitArmed       bool
	quitArmedAt     time.Time
	lastSavedAt     time.Time
	rawPreview      bool
	showIntentHints bool
	commandCenter   bool
	commandCursor   int
	planningCenter  bool
	planningCursor  int
	planningEditor  bool
	planningEditIdx int
	planningDraft   spec.PlanningProfile
	planningInput   textarea.Model
	finishPending   bool
	pendingJump     int
	coveredFields   map[interview.SectionID]map[string]bool
	interviewRect   mouseRect
	previewRect     mouseRect
	sectionRect     mouseRect
	commandRect     mouseRect
	commandRows     []mouseRect
	planningRect    mouseRect
	planningRows    []mouseRect
	inputBodyRows   int
	demoAuto        bool
	demoScript      map[interview.SectionID][]string
	demoSectionStep map[interview.SectionID]int
	demoUsedAnswers map[interview.SectionID]map[string]bool
	demoTypingRunes []rune
	demoTypingPos   int
	// Cached layout dimensions (single source of truth, set by updateLayout)
	leftPanelW  int
	rightPanelW int
	innerLeftW  int
	innerRightW int
	panelInnerH int
}

func NewInterviewModel(t Theme, w, h int, client ai.Client, detected *detect.DetectedStack, providerLabel string, bootstrapWarn string) *InterviewModel {
	in := textarea.New()
	in.Focus()
	in.Prompt = ""
	in.Placeholder = "Type your answer..."
	in.ShowLineNumbers = false
	in.EndOfBufferCharacter = ' '
	in.FocusedStyle.Base = lipgloss.NewStyle()
	in.BlurredStyle.Base = lipgloss.NewStyle()
	in.FocusedStyle.CursorLine = lipgloss.NewStyle()
	in.BlurredStyle.CursorLine = lipgloss.NewStyle()
	in.FocusedStyle.Placeholder = t.Dim
	in.BlurredStyle.Placeholder = t.Dim
	in.FocusedStyle.Text = t.Body
	in.BlurredStyle.Text = t.Dim
	in.Cursor.Style = t.Primary.Bold(true)
	in.CharLimit = interviewInputCharLimit
	in.SetWidth(max(24, w/2))
	in.SetHeight(3)

	planningIn := textarea.New()
	planningIn.Prompt = ""
	planningIn.Placeholder = "Edit value..."
	planningIn.ShowLineNumbers = false
	planningIn.EndOfBufferCharacter = ' '
	planningIn.FocusedStyle.Base = lipgloss.NewStyle()
	planningIn.BlurredStyle.Base = lipgloss.NewStyle()
	planningIn.FocusedStyle.CursorLine = lipgloss.NewStyle()
	planningIn.BlurredStyle.CursorLine = lipgloss.NewStyle()
	planningIn.FocusedStyle.Placeholder = t.Dim
	planningIn.BlurredStyle.Placeholder = t.Dim
	planningIn.FocusedStyle.Text = t.Body
	planningIn.BlurredStyle.Text = t.Dim
	planningIn.Cursor.Style = t.Primary.Bold(true)
	planningIn.CharLimit = 1200
	planningIn.SetWidth(max(24, w/2))
	planningIn.SetHeight(6)

	vp := viewport.New(max(24, w/2), max(8, h/3))
	pv := viewport.New(max(20, w/3), max(8, h-6))

	prog := progress.New(progress.WithGradient(string(t.Colors.Primary), string(t.Colors.Secondary)), progress.WithoutPercentage())

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = t.StreamingDot

	demoAuto := isAutoInterviewDemo()
	demoScript := map[interview.SectionID][]string(nil)
	if demoAuto {
		demoScript = defaultDemoInterviewScript()
	}

	m := &InterviewModel{
		theme:               t,
		width:               w,
		height:              h,
		client:              client,
		detected:            detected,
		providerLabel:       providerLabel,
		engine:              interview.New(client, detected),
		mode:                modeStreaming,
		input:               in,
		history:             vp,
		preview:             pv,
		progress:            prog,
		spinner:             sp,
		planningInput:       planningIn,
		focus:               focusInput,
		offlineStarterAsked: map[interview.SectionID]bool{},
		pendingJump:         -1,
		coveredFields:       map[interview.SectionID]map[string]bool{},
		inputBodyRows:       3,
		demoAuto:            demoAuto,
		demoScript:          demoScript,
		demoSectionStep:     map[interview.SectionID]int{},
		demoUsedAnswers:     map[interview.SectionID]map[string]bool{},
	}
	m.cards = m.engine.SectionCards()
	m.fallbackSections = m.engine.Sections()
	if client != nil {
		m.extractor = interview.NewExtractor(client)
	} else {
		m.mode = modeWaiting
		m.currentQuestion = m.nextOfflineQuestion()
	}
	if bootstrapWarn != "" {
		m.chat = append(m.chat, chatEntry{question: false, text: "⚠ Startup note: " + bootstrapWarn})
	}
	if detected != nil {
		m.chat = append(m.chat, chatEntry{question: false, text: "Detected stack: " + detected.Summary()})
	}
	m.updateLayout(w, h)
	m.refreshViewport()
	m.refreshPreview()
	return m
}

func (m *InterviewModel) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spinner.Tick}
	if m.client != nil {
		cmds = append(cmds, m.startQuestionStream())
	}
	if m.demoAuto {
		cmds = append(cmds, m.demoAdvanceCmd(2*time.Second))
	}
	return tea.Batch(cmds...)
}

func (m *InterviewModel) Update(msg tea.Msg) (ScreenModel, tea.Cmd) {
	cmds := make([]tea.Cmd, 0, 4)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.updateLayout(msg.Width, msg.Height)
		m.refreshViewport()
		m.refreshPreview()
		return m, nil

	case completeDelayMsg:
		return m, transitionTo(ScreenDone)

	case aiStreamChunkMsg:
		m.streamingText.WriteString(msg.text)
		m.refreshViewport()
		return m, waitForStream(m.streamCh)

	case aiStreamDoneMsg:
		question, meta := parseQuestionAndMeta(m.streamingText.String())
		question = m.finalizeGeneratedQuestion(question)
		meta = m.normalizeQuestionMeta(meta, question)
		if msg.err != nil {
			errMsg := shortenAPIError(msg.err)
			m.chat = append(m.chat, chatEntry{question: false, text: "⚠ " + errMsg + " (continuing with offline questions)"})
			m.refreshPreview()
			m.mode = modeWaiting
			m.currentQuestion = m.offlineQuestionFallback()
			if m.currentQuestion == "" {
				m.currentQuestion = m.nextOfflineQuestion()
			}
			m.refreshViewport()
			return m, nil
		}

		if question == "" {
			question = m.offlineQuestionFallback()
		}
		if question == "" {
			m.mode = modeWaiting
			m.currentQuestion = m.nextOfflineQuestion()
			m.refreshViewport()
			return m, nil
		}

		m.currentQuestion = question
		m.currentMeta = meta
		m.mode = modeWaiting
		m.engine.RecordTurn("assistant", question)
		m.refreshViewport()
		return m, nil

	case extractionDoneMsg:
		extractionFailed := false
		if msg.err != nil {
			extractionFailed = true
			m.chat = append(m.chat, chatEntry{question: false, text: "⚠ Section extraction failed: " + shortenAPIError(msg.err)})
		} else {
			if msg.patch != nil {
				if err := m.engine.ApplyPatch(msg.patch); err != nil {
					extractionFailed = true
					m.chat = append(m.chat, chatEntry{question: false, text: "⚠ Failed applying spec patch: " + err.Error()})
				}
			}
			if !extractionFailed && msg.memory != nil {
				m.engine.State().Memory.UpdateFromExtraction(m.engine.State().Section, *msg.memory)
			}
		}

		if extractionFailed {
			if m.pendingJump >= 0 {
				m.chat = append(m.chat, chatEntry{question: false, text: "⚠ Jump canceled because extraction failed."})
				m.pendingJump = -1
			}
			if m.finishPending {
				m.chat = append(m.chat, chatEntry{question: false, text: "⚠ Finish canceled because extraction failed."})
				m.finishPending = false
			}
			m.currentMeta = nil
			if m.client != nil {
				m.mode = modeStreaming
				m.streamingText.Reset()
				m.refreshViewport()
				m.refreshPreview()
				return m, m.startQuestionStream()
			}

			m.mode = modeWaiting
			m.currentQuestion = m.nextOfflineQuestion()
			m.refreshViewport()
			m.refreshPreview()
			return m, nil
		}

		if m.pendingJump >= 0 {
			targetIdx := m.pendingJump
			m.pendingJump = -1
			if m.engine.SetSectionIndex(targetIdx) {
				m.sectionIdx = targetIdx
				m.questionIdx = 0
				m.currentMeta = nil
				m.currentQuestion = ""
				m.chat = append(m.chat, chatEntry{question: false, text: fmt.Sprintf("↳ Jumped to section %d: %s", targetIdx+1, m.cards[targetIdx].Title)})
				if m.client != nil {
					m.mode = modeStreaming
					m.streamingText.Reset()
					m.refreshViewport()
					m.refreshPreview()
					return m, m.startQuestionStream()
				}
				m.mode = modeWaiting
				m.currentQuestion = m.nextOfflineQuestion()
				m.refreshViewport()
				m.refreshPreview()
				return m, nil
			}
		}

		if m.finishPending {
			m.finishPending = false
			return m, m.completeInterview()
		}

		prevSection := m.engine.CurrentCard()
		m.engine.AdvanceSection()
		m.sectionIdx = m.engine.CurrentCardIndex()
		m.questionIdx = 0
		m.currentMeta = nil
		m.currentQuestion = ""

		if m.engine.IsComplete() {
			return m, m.completeInterview()
		}

		// Natural section transition - add a bridging message so the
		// topic change doesn't feel abrupt.
		nextCard := m.engine.CurrentCard()
		if nextCard != nil {
			transition := sectionTransitionText(prevSection, nextCard)
			m.chat = append(m.chat, chatEntry{question: false, text: transition})
		}

		if m.client != nil {
			m.mode = modeStreaming
			m.streamingText.Reset()
			m.refreshViewport()
			m.refreshPreview()
			return m, m.startQuestionStream()
		}

		m.mode = modeWaiting
		m.currentQuestion = m.nextOfflineQuestion()
		m.refreshViewport()
		m.refreshPreview()
		return m, nil

	case aiStreamClosedMsg:
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)

	case demoAdvanceMsg:
		if !m.demoAuto {
			return m, nil
		}
		if m.mode == modeComplete {
			return m, nil
		}
		if m.mode != modeWaiting || strings.TrimSpace(m.currentQuestion) == "" {
			return m, m.demoAdvanceCmd(900 * time.Millisecond)
		}
		if m.demoTypingPos < len(m.demoTypingRunes) {
			return m, m.demoTypeCmd(m.nextDemoTypeDelay())
		}
		if len(m.demoTypingRunes) > 0 && m.demoTypingPos >= len(m.demoTypingRunes) {
			return m, m.demoSubmitCmd(550 * time.Millisecond)
		}
		if strings.TrimSpace(m.input.Value()) != "" {
			return m, m.demoSubmitCmd(450 * time.Millisecond)
		}

		next := m.nextDemoAnswerForCurrentSection()
		m.input.SetValue("")
		m.demoTypingRunes = []rune(next)
		m.demoTypingPos = 0
		m.syncInputSizing(m.innerLeftW)
		m.refreshViewport()
		return m, m.demoTypeCmd(280*time.Millisecond + time.Duration(len(m.currentQuestion)%3)*35*time.Millisecond)

	case demoTypeMsg:
		if !m.demoAuto {
			return m, nil
		}
		if m.mode != modeWaiting {
			m.demoTypingRunes = nil
			m.demoTypingPos = 0
			return m, m.demoAdvanceCmd(900 * time.Millisecond)
		}
		if m.demoTypingPos >= len(m.demoTypingRunes) {
			return m, m.demoSubmitCmd(420 * time.Millisecond)
		}
		ch := m.demoTypingRunes[m.demoTypingPos]
		m.demoTypingPos++
		m.input.InsertRune(ch)
		m.syncInputSizing(m.innerLeftW)
		m.refreshViewport()
		return m, m.demoTypeCmd(m.nextDemoTypeDelay())

	case demoSubmitMsg:
		if !m.demoAuto {
			return m, nil
		}
		if m.mode != modeWaiting {
			return m, m.demoAdvanceCmd(900 * time.Millisecond)
		}
		answer := strings.TrimSpace(m.input.Value())
		if answer == "" {
			return m, m.demoAdvanceCmd(700 * time.Millisecond)
		}
		m.input.SetValue("")
		m.demoTypingRunes = nil
		m.demoTypingPos = 0
		cmd := m.handleSubmit(answer)
		return m, tea.Batch(cmd, m.demoAdvanceCmd(1300*time.Millisecond))

	case tea.MouseMsg:
		if m.planningCenter {
			return m, m.handlePlanningCenterMouse(msg)
		}
		if m.commandCenter {
			return m, m.handleCommandCenterMouse(msg)
		}
		return m, m.handleMouse(msg)

	case tea.KeyMsg:
		key := msg.String()
		if key != "esc" && m.quitArmed {
			m.quitArmed = false
		}
		if m.planningCenter {
			wasEditing := m.planningEditor
			cmd := m.handlePlanningCenterKey(msg)
			if wasEditing && m.shouldUpdatePlanningInput(msg) {
				var inputCmd tea.Cmd
				m.planningInput, inputCmd = m.planningInput.Update(msg)
				if inputCmd != nil {
					cmds = append(cmds, inputCmd)
				}
			}
			return m, tea.Batch(append(cmds, cmd)...)
		}
		if m.commandCenter {
			cmd := m.handleCommandCenterKey(msg)
			return m, cmd
		}
		if m.helpVisible {
			if key == "?" || key == "esc" || key == "ctrl+/" || key == "f1" {
				m.helpVisible = false
				m.refreshViewport()
				return m, nil
			}
			return m, nil
		}

		switch key {
		case "?", "ctrl+/", "f1":
			// Allow normal "?" typing when input is focused.
			if key == "?" && m.focus == focusInput {
				break
			}
			m.helpVisible = true
			return m, nil
		case "tab":
			m.cycleFocus(1)
			return m, nil
		case "shift+tab":
			m.cycleFocus(-1)
			return m, nil
		case "ctrl+k":
			m.commandCenter = true
			m.commandCursor = 0
			return m, nil
		case "ctrl+l":
			m.openPlanningCenter()
			return m, nil
		case "ctrl+s":
			return m, m.saveSnapshot()
		case "ctrl+o":
			return m, transitionTo(ScreenPreview)
		case "ctrl+p":
			m.togglePreviewMode(false)
			return m, nil
		case "pgup", "pageup":
			m.scrollFocused(-max(2, m.panelInnerH/2))
			return m, nil
		case "pgdown", "pagedown":
			m.scrollFocused(max(2, m.panelInnerH/2))
			return m, nil
		case "up", "k":
			if m.focus != focusInput {
				m.scrollFocused(-1)
				return m, nil
			}
		case "down", "j":
			if m.focus != focusInput {
				m.scrollFocused(1)
				return m, nil
			}
		case "esc":
			if m.quitArmed && time.Since(m.quitArmedAt) < 2*time.Second {
				return m, tea.Quit
			}
			m.quitArmed = true
			m.quitArmedAt = time.Now()
			m.chat = append(m.chat, chatEntry{question: false, text: "Press esc again within 2s to quit. Press ctrl+/ for shortcuts."})
			m.refreshViewport()
			return m, nil
		case "shift+enter":
			if m.focus == focusInput && m.mode == modeWaiting {
				m.input.InsertRune('\n')
				m.syncInputSizing(m.innerLeftW)
			}
			return m, nil
		case "enter", "ctrl+enter", "ctrl+j", "ctrl+m":
			if m.focus != focusInput || m.mode == modeStreaming || m.mode == modeExtracting {
				return m, nil
			}
			answer := strings.TrimSpace(m.input.Value())
			if answer == "" {
				return m, nil
			}
			m.input.SetValue("")
			return m, m.handleSubmit(answer)
		}
	}

	var cmd tea.Cmd
	if m.focus == focusInput {
		m.input, cmd = m.input.Update(msg)
		cmds = append(cmds, cmd)
	}
	m.history, cmd = m.history.Update(msg)
	cmds = append(cmds, cmd)
	m.preview, cmd = m.preview.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *InterviewModel) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	if m.planningCenter {
		return m.renderPlanningOverlay()
	}
	if m.commandCenter {
		return m.renderCommandCenterOverlay()
	}
	if m.helpVisible {
		return m.renderHelpOverlay()
	}
	m.updateHitZones()

	w := m.width

	// Outer chrome: header(1) + topSep(1) + bottomSep(1) + statusBar(1) = 4
	// Panel titled-top(1) = 1; panel border-bottom(1) + padding(1+1) = 3
	// Total outer = 4+1+3 = 8
	panelInnerH := m.panelInnerH
	hFrame := m.theme.Panel.GetHorizontalFrameSize()

	leftPanelWidth := m.leftPanelW
	rightPanelWidth := m.rightPanelW
	innerLeft := m.innerLeftW
	innerRight := m.innerRightW
	m.syncInputSizing(innerLeft)
	m.recomputeHistoryHeight()

	previewTitle := "◇ Live Preview"
	if m.rawPreview {
		previewTitle = "◇ Live Preview (Raw)"
	}
	var panels string
	if m.compactMode {
		interviewTop := renderTitledPanelTop("Interview", m.theme.Colors.Text, m.theme.Colors.Border, leftPanelWidth)
		interviewBody := m.theme.Panel.Copy().BorderTop(false).Width(leftPanelWidth - hFrame).Height(panelInnerH).Render(m.renderInterviewPane(innerLeft))
		previewTop := renderTitledPanelTop(previewTitle, m.theme.Colors.Text, m.theme.Colors.Muted, rightPanelWidth)
		previewBody := m.theme.PreviewPanel.Copy().BorderTop(false).Width(rightPanelWidth - hFrame).Height(panelInnerH).Render(m.renderPreviewPane(innerRight))
		panels = lipgloss.JoinVertical(lipgloss.Left, interviewTop+"\n"+interviewBody, m.theme.Separator.Render(strings.Repeat("─", w)), previewTop+"\n"+previewBody)
	} else {
		// Left panel with titled border
		leftTop := renderTitledPanelTop("Interview", m.theme.Colors.Text, m.theme.Colors.Border, leftPanelWidth)
		leftBody := m.theme.Panel.Copy().BorderTop(false).Width(leftPanelWidth - hFrame).Height(panelInnerH).Render(m.renderInterviewPane(innerLeft))
		left := leftTop + "\n" + leftBody

		// Right panel with titled border
		rightTop := renderTitledPanelTop(previewTitle, m.theme.Colors.Text, m.theme.Colors.Muted, rightPanelWidth)
		rightBody := m.theme.PreviewPanel.Copy().BorderTop(false).Width(rightPanelWidth - hFrame).Height(panelInnerH).Render(m.renderPreviewPane(innerRight))
		right := rightTop + "\n" + rightBody

		gap := lipgloss.NewStyle().Width(1).Render(" ")
		panels = lipgloss.JoinHorizontal(lipgloss.Top, left, gap, right)
	}

	// Header bar
	section := m.currentCard()
	totalSections := max(1, len(m.cards))
	sectionNumber := min(m.sectionIdx+1, totalSections)
	sectionTitle := "Interview"
	if section != nil {
		sectionTitle = section.Title
	}
	headerRight := fmt.Sprintf("Section %d/%d: %s · Focus: %s", sectionNumber, totalSections, sectionTitle, m.focusLabel())
	headerBar := renderAppHeaderBar(m.theme, w, headerRight)
	topSep := m.theme.Separator.Render(strings.Repeat("─", w))

	// Status bar
	bottomSep := m.theme.Separator.Render(strings.Repeat("─", w))
	statusRight := m.providerLabel
	if statusRight == "" {
		statusRight = "local"
	}
	helpPairs := [][2]string{
		{"tab", "focus"},
		{"ctrl+k", "actions"},
		{"ctrl+l", "planning"},
		{"ctrl+/", "shortcuts"},
		{"ctrl+s", "save"},
		{"ctrl+p", "preview"},
		{"esc", "quit"},
	}
	if m.focus != focusInput {
		helpPairs = append(helpPairs, [2]string{"↑↓", "scroll"})
	} else {
		helpPairs = append(helpPairs, [2]string{"enter", "submit"})
		if w >= 118 {
			helpPairs = append(helpPairs, [2]string{"shift+enter", "newline"})
		}
	}
	statusBar := renderAppStatusBar(m.theme, w, helpPairs, statusRight)

	return lipgloss.JoinVertical(lipgloss.Left,
		headerBar,
		topSep,
		panels,
		bottomSep,
		statusBar,
	)
}

func (m *InterviewModel) handleSubmit(answer string) tea.Cmd {
	if strings.HasPrefix(answer, "/") {
		return m.handleCommand(answer)
	}

	if m.mode == modeComplete {
		return transitionTo(ScreenDone)
	}

	question := strings.TrimSpace(m.currentQuestion)
	if question == "" {
		return nil
	}

	m.chat = append(m.chat,
		chatEntry{question: true, text: question},
		chatEntry{question: false, text: answer},
	)
	m.engine.RecordTurn("user", answer)

	if m.client == nil {
		if s, q := m.currentFallbackQuestion(); s != nil && q != nil {
			m.recordAnswer(s.ID, *q, answer)
		}
		m.advanceOfflineQuestion()
		m.refreshPreview()
		if m.engine.ShouldAdvance() {
			m.mode = modeExtracting
			m.refreshViewport()
			return m.startExtraction()
		}
		m.mode = modeWaiting
		m.currentQuestion = m.nextOfflineQuestion()
		m.refreshViewport()
		return nil
	}

	isSkip := interview.IsSkipAnswer(answer)
	assessment := m.applyAnswerAssessment(answer)
	m.engine.State().Signals.MissingFields = m.estimatedMissingForCurrentSection()

	// Auto-switch to brief mode when user gives 3+ consecutive short answers.
	// This respects their energy level without requiring them to type /brief.
	signals := m.engine.State().Signals
	if signals.ConsecutiveShortCount == 3 && signals.Depth != interview.DepthBrief {
		m.engine.SetDepth(interview.DepthBrief)
		m.chat = append(m.chat, chatEntry{question: false, text: "Switching to quick mode - I'll keep it brief."})
	}

	missingNow := m.estimatedMissingForCurrentSection()
	aiReady := m.currentMeta != nil && m.currentMeta.ReadyToAdvance

	// Skip answers on non-required fields or when all required fields are filled
	// should never trigger follow-ups — just move forward.
	if isSkip && len(missingNow) == 0 {
		assessment.NeedsFollowUp = false
		m.engine.State().Signals.NeedsFollowUp = false
	}

	shouldAdvance := false
	if aiReady && len(missingNow) == 0 {
		// Trust the AI's judgment when all required fields are filled.
		shouldAdvance = true
	} else if assessment.NeedsFollowUp && len(missingNow) > 0 {
		// Only block advancement for follow-ups when required fields are still missing.
		shouldAdvance = false
	} else if aiReady {
		shouldAdvance = true
	} else {
		shouldAdvance = m.engine.ShouldAdvance()
	}

	m.refreshPreview()
	if shouldAdvance {
		m.mode = modeExtracting
		m.refreshViewport()
		return m.startExtraction()
	}

	m.mode = modeStreaming
	m.streamingText.Reset()
	m.refreshViewport()
	return m.startQuestionStream()
}

func (m *InterviewModel) completeInterview() tea.Cmd {
	m.finishPending = false
	m.pendingJump = -1
	m.mode = modeComplete
	built := m.engine.BuildSpec()
	m.saveErr = built.Save(".spec")
	m.savedSpec = m.saveErr == nil
	m.refreshViewport()
	m.refreshPreview()
	return tea.Tick(1200*time.Millisecond, func(time.Time) tea.Msg {
		return completeDelayMsg{}
	})
}

func (m *InterviewModel) recordAnswer(sectionID interview.SectionID, q interview.Question, raw string) {
	a := interview.Answer{QuestionID: q.ID, SectionID: sectionID, Value: raw}
	if q.Type == interview.QuestionMulti {
		a.Values = splitValues(raw)
	}
	m.engine.RecordAnswer(a)
}

func (m *InterviewModel) handleCommand(raw string) tea.Cmd {
	cmd := strings.ToLower(strings.TrimSpace(raw))
	switch cmd {
	case "/next", "/skip":
		if m.mode == modeStreaming || m.mode == modeExtracting {
			m.chat = append(m.chat, chatEntry{question: false, text: "⚠ Cannot advance while AI is busy. Wait for the current step to finish."})
			m.refreshViewport()
			return nil
		}
		m.finishPending = false
		m.mode = modeExtracting
		m.refreshViewport()
		return m.startExtraction()
	case "/help":
		m.helpVisible = true
		return nil
	case "/save":
		return m.saveSnapshot()
	case "/planning":
		m.openPlanningCenter()
		return nil
	case "/preview":
		m.togglePreviewMode(true)
		return nil
	case "/intent":
		m.toggleIntentHints(true)
		return nil
	case "/brief":
		m.engine.SetDepth(interview.DepthBrief)
		m.chat = append(m.chat, chatEntry{question: false, text: "Depth set to brief."})
		m.refreshViewport()
		return nil
	case "/deep":
		m.engine.SetDepth(interview.DepthDeep)
		m.chat = append(m.chat, chatEntry{question: false, text: "Depth set to deep."})
		m.refreshViewport()
		return nil
	case "/done":
		if m.mode == modeStreaming || m.mode == modeExtracting {
			m.chat = append(m.chat, chatEntry{question: false, text: "⚠ Cannot finish while AI is busy. Wait for the current step to finish."})
			m.refreshViewport()
			return nil
		}
		m.finishPending = true
		m.mode = modeExtracting
		m.refreshViewport()
		return m.startExtraction()
	case "/actions":
		m.commandCenter = true
		m.commandCursor = 0
		return nil
	default:
		m.chat = append(m.chat, chatEntry{question: false, text: "Unknown command. Use /help, /actions, /planning, /save, /preview, /intent, /next, /skip, /brief, /deep, or /done."})
		m.refreshViewport()
		return nil
	}
}

func (m *InterviewModel) togglePreviewMode(announce bool) {
	m.rawPreview = !m.rawPreview
	if announce {
		modeLabel := "styled"
		if m.rawPreview {
			modeLabel = "raw"
		}
		m.chat = append(m.chat, chatEntry{question: false, text: "Preview mode: " + modeLabel})
		m.refreshViewport()
	}
	m.refreshPreview()
}

func (m *InterviewModel) toggleIntentHints(announce bool) {
	m.showIntentHints = !m.showIntentHints
	if !announce {
		return
	}
	state := "off"
	if m.showIntentHints {
		state = "on"
	}
	m.chat = append(m.chat, chatEntry{question: false, text: "AI intent hints: " + state})
	m.refreshViewport()
}

func (m *InterviewModel) handleCommandCenterKey(msg tea.KeyMsg) tea.Cmd {
	actions := interviewCommandActions
	key := msg.String()
	switch key {
	case "esc", "ctrl+k", "q":
		m.commandCenter = false
		return nil
	case "up", "k":
		m.moveCommandCursor(-1, len(actions))
		return nil
	case "down", "j":
		m.moveCommandCursor(1, len(actions))
		return nil
	case "enter", "ctrl+j", "ctrl+m":
		m.commandCenter = false
		return m.runCommandAction(m.commandCursor)
	}

	if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 {
		r := msg.Runes[0]
		if r >= '1' && r <= '9' {
			idx := int(r - '1')
			if idx >= 0 && idx < len(actions) {
				m.commandCenter = false
				return m.runCommandAction(idx)
			}
		}
	}
	return nil
}

func (m *InterviewModel) handleCommandCenterMouse(msg tea.MouseMsg) tea.Cmd {
	if msg.Action != tea.MouseActionPress {
		return nil
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		m.moveCommandCursor(-1, len(interviewCommandActions))
		return nil
	case tea.MouseButtonWheelDown:
		m.moveCommandCursor(1, len(interviewCommandActions))
		return nil
	case tea.MouseButtonLeft:
		for i, rect := range m.commandRows {
			if rect.contains(msg.X, msg.Y) {
				m.commandCursor = i
				m.commandCenter = false
				return m.runCommandAction(i)
			}
		}
		// Clicking outside closes the command center.
		if !m.commandRect.contains(msg.X, msg.Y) {
			m.commandCenter = false
		}
	}
	return nil
}

func (m *InterviewModel) moveCommandCursor(delta, total int) {
	if total <= 0 {
		m.commandCursor = 0
		return
	}
	m.commandCursor = (m.commandCursor + delta + total) % total
}

func (m *InterviewModel) runCommandAction(idx int) tea.Cmd {
	if idx < 0 || idx >= len(interviewCommandActions) {
		return nil
	}
	switch interviewCommandActions[idx].id {
	case "save":
		return m.saveSnapshot()
	case "planning":
		m.openPlanningCenter()
		return nil
	case "toggle_preview":
		m.togglePreviewMode(true)
		return nil
	case "toggle_intent":
		m.toggleIntentHints(true)
		return nil
	case "next":
		return m.handleCommand("/next")
	case "done":
		return m.handleCommand("/done")
	case "show_help":
		m.helpVisible = true
		return nil
	case "open_preview":
		return transitionTo(ScreenPreview)
	default:
		return nil
	}
}

func (m *InterviewModel) openPlanningCenter() {
	m.planningCenter = true
	m.planningCursor = 0
	m.planningEditor = false
	m.planningEditIdx = 0
	m.planningDraft = spec.PlanningProfile{}
	m.planningInput.SetValue("")
	m.planningInput.Blur()
}

func (m *InterviewModel) handlePlanningCenterKey(msg tea.KeyMsg) tea.Cmd {
	items := m.planningMenuItems()
	key := msg.String()
	if m.planningEditor {
		switch key {
		case "esc":
			m.cancelPlanningEdit()
			return nil
		case "ctrl+s":
			m.savePlanningEdit()
			return nil
		case "tab":
			m.shiftPlanningEditField(1)
			return nil
		case "shift+tab":
			m.shiftPlanningEditField(-1)
			return nil
		}
		return nil
	}
	switch key {
	case "esc", "ctrl+l", "q":
		m.planningCenter = false
		return nil
	case "up", "k":
		m.movePlanningCursor(-1, len(items))
		return nil
	case "down", "j":
		m.movePlanningCursor(1, len(items))
		return nil
	case "enter", "ctrl+j", "ctrl+m":
		m.planningCenter = false
		return m.runPlanningAction(m.planningCursor)
	case "e":
		m.startPlanningEdit()
		return nil
	}

	if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 {
		r := msg.Runes[0]
		if r >= '1' && r <= '9' {
			idx := int(r - '1')
			if idx >= 0 && idx < len(items) {
				m.planningCenter = false
				return m.runPlanningAction(idx)
			}
		}
	}
	return nil
}

func (m *InterviewModel) handlePlanningCenterMouse(msg tea.MouseMsg) tea.Cmd {
	if msg.Action != tea.MouseActionPress {
		return nil
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		m.movePlanningCursor(-1, len(m.planningMenuItems()))
		return nil
	case tea.MouseButtonWheelDown:
		m.movePlanningCursor(1, len(m.planningMenuItems()))
		return nil
	case tea.MouseButtonLeft:
		for i, rect := range m.planningRows {
			if rect.contains(msg.X, msg.Y) {
				m.planningCursor = i
				m.planningCenter = false
				return m.runPlanningAction(i)
			}
		}
		if !m.planningRect.contains(msg.X, msg.Y) {
			m.planningCenter = false
		}
	}
	return nil
}

func (m *InterviewModel) shouldUpdatePlanningInput(msg tea.KeyMsg) bool {
	if !m.planningEditor {
		return false
	}
	switch msg.String() {
	case "esc", "ctrl+s", "tab", "shift+tab":
		return false
	default:
		return true
	}
}

func (m *InterviewModel) movePlanningCursor(delta, total int) {
	if total <= 0 {
		m.planningCursor = 0
		return
	}
	m.planningCursor = (m.planningCursor + delta + total) % total
}

func (m *InterviewModel) runPlanningAction(idx int) tea.Cmd {
	items := m.planningMenuItems()
	if idx < 0 || idx >= len(items) {
		return nil
	}
	item := items[idx]
	switch {
	case item.create:
		m.activateOrCreatePlanningProfile(item.framework)
	case item.profileID != "":
		m.setActivePlanningProfile(item.profileID)
	}
	m.refreshPreview()
	m.refreshViewport()
	return nil
}

func (m *InterviewModel) currentCard() *interview.SectionCard {
	if m.sectionIdx < 0 || m.sectionIdx >= len(m.cards) {
		return nil
	}
	card := m.cards[m.sectionIdx]
	return &card
}

func (m *InterviewModel) currentFallbackSection() *interview.Section {
	if m.sectionIdx < 0 || m.sectionIdx >= len(m.fallbackSections) {
		return nil
	}
	return &m.fallbackSections[m.sectionIdx]
}

func (m *InterviewModel) currentFallbackQuestion() (*interview.Section, *interview.Question) {
	section := m.currentFallbackSection()
	if section == nil || m.questionIdx < 0 || m.questionIdx >= len(section.Questions) {
		return section, nil
	}
	return section, &section.Questions[m.questionIdx]
}

func (m *InterviewModel) nextOfflineQuestion() string {
	card := m.currentCard()
	if card == nil {
		return ""
	}

	if !m.offlineStarterAsked[card.ID] && strings.TrimSpace(card.StarterQ) != "" {
		m.offlineStarterAsked[card.ID] = true
		return card.StarterQ
	}

	_, q := m.currentFallbackQuestion()
	if q != nil {
		return q.Text
	}

	if len(card.Goals) > 0 {
		return "What else should we capture for this section?"
	}

	return ""
}

func (m *InterviewModel) advanceOfflineQuestion() {
	card := m.currentCard()
	if card == nil {
		return
	}

	if !m.offlineStarterAsked[card.ID] {
		m.offlineStarterAsked[card.ID] = true
		return
	}

	m.questionIdx++
}

func (m *InterviewModel) startExtraction() tea.Cmd {
	if m.client == nil || m.extractor == nil {
		if m.finishPending {
			m.finishPending = false
			return m.completeInterview()
		}
		m.engine.AdvanceSection()
		m.sectionIdx = m.engine.CurrentCardIndex()
		m.questionIdx = 0
		m.currentMeta = nil
		if m.engine.IsComplete() {
			return m.completeInterview()
		}
		m.mode = modeWaiting
		m.currentQuestion = m.nextOfflineQuestion()
		m.refreshViewport()
		m.refreshPreview()
		return nil
	}

	state := m.engine.State()
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		patch, memoryUpdate, err := m.extractor.ExtractSection(ctx, state)
		return extractionDoneMsg{patch: patch, memory: memoryUpdate, err: err}
	}
}

func (m *InterviewModel) updateLayout(w, h int) {
	// Reserve one terminal column globally to avoid autowrap artifacts when
	// drawing full-width boxed components.
	safeW := max(20, w-1)
	m.width = safeW
	m.height = h

	hFrame := m.theme.Panel.GetHorizontalFrameSize()
	m.compactMode = safeW < 132

	leftPanelWidth := max(52, int(float64(safeW)*0.6))
	rightPanelWidth := max(30, safeW-leftPanelWidth-1)
	panelInnerH := max(6, h-8)
	if m.compactMode {
		leftPanelWidth = safeW
		rightPanelWidth = safeW
		// Compact mode stacks interview + preview vertically.
		panelInnerH = max(6, (h-10)/2)
	}
	innerWidth := max(24, leftPanelWidth-hFrame)
	rightInnerWidth := max(20, rightPanelWidth-hFrame)

	m.leftPanelW = leftPanelWidth
	m.rightPanelW = rightPanelWidth
	m.innerLeftW = innerWidth
	m.innerRightW = rightInnerWidth

	m.setInputWidth(innerWidth)

	m.history.Width = innerWidth
	m.panelInnerH = panelInnerH
	m.history.Height = max(3, panelInnerH-10)

	m.preview.Width = rightInnerWidth
	m.preview.Height = max(8, panelInnerH-2)

	m.progress.Width = max(10, innerWidth-8)
	m.updateHitZones()
}

// refreshViewport rebuilds the entire viewport content: chat history followed
// by the current question, streaming indicator, or completion message.
func (m *InterviewModel) refreshViewport() {
	m.recomputeHistoryHeight()
	// Reserve width for prefixes: "▸ " = 2 cells, "  › " = 4 cells
	qWidth := max(12, m.history.Width-6) // questions: 2-char prefix + padding
	aWidth := max(12, m.history.Width-8) // answers:   4-char prefix + padding
	lines := make([]string, 0, len(m.chat)*2+4)

	// Render chat history
	for _, entry := range m.chat {
		if entry.question {
			// Wrap raw text first, THEN apply style — avoids ANSI width miscalculation.
			wrapped := lipgloss.NewStyle().Width(qWidth).Render(entry.text)
			styled := m.theme.ChatBubbleQ.Render(wrapped)
			styled = indentContinuation(styled, "  ")
			lines = append(lines, m.theme.Accent.Render("▸ ")+styled)
		} else {
			wrapped := lipgloss.NewStyle().Width(aWidth).Render(entry.text)
			styled := m.theme.ChatBubbleA.Render(wrapped)
			styled = indentContinuation(styled, "    ")
			lines = append(lines, m.theme.Dim.Render("  › ")+styled)
			lines = append(lines, "") // blank line between Q/A pairs
		}
	}

	// Append current question / streaming status / completion into viewport
	switch m.mode {
	case modeStreaming:
		if m.streamingText.Len() == 0 {
			lines = append(lines, m.spinner.View()+" "+m.theme.Primary.Render("Generating question..."))
		} else {
			raw := strings.TrimSpace(m.streamingText.String())
			wrapped := lipgloss.NewStyle().Width(qWidth).Render(raw)
			body := m.theme.Primary.Render(wrapped)
			body = indentContinuation(body, "  ")
			lines = append(lines, m.theme.StreamingDot.Render("● ")+body)
		}

	case modeComplete:
		if m.savedSpec {
			lines = append(lines, m.theme.Success.Render("✨ Spec saved to .spec"))
			lines = append(lines, m.theme.Dim.Render("Transitioning to next screen..."))
		} else {
			lines = append(lines, m.theme.Error.Render("Interview complete, but saving failed."))
			lines = append(lines, m.theme.Dim.Render(m.saveErrString()))
		}

	case modeExtracting:
		lines = append(lines, m.spinner.View()+" "+m.theme.Primary.Render("Extracting section updates..."))

	default:
		if m.currentQuestion != "" {
			wrapped := lipgloss.NewStyle().Width(qWidth).Render(m.currentQuestion)
			body := m.theme.Heading.Render(wrapped)
			body = indentContinuation(body, "  ")
			lines = append(lines, m.theme.Accent.Render("▸ ")+body)
			if m.showIntentHints {
				if hint := m.renderQuestionIntentLine(aWidth); hint != "" {
					lines = append(lines, hint)
				}
			}
		}
	}

	m.history.SetContent(strings.Join(lines, "\n"))
	m.history.GotoBottom()
}

func (m *InterviewModel) renderQuestionIntentLine(width int) string {
	parts := make([]string, 0, 4)

	target := ""
	if m.currentMeta != nil {
		target = strings.TrimSpace(m.currentMeta.TargetField)
	}
	if target != "" {
		parts = append(parts, "target "+target)
	}

	signals := m.engine.State().Signals
	if signals.NeedsFollowUp && strings.TrimSpace(signals.FollowUpReason) != "" {
		parts = append(parts, "follow-up "+clipIntent(signals.FollowUpReason, 72))
	}

	missing := m.estimatedMissingForCurrentSection()
	if len(missing) > 0 {
		preview := append([]string(nil), missing...)
		if len(preview) > 2 {
			preview = preview[:2]
		}
		suffix := ""
		if len(missing) > len(preview) {
			suffix = " +more"
		}
		parts = append(parts, "missing "+strings.Join(preview, ", ")+suffix)
	}

	if len(parts) == 0 {
		return ""
	}

	hint := "AI intent: " + strings.Join(parts, " · ")
	wrapped := lipgloss.NewStyle().Width(max(12, width)).Render(hint)
	styled := m.theme.Dim.Render(wrapped)
	styled = indentContinuation(styled, "    ")
	return m.theme.Dim.Render("  · ") + styled
}

func clipIntent(s string, maxLen int) string {
	clean := strings.TrimSpace(s)
	if maxLen <= 0 || len(clean) <= maxLen {
		return clean
	}
	if maxLen <= 3 {
		return clean[:maxLen]
	}
	return strings.TrimSpace(clean[:maxLen-3]) + "..."
}

// refreshPreview rebuilds the preview pane content from current spec state.
func (m *InterviewModel) refreshPreview() {
	content := m.previewYAML()
	if m.rawPreview {
		content = m.previewYAMLRaw()
	}
	wrapStyle := lipgloss.NewStyle().Width(max(20, m.preview.Width))
	m.preview.SetContent(wrapStyle.Render(content))
}

func (m *InterviewModel) renderInterviewPane(width int) string {
	section := m.currentCard()
	totalSections := max(1, len(m.cards))
	sectionNumber := min(m.sectionIdx+1, totalSections)
	sectionTitle := "Interview"
	sectionDesc := ""
	if section != nil {
		sectionTitle = section.Title
		sectionDesc = section.StopWhen
	}

	// Section header with § prefix
	head := m.theme.Secondary.Bold(true).Render(fmt.Sprintf("§ Section %d/%d: %s", sectionNumber, totalSections, sectionTitle))

	// Horizontal rule
	ruleWidth := width
	hRule := m.theme.Separator.Render(strings.Repeat("─", ruleWidth))

	// Progress bar with percentage
	pct := m.progressPercent()
	bar := m.progress.ViewAs(pct)
	pctText := m.theme.Dim.Render(fmt.Sprintf(" %d%%", int(pct*100)))
	progressLine := bar + pctText

	// Wrap description to width
	desc := lipgloss.NewStyle().Width(width).Render(m.theme.Dim.Render(sectionDesc))
	sectionRail := m.renderSectionRail(width)

	inputBlock := m.renderInputBlock(width)

	return lipgloss.JoinVertical(lipgloss.Left,
		head,
		hRule,
		progressLine,
		desc,
		sectionRail,
		"",
		m.history.View(),
		"",
		inputBlock,
	)
}

func (m *InterviewModel) renderSectionRail(width int) string {
	if len(m.cards) == 0 {
		return ""
	}
	items := make([]string, 0, len(m.cards))
	for i, card := range m.cards {
		label := fmt.Sprintf("%d. %s", i+1, card.Title)
		if i == m.sectionIdx {
			items = append(items, m.theme.Primary.Bold(true).Render("▸ "+label))
			continue
		}
		items = append(items, m.theme.Dim.Render("  "+label))
	}
	wrapped := lipgloss.NewStyle().Width(width).Render(strings.Join(items, "\n"))
	return wrapped
}

func (m *InterviewModel) renderInputBlock(width int) string {
	if m.mode == modeStreaming {
		return m.spinner.View() + " " + m.theme.Primary.Render("Thinking...")
	}
	if m.mode == modeExtracting {
		return m.spinner.View() + " " + m.theme.Primary.Render("Extracting updates...")
	}
	if m.mode == modeComplete {
		if m.savedSpec {
			return m.theme.Success.Render("✨ Spec saved to .spec")
		}
		return m.theme.Error.Render(m.saveErrString())
	}
	m.syncInputSizing(width)
	return m.renderInputEditor(width)
}

func (m *InterviewModel) recomputeHistoryHeight() {
	sectionDesc := ""
	if section := m.currentCard(); section != nil {
		sectionDesc = section.StopWhen
	}
	descLines := wrappedLineCount(sectionDesc, m.innerLeftW)
	railLines := len(m.cards)
	inputLines := m.inputBlockLineCount()

	// head(1) + hRule(1) + progress(1) + gap-before-history(1) + gap-before-input(1)
	overhead := 5 + descLines + railLines + inputLines
	m.history.Height = max(3, m.panelInnerH-overhead)
}

func (m *InterviewModel) inputBlockLineCount() int {
	switch m.mode {
	case modeStreaming, modeExtracting, modeComplete:
		return 1
	default:
		return m.inputBodyLines() + 2
	}
}

func (m *InterviewModel) setInputWidth(containerWidth int) {
	// Keep extra slack so the bordered input never renders flush against
	// terminal width, which can trigger hard-wrap artifacts in some terminals.
	usable := max(12, containerWidth-8)
	m.input.SetWidth(usable)
}

func (m *InterviewModel) syncInputSizing(containerWidth int) {
	m.setInputWidth(containerWidth)
	m.stepInputBodyRows()
}

func (m *InterviewModel) maxInputBodyHeight() int {
	desc := ""
	if section := m.currentCard(); section != nil {
		desc = section.StopWhen
	}
	descLines := wrappedLineCount(desc, m.innerLeftW)
	railLines := len(m.cards)
	const minHistory = 3

	// head(1) + hRule(1) + progress(1) + gap-before-history(1) + gap-before-input(1)
	baseOverhead := 5 + descLines + railLines
	const inputFrame = 2
	maxBody := m.panelInnerH - baseOverhead - minHistory - inputFrame
	if maxBody < 3 {
		return 3
	}
	return maxBody
}

func (m *InterviewModel) inputBodyLines() int {
	if m.mode != modeWaiting {
		return 1
	}
	if m.inputBodyRows < 3 {
		m.inputBodyRows = 3
	}
	return clamp(3, m.inputBodyRows, m.maxInputBodyHeight())
}

func (m *InterviewModel) desiredInputBodyLines() int {
	if m.mode != modeWaiting {
		return 1
	}
	width := max(8, m.input.Width())
	value := m.input.Value()
	neededLines := wrappedLineCountForInputValue(value, width)
	return clamp(3, neededLines, m.maxInputBodyHeight())
}

func (m *InterviewModel) stepInputBodyRows() {
	desired := m.desiredInputBodyLines()
	if m.mode != modeWaiting {
		m.inputBodyRows = desired
		return
	}
	if m.inputBodyRows <= 0 {
		m.inputBodyRows = 3
	}
	if m.inputBodyRows < desired {
		step := 1
		if desired-m.inputBodyRows > 2 {
			step = 2
		}
		m.inputBodyRows = min(desired, m.inputBodyRows+step)
		return
	}
	if m.inputBodyRows > desired {
		m.inputBodyRows = max(desired, m.inputBodyRows-1)
	}
}

func (m *InterviewModel) renderInputEditor(width int) string {
	maxRenderWidth := max(12, width-3)
	innerWidth := max(8, min(m.input.Width(), maxRenderWidth-5))
	m.input.SetWidth(innerWidth)
	targetLines := m.inputBodyLines()
	m.input.SetHeight(targetLines)
	content := m.input.View()

	border := m.theme.Colors.Primary
	if m.focus != focusInput {
		border = m.theme.Colors.Muted
	}

	box := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(0, 1).
		MaxWidth(max(12, width-2)).
		Render(content)
	return box
}

func (m *InterviewModel) renderPreviewPane(width int) string {
	return m.preview.View()
}

func (m *InterviewModel) focusLabel() string {
	switch m.focus {
	case focusHistory:
		return "History"
	case focusPreview:
		return "Preview"
	default:
		return "Input"
	}
}

func (m *InterviewModel) setFocus(f interviewFocus) {
	m.focus = f
	if m.focus == focusInput {
		_ = m.input.Focus()
	} else {
		m.input.Blur()
	}
}

func (m *InterviewModel) cycleFocus(delta int) {
	total := 3
	next := (int(m.focus) + delta) % total
	if next < 0 {
		next += total
	}
	m.setFocus(interviewFocus(next))
}

func (m *InterviewModel) scrollFocused(lines int) {
	target := &m.history
	if m.focus == focusPreview {
		target = &m.preview
	}
	if lines > 0 {
		for i := 0; i < lines; i++ {
			target.LineDown(1)
		}
		return
	}
	for i := 0; i < -lines; i++ {
		target.LineUp(1)
	}
}

func (m *InterviewModel) handleMouse(msg tea.MouseMsg) tea.Cmd {
	if m.helpVisible {
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			m.helpVisible = false
		}
		return nil
	}

	m.updateHitZones()

	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if m.previewRect.contains(msg.X, msg.Y) {
			m.setFocus(focusPreview)
			m.preview.LineUp(3)
		} else if m.interviewRect.contains(msg.X, msg.Y) {
			m.setFocus(focusHistory)
			m.history.LineUp(3)
		}
		return nil
	case tea.MouseButtonWheelDown:
		if m.previewRect.contains(msg.X, msg.Y) {
			m.setFocus(focusPreview)
			m.preview.LineDown(3)
		} else if m.interviewRect.contains(msg.X, msg.Y) {
			m.setFocus(focusHistory)
			m.history.LineDown(3)
		}
		return nil
	}

	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return nil
	}

	if m.previewRect.contains(msg.X, msg.Y) {
		m.setFocus(focusPreview)
		return nil
	}
	if !m.interviewRect.contains(msg.X, msg.Y) {
		return nil
	}

	if m.sectionRect.contains(msg.X, msg.Y) {
		idx := msg.Y - m.sectionRect.y
		return m.jumpToSection(idx)
	}

	if m.isInputZone(msg.Y) {
		m.setFocus(focusInput)
	} else {
		m.setFocus(focusHistory)
	}
	return nil
}

func (m *InterviewModel) isInputZone(y int) bool {
	inputTop := m.interviewRect.y + m.interviewRect.h - m.inputBlockLineCount() - 1
	return y >= inputTop
}

func (m *InterviewModel) jumpToSection(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.cards) || idx == m.sectionIdx {
		return nil
	}
	if m.mode == modeStreaming || m.mode == modeExtracting {
		m.chat = append(m.chat, chatEntry{question: false, text: "⚠ Section jump is disabled while AI is generating/extracting."})
		m.refreshViewport()
		return nil
	}

	if m.client != nil {
		m.pendingJump = idx
		m.finishPending = false
		m.mode = modeExtracting
		m.chat = append(m.chat, chatEntry{question: false, text: fmt.Sprintf("Saving current section before jumping to %d. %s", idx+1, m.cards[idx].Title)})
		m.refreshViewport()
		return m.startExtraction()
	}

	if !m.engine.SetSectionIndex(idx) {
		return nil
	}

	m.sectionIdx = idx
	m.questionIdx = 0
	m.currentMeta = nil
	m.currentQuestion = ""
	m.chat = append(m.chat, chatEntry{question: false, text: fmt.Sprintf("↳ Jumped to section %d: %s", idx+1, m.cards[idx].Title)})
	m.mode = modeWaiting
	m.currentQuestion = m.nextOfflineQuestion()
	m.refreshViewport()
	m.refreshPreview()
	return nil
}

func (m *InterviewModel) updateHitZones() {
	panelsY := 2
	panelH := m.panelInnerH + 1 // titled top + body

	if m.compactMode {
		m.interviewRect = mouseRect{x: 0, y: panelsY, w: m.width, h: panelH}
		m.previewRect = mouseRect{x: 0, y: panelsY + panelH + 1, w: m.width, h: panelH}
	} else {
		m.interviewRect = mouseRect{x: 0, y: panelsY, w: m.leftPanelW, h: panelH}
		m.previewRect = mouseRect{x: m.leftPanelW + 1, y: panelsY, w: m.rightPanelW, h: panelH}
	}

	desc := ""
	if card := m.currentCard(); card != nil {
		desc = card.StopWhen
	}
	descLines := wrappedLineCount(desc, m.innerLeftW)
	sectionY := m.interviewRect.y + 2 + 3 + descLines
	m.sectionRect = mouseRect{
		x: m.interviewRect.x + 3,
		y: sectionY,
		w: m.innerLeftW,
		h: len(m.cards),
	}
}

func wrappedLineCount(text string, width int) int {
	if width <= 0 {
		return 1
	}
	rendered := lipgloss.NewStyle().Width(width).Render(text)
	lines := strings.Count(rendered, "\n") + 1
	if lines < 1 {
		return 1
	}
	return lines
}

func wrappedLineCountForInputValue(value string, width int) int {
	if width <= 0 {
		return 1
	}
	if strings.TrimSpace(value) == "" {
		return 1
	}
	parts := strings.Split(value, "\n")
	total := 0
	for _, part := range parts {
		lineW := lipgloss.Width(part)
		if lineW <= 0 {
			total++
			continue
		}
		total += (lineW-1)/width + 1
	}
	if total < 1 {
		return 1
	}
	return total
}

func (m *InterviewModel) saveSnapshot() tea.Cmd {
	if m.mode == modeExtracting {
		m.chat = append(m.chat, chatEntry{question: false, text: "⚠ Save skipped: extraction in progress."})
		m.refreshViewport()
		return nil
	}
	built := m.engine.BuildSpec()
	if err := built.Save(".spec"); err != nil {
		m.chat = append(m.chat, chatEntry{question: false, text: "⚠ Save failed: " + err.Error()})
		m.refreshViewport()
		return nil
	}
	m.lastSavedAt = time.Now()
	m.chat = append(m.chat, chatEntry{question: false, text: "✓ Snapshot saved to .spec"})
	m.refreshViewport()
	m.refreshPreview()
	return nil
}

func (m *InterviewModel) renderCommandCenterOverlay() string {
	headerBar := renderAppHeaderBar(m.theme, m.width, "Command Center")
	topSep := m.theme.Separator.Render(strings.Repeat("─", m.width))

	rows := make([]string, 0, len(interviewCommandActions))
	for i, action := range interviewCommandActions {
		label := fmt.Sprintf("%d. %s", i+1, action.title)
		shortcut := m.theme.Dim.Render(" [" + action.shortcut + "]")
		desc := m.theme.Dim.Render(" — " + action.description)
		row := m.theme.Body.Render(label) + shortcut + desc
		if i == m.commandCursor {
			row = lipgloss.NewStyle().
				Foreground(m.theme.Colors.Primary).
				Background(m.theme.Colors.Surface).
				Bold(true).
				Render(label) + shortcut + desc
		}
		rows = append(rows, row)
	}

	body := lipgloss.JoinVertical(lipgloss.Left,
		m.theme.Heading.Render("Choose an action"),
		m.theme.Dim.Render(fmt.Sprintf("Use 1-%d, arrows+enter, or mouse click.", len(interviewCommandActions))),
		"",
		strings.Join(rows, "\n"),
	)
	panelWidth := clamp(66, int(0.76*float64(m.width)), min(112, m.width-2))
	panelTop := renderTitledPanelTop("◇ Power Actions", m.theme.Colors.Primary, m.theme.Colors.Primary, panelWidth)
	panelBody := m.theme.Panel.Copy().
		BorderTop(false).
		BorderForeground(m.theme.Colors.Primary).
		Width(panelWidth - m.theme.Panel.GetHorizontalFrameSize()).
		Render(body)
	panel := lipgloss.JoinVertical(lipgloss.Left, panelTop, panelBody)
	m.updateCommandCenterHitZones(panelWidth, panel, len(interviewCommandActions))

	rangeLabel := fmt.Sprintf("1-%d", len(interviewCommandActions))
	statusBar := renderAppStatusBar(m.theme, m.width, [][2]string{
		{rangeLabel, "run"},
		{"↑↓", "move"},
		{"enter", "execute"},
		{"esc", "close"},
	}, m.providerLabel)

	centered := lipgloss.Place(m.width, m.height-2, lipgloss.Center, lipgloss.Center, panel)
	return lipgloss.JoinVertical(lipgloss.Left, headerBar, topSep, centered, statusBar)
}

func (m *InterviewModel) updateCommandCenterHitZones(panelWidth int, panel string, rowCount int) {
	panelH := lipgloss.Height(panel)
	panelX := max(0, (m.width-panelWidth)/2)
	panelY := 2 + max(0, (m.height-2-panelH)/2)
	m.commandRect = mouseRect{x: panelX, y: panelY, w: panelWidth, h: panelH}

	rowStartY := panelY + 5 // panel top + body padding + title/subtitle + blank line
	m.commandRows = make([]mouseRect, 0, rowCount)
	for i := 0; i < rowCount; i++ {
		m.commandRows = append(m.commandRows, mouseRect{x: panelX + 1, y: rowStartY + i, w: panelWidth - 2, h: 1})
	}
}

func (m *InterviewModel) renderPlanningOverlay() string {
	headerBar := renderAppHeaderBar(m.theme, m.width, "Planning Profiles")
	topSep := m.theme.Separator.Render(strings.Repeat("─", m.width))

	items := m.planningMenuItems()
	selected := m.selectedPlanningMenuItem(items)
	rows := make([]string, 0, len(items))
	for i, item := range items {
		label := fmt.Sprintf("%d. %s", i+1, item.title)
		desc := m.theme.Dim.Render(" — " + item.description)
		row := m.theme.Body.Render(label) + desc
		if i == m.planningCursor {
			row = lipgloss.NewStyle().
				Foreground(m.theme.Colors.Primary).
				Background(m.theme.Colors.Surface).
				Bold(true).
				Render(label) + desc
		}
		rows = append(rows, row)
	}

	listWidth := max(28, int(float64(m.width)*0.28))
	detailWidth := max(34, min(72, m.width-listWidth-12))
	left := lipgloss.JoinVertical(lipgloss.Left,
		m.theme.Heading.Render("Profiles"),
		m.theme.Dim.Render("Switch active profiles or create a new framework variant."),
		"",
		lipgloss.NewStyle().Width(listWidth).Render(strings.Join(rows, "\n")),
	)
	right := m.renderPlanningDetailPane(selected, detailWidth)
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, lipgloss.NewStyle().Width(3).Render(" "), right)
	panelWidth := clamp(72, int(0.8*float64(m.width)), min(118, m.width-2))
	panelTop := renderTitledPanelTop("◇ Planning", m.theme.Colors.Primary, m.theme.Colors.Primary, panelWidth)
	panelBody := m.theme.Panel.Copy().
		BorderTop(false).
		BorderForeground(m.theme.Colors.Primary).
		Width(panelWidth - m.theme.Panel.GetHorizontalFrameSize()).
		Render(body)
	panel := lipgloss.JoinVertical(lipgloss.Left, panelTop, panelBody)
	m.updatePlanningHitZones(panelWidth, panel, len(items))

	rangeLabel := fmt.Sprintf("1-%d", len(items))
	help := [][2]string{{rangeLabel, "select"}, {"↑↓", "move"}}
	if m.planningEditor {
		help = append(help, [2]string{"tab", "field"}, [2]string{"ctrl+s", "save"}, [2]string{"esc", "cancel"})
	} else {
		help = append(help, [2]string{"enter", "apply"}, [2]string{"e", "edit"}, [2]string{"esc", "close"})
	}
	statusBar := renderAppStatusBar(m.theme, m.width, help, m.providerLabel)

	centered := lipgloss.Place(m.width, m.height-2, lipgloss.Center, lipgloss.Center, panel)
	return lipgloss.JoinVertical(lipgloss.Left, headerBar, topSep, centered, statusBar)
}

func (m *InterviewModel) updatePlanningHitZones(panelWidth int, panel string, rowCount int) {
	panelH := lipgloss.Height(panel)
	panelX := max(0, (m.width-panelWidth)/2)
	panelY := 2 + max(0, (m.height-2-panelH)/2)
	m.planningRect = mouseRect{x: panelX, y: panelY, w: panelWidth, h: panelH}

	rowStartY := panelY + 5
	m.planningRows = make([]mouseRect, 0, rowCount)
	for i := 0; i < rowCount; i++ {
		m.planningRows = append(m.planningRows, mouseRect{x: panelX + 1, y: rowStartY + i, w: panelWidth - 2, h: 1})
	}
}

func (m *InterviewModel) selectedPlanningMenuItem(items []planningMenuItem) *planningMenuItem {
	if len(items) == 0 || m.planningCursor < 0 || m.planningCursor >= len(items) {
		return nil
	}
	item := items[m.planningCursor]
	return &item
}

func (m *InterviewModel) renderPlanningDetailPane(item *planningMenuItem, width int) string {
	if item == nil {
		return m.theme.Dim.Render("No planning item selected.")
	}

	lines := []string{
		m.theme.Heading.Render("Details"),
	}
	if item.create {
		lines = append(lines,
			m.theme.Body.Render("Framework: "+item.framework),
			m.theme.Dim.Render(item.description),
			"",
		)
	} else {
		profile := m.profileByID(item.profileID)
		if profile != nil {
			lines = append(lines, m.renderPlanningProfileSummary(*profile, width)...)
		}
	}

	if m.planningEditor {
		lines = append(lines, "")
		lines = append(lines, m.renderPlanningEditor(width)...)
	} else {
		lines = append(lines, m.theme.Dim.Render("Press enter to activate/create. Press e to edit the selected profile."))
	}

	return lipgloss.NewStyle().Width(width).Render(strings.Join(lines, "\n"))
}

func (m *InterviewModel) renderPlanningProfileSummary(profile spec.PlanningProfile, width int) []string {
	lines := []string{
		m.theme.Body.Render("Framework: " + profile.Framework),
		m.theme.Body.Render("Label: " + safePreviewValue(profile.Label)),
		m.theme.Body.Render("Summary: " + safePreviewValue(profile.Summary)),
		m.theme.Body.Render("Goals: " + safePreviewValue(strings.Join(profile.Goals, ", "))),
		m.theme.Body.Render("Constraints: " + safePreviewValue(strings.Join(profile.Constraints, ", "))),
		m.theme.Body.Render("Deliverables: " + safePreviewValue(strings.Join(profile.Deliverables, ", "))),
		"",
	}
	return wrapPreviewLines(lines, width)
}

func wrapPreviewLines(lines []string, width int) []string {
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			out = append(out, "")
			continue
		}
		out = append(out, lipgloss.NewStyle().Width(width).Render(line))
	}
	return out
}

func safePreviewValue(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "—"
	}
	return v
}

func (m *InterviewModel) renderPlanningEditor(width int) []string {
	field := planningEditorFields[m.planningEditIdx]
	m.planningInput.SetWidth(max(20, width-4))
	m.planningInput.SetHeight(6)

	headers := make([]string, 0, len(planningEditorFields))
	for i, f := range planningEditorFields {
		label := f.label
		if i == m.planningEditIdx {
			label = m.theme.Primary.Bold(true).Render("[" + label + "]")
		} else {
			label = m.theme.Dim.Render(label)
		}
		headers = append(headers, label)
	}

	content := []string{
		m.theme.Heading.Render("Editor"),
		m.theme.Dim.Render("Tab between fields. Each list item is one line."),
		strings.Join(headers, "  "),
		m.theme.Body.Render(field.label + ": " + field.description),
		m.renderPlanningInputBox(width),
	}
	return content
}

func (m *InterviewModel) renderPlanningInputBox(width int) string {
	box := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.Colors.Primary).
		Padding(0, 1).
		MaxWidth(max(20, width)).
		Render(m.planningInput.View())
	return box
}

func (m *InterviewModel) renderHelpOverlay() string {
	headerBar := renderAppHeaderBar(m.theme, m.width, "Shortcuts")
	topSep := m.theme.Separator.Render(strings.Repeat("─", m.width))

	rows := []string{
		m.theme.Heading.Render("Navigation"),
		m.theme.Body.Render("  tab / shift+tab  switch focus (input/history/preview)"),
		m.theme.Body.Render("  ↑ ↓ / j k        scroll focused pane"),
		m.theme.Body.Render("  pgup / pgdown    fast scroll focused pane"),
		m.theme.Body.Render("  mouse click      focus pane / jump section"),
		m.theme.Body.Render("  mouse wheel      scroll hovered pane"),
		"",
		m.theme.Heading.Render("Interview"),
		m.theme.Body.Render("  enter            submit answer (input focus)"),
		m.theme.Body.Render("  shift+enter      insert newline"),
		m.theme.Body.Render("  ctrl+enter       submit answer"),
		m.theme.Body.Render("  /intent          toggle advanced AI intent hints"),
		m.theme.Body.Render("  /planning        open planning profile picker"),
		m.theme.Body.Render("  /next, /skip     advance section"),
		m.theme.Body.Render("  /brief, /deep    set interview depth"),
		m.theme.Body.Render("  /done            finish and write .spec"),
		"",
		m.theme.Heading.Render("Power"),
		m.theme.Body.Render("  ctrl+k           open command center"),
		m.theme.Body.Render("  ctrl+l           open planning profile picker"),
		m.theme.Body.Render("  ctrl+s           save snapshot to .spec"),
		m.theme.Body.Render("  ctrl+p           toggle preview mode (styled/raw)"),
		m.theme.Body.Render("  ctrl+o           open full preview screen"),
		m.theme.Body.Render("  ctrl+/ or f1     open/close shortcuts"),
		m.theme.Body.Render("  esc              press twice quickly to quit"),
		m.theme.Body.Render("  ?                close this help"),
	}
	body := lipgloss.JoinVertical(lipgloss.Left, rows...)
	panelWidth := clamp(64, int(0.78*float64(m.width)), min(110, m.width-2))
	panelTop := renderTitledPanelTop("◇ Command Center", m.theme.Colors.Primary, m.theme.Colors.Primary, panelWidth)
	panelBody := m.theme.Panel.Copy().
		BorderTop(false).
		BorderForeground(m.theme.Colors.Primary).
		Width(panelWidth - m.theme.Panel.GetHorizontalFrameSize()).
		Render(body)
	panel := lipgloss.JoinVertical(lipgloss.Left, panelTop, panelBody)

	statusBar := renderAppStatusBar(m.theme, m.width, [][2]string{
		{"ctrl+/", "close"},
		{"ctrl+k", "actions"},
		{"ctrl+l", "planning"},
		{"tab", "cycle focus"},
		{"ctrl+s", "save snapshot"},
	}, m.providerLabel)
	centered := lipgloss.Place(m.width, m.height-2, lipgloss.Center, lipgloss.Center, panel)
	return lipgloss.JoinVertical(lipgloss.Left, headerBar, topSep, centered, statusBar)
}

func (m *InterviewModel) planningMenuItems() []planningMenuItem {
	items := make([]planningMenuItem, 0, 6)
	current := m.engine.BuildSpec()
	activeID := ""
	if current.Planning != nil {
		activeID = current.Planning.ActiveProfile
		for _, profile := range current.Planning.Profiles {
			title := profile.ID
			if profile.ID == activeID {
				title = title + " [active]"
			}
			descParts := make([]string, 0, 3)
			if strings.TrimSpace(profile.Label) != "" {
				descParts = append(descParts, profile.Label)
			}
			if strings.TrimSpace(profile.Summary) != "" {
				descParts = append(descParts, clipIntent(profile.Summary, 72))
			}
			if len(profile.Deliverables) > 0 {
				descParts = append(descParts, "deliverables: "+strings.Join(profile.Deliverables, ", "))
			}
			items = append(items, planningMenuItem{
				id:          "profile:" + profile.ID,
				title:       title,
				description: strings.Join(descParts, " · "),
				profileID:   profile.ID,
				framework:   profile.Framework,
			})
		}
	}

	for _, framework := range planning.UIFrameworks() {
		if hasPlanningProfile(current, framework.ID) {
			continue
		}
		items = append(items, planningMenuItem{
			id:          "create:" + framework.ID,
			title:       "Create " + framework.Label,
			description: framework.Summary,
			framework:   framework.ID,
			create:      true,
		})
	}

	if len(items) == 0 {
		items = append(items, planningMenuItem{
			id:          "create:specit",
			title:       "Create " + planning.Label("specit"),
			description: planning.Summary("specit"),
			framework:   "specit",
			create:      true,
		})
	}

	return items
}

func (m *InterviewModel) profileByID(id string) *spec.PlanningProfile {
	current := m.engine.BuildSpec()
	if current.Planning == nil {
		return nil
	}
	for i := range current.Planning.Profiles {
		profile := &current.Planning.Profiles[i]
		if profile.ID == id {
			return profile
		}
	}
	return nil
}

func (m *InterviewModel) startPlanningEdit() {
	items := m.planningMenuItems()
	item := m.selectedPlanningMenuItem(items)
	if item == nil {
		return
	}

	var draft spec.PlanningProfile
	if item.create {
		draft = ensurePlanningProfile(m.engine.BuildSpec(), item.framework)
	} else if profile := m.profileByID(item.profileID); profile != nil {
		draft = *profile
	} else {
		return
	}

	m.planningDraft = draft
	m.planningEditor = true
	m.planningEditIdx = 0
	m.syncPlanningInputFromDraft()
	_ = m.planningInput.Focus()
}

func (m *InterviewModel) cancelPlanningEdit() {
	m.planningEditor = false
	m.planningDraft = spec.PlanningProfile{}
	m.planningEditIdx = 0
	m.planningInput.SetValue("")
	m.planningInput.Blur()
}

func (m *InterviewModel) shiftPlanningEditField(delta int) {
	if !m.planningEditor {
		return
	}
	m.storePlanningInputIntoDraft()
	total := len(planningEditorFields)
	m.planningEditIdx = (m.planningEditIdx + delta + total) % total
	m.syncPlanningInputFromDraft()
}

func (m *InterviewModel) syncPlanningInputFromDraft() {
	value := m.planningFieldValue(m.planningDraft, planningEditorFields[m.planningEditIdx].key)
	m.planningInput.SetValue(value)
	m.planningInput.CursorEnd()
}

func (m *InterviewModel) storePlanningInputIntoDraft() {
	value := strings.TrimSpace(m.planningInput.Value())
	switch planningEditorFields[m.planningEditIdx].key {
	case "summary":
		m.planningDraft.Summary = value
	case "goals":
		m.planningDraft.Goals = splitLines(value)
	case "constraints":
		m.planningDraft.Constraints = splitLines(value)
	case "deliverables":
		m.planningDraft.Deliverables = splitLines(value)
	}
}

func (m *InterviewModel) planningFieldValue(profile spec.PlanningProfile, key string) string {
	switch key {
	case "summary":
		return profile.Summary
	case "goals":
		return strings.Join(profile.Goals, "\n")
	case "constraints":
		return strings.Join(profile.Constraints, "\n")
	case "deliverables":
		return strings.Join(profile.Deliverables, "\n")
	default:
		return ""
	}
}

func (m *InterviewModel) savePlanningEdit() {
	if !m.planningEditor {
		return
	}
	m.storePlanningInputIntoDraft()
	current := m.engine.BuildSpec()
	if current.Planning == nil {
		current.Planning = &spec.Planning{}
	}
	if strings.TrimSpace(m.planningDraft.ID) == "" {
		m.planningDraft.ID = planningProfileID(m.planningDraft.Framework)
	}
	if strings.TrimSpace(m.planningDraft.Label) == "" {
		m.planningDraft.Label = planningProfileLabel(m.planningDraft.Framework)
	}
	if len(m.planningDraft.Deliverables) == 0 {
		m.planningDraft.Deliverables = defaultDeliverablesForFramework(m.planningDraft.Framework)
	}
	replaceOrAppendPlanningProfile(&current.Planning.Profiles, m.planningDraft)
	current.Planning.ActiveProfile = m.planningDraft.ID
	m.chat = append(m.chat, chatEntry{question: false, text: "✓ Planning profile updated: " + m.planningDraft.ID})
	m.refreshPreview()
	m.refreshViewport()
	m.cancelPlanningEdit()
}

func (m *InterviewModel) setActivePlanningProfile(profileID string) {
	current := m.engine.BuildSpec()
	if current.Planning == nil {
		return
	}
	for _, profile := range current.Planning.Profiles {
		if profile.ID != profileID {
			continue
		}
		current.Planning.ActiveProfile = profileID
		m.chat = append(m.chat, chatEntry{question: false, text: "✓ Active planning profile set to " + profileID})
		return
	}
}

func (m *InterviewModel) activateOrCreatePlanningProfile(framework string) {
	current := m.engine.BuildSpec()
	if current.Planning == nil {
		current.Planning = &spec.Planning{}
	}
	profile := ensurePlanningProfile(current, framework)
	replaceOrAppendPlanningProfile(&current.Planning.Profiles, profile)
	current.Planning.ActiveProfile = profile.ID
	m.chat = append(m.chat, chatEntry{question: false, text: "✓ Planning profile ready: " + profile.ID + " (" + profile.Framework + ")"})
}

func hasPlanningProfile(s *spec.Spec, framework string) bool {
	if s == nil || s.Planning == nil {
		return false
	}
	for _, profile := range s.Planning.Profiles {
		if profile.ID == framework || profile.Framework == framework {
			return true
		}
	}
	return false
}

func ensurePlanningProfile(s *spec.Spec, framework string) spec.PlanningProfile {
	if s != nil && s.Planning != nil {
		for _, profile := range s.Planning.Profiles {
			if profile.ID == framework || profile.Framework == framework {
				return profile
			}
		}
		if active := s.ActivePlanningProfile(); active != nil {
			cloned := *active
			cloned.ID = planningProfileID(framework)
			cloned.Framework = framework
			if strings.TrimSpace(cloned.Label) == "" || cloned.Label == planningProfileLabel(active.Framework) {
				cloned.Label = planningProfileLabel(framework)
			}
			if strings.TrimSpace(cloned.Summary) == "" {
				cloned.Summary = defaultPlanningSummary(framework)
			}
			if len(cloned.Deliverables) == 0 {
				cloned.Deliverables = defaultDeliverablesForFramework(framework)
			}
			return cloned
		}
	}

	profile := spec.PlanningProfile{
		ID:           planningProfileID(framework),
		Framework:    framework,
		Label:        planningProfileLabel(framework),
		Summary:      defaultPlanningSummary(framework),
		Deliverables: defaultDeliverablesForFramework(framework),
	}
	if s != nil {
		profile.Goals = append(profile.Goals, s.Project.Goals...)
		if s.Constraints != nil {
			profile.Constraints = append(profile.Constraints, s.Constraints.Always...)
		}
	}
	return profile
}

func replaceOrAppendPlanningProfile(profiles *[]spec.PlanningProfile, profile spec.PlanningProfile) {
	if profiles == nil {
		return
	}
	for i := range *profiles {
		existing := (*profiles)[i]
		if existing.ID == profile.ID || existing.Framework == profile.Framework {
			(*profiles)[i] = profile
			return
		}
	}
	*profiles = append(*profiles, profile)
}

func planningProfileID(framework string) string {
	return planning.Normalize(framework)
}

func planningProfileLabel(framework string) string {
	return planning.Label(framework)
}

func defaultPlanningSummary(framework string) string {
	return planning.Summary(framework)
}

func defaultDeliverablesForFramework(framework string) []string {
	return planning.DefaultDeliverables(framework)
}

func sanitizePlanningID(raw string) string {
	return planning.Normalize(raw)
}

func (m *InterviewModel) previewYAML() string {
	b, err := m.engine.BuildSpec().Marshal()
	if err != nil {
		return m.theme.Error.Render("Failed to build preview: " + err.Error())
	}

	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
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
		styled := m.theme.Secondary.Render(key) + m.theme.Body.Render(val)
		out = append(out, styled)
	}

	return strings.Join(out, "\n")
}

func (m *InterviewModel) previewYAMLRaw() string {
	b, err := m.engine.BuildSpec().Marshal()
	if err != nil {
		return "Failed to build preview: " + err.Error()
	}
	return strings.TrimRight(string(b), "\n")
}

func (m *InterviewModel) progressPercent() float64 {
	if len(m.cards) == 0 {
		return 1
	}
	if m.mode == modeComplete {
		return 1
	}
	return clamp01(float64(m.sectionIdx) / float64(len(m.cards)))
}

func (m *InterviewModel) startQuestionStream() tea.Cmd {
	if m.client == nil {
		return nil
	}
	m.engine.State().Signals.MissingFields = m.estimatedMissingForCurrentSection()
	bundle := m.engine.BuildContext()
	return m.startStream(bundle.SystemPrompt, bundle.UserMessage)
}

func (m *InterviewModel) startStream(systemPrompt, userPrompt string) tea.Cmd {
	ch := make(chan tea.Msg)
	m.streamCh = ch

	req := ai.Request{
		Model: m.client.Model(),
		Messages: []ai.Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Stream: true,
	}

	go func() {
		defer close(ch)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		stream, err := m.client.ChatStream(ctx, req)
		if err != nil {
			ch <- aiStreamDoneMsg{err: err}
			return
		}
		defer stream.Close()

		for stream.Next() {
			chunk, currentErr := stream.Current()
			if currentErr != nil {
				ch <- aiStreamDoneMsg{err: currentErr}
				return
			}
			if chunk.Text != "" {
				ch <- aiStreamChunkMsg{text: chunk.Text}
			}
			if chunk.Done {
				break
			}
		}

		if err := stream.Err(); err != nil {
			ch <- aiStreamDoneMsg{err: err}
			return
		}

		ch <- aiStreamDoneMsg{}
	}()

	return waitForStream(ch)
}

func waitForStream(ch <-chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return aiStreamClosedMsg{}
		}
		return msg
	}
}

func (m *InterviewModel) offlineQuestionFallback() string {
	return cleanQuestion(interview.GenerateFallbackQuestion(m.currentCard(), m.engine.State()))
}

func (m *InterviewModel) finalizeGeneratedQuestion(raw string) string {
	q := cleanQuestion(raw)
	recent := interview.RecentAssistantQuestions(m.engine.State().Transcript, m.engine.State().Section, 4)
	if interview.IsWeakQuestion(q, recent) {
		fallback := m.offlineQuestionFallback()
		if fallback != "" {
			return fallback
		}
	}
	return q
}

func (m *InterviewModel) normalizeQuestionMeta(meta *questionMeta, question string) *questionMeta {
	card := m.currentCard()
	if card == nil {
		return meta
	}

	section := string(card.ID)
	defaultMissing := m.estimatedMissingForCurrentSection()
	requiredSet := map[string]struct{}{}
	for _, field := range card.RequiredFields {
		requiredSet[field] = struct{}{}
	}

	out := &questionMeta{
		Section: section,
		Missing: append([]string(nil), defaultMissing...),
	}
	if meta != nil {
		out.ReadyToAdvance = meta.ReadyToAdvance
		out.TargetField = strings.TrimSpace(meta.TargetField)
		if len(meta.Missing) > 0 {
			filtered := make([]string, 0, len(meta.Missing))
			for _, field := range meta.Missing {
				field = strings.TrimSpace(field)
				if field == "" {
					continue
				}
				if len(requiredSet) > 0 {
					if _, ok := requiredSet[field]; !ok {
						continue
					}
				}
				filtered = append(filtered, field)
			}
			if len(filtered) > 0 {
				out.Missing = filtered
			}
		}
	}

	out.TargetField = m.inferTargetField(out.TargetField, question, out.Missing, card.RequiredFields)
	if len(out.Missing) > 0 && out.TargetField != "" {
		trimmed := make([]string, 0, len(out.Missing))
		for _, field := range out.Missing {
			if field == out.TargetField {
				continue
			}
			trimmed = append(trimmed, field)
		}
		out.Missing = trimmed
	}
	if len(out.Missing) > 0 {
		out.ReadyToAdvance = false
	}
	return out
}

func (m *InterviewModel) inferTargetField(candidate, question string, missing, required []string) string {
	if len(required) == 0 {
		return ""
	}
	requiredSet := map[string]struct{}{}
	for _, field := range required {
		requiredSet[field] = struct{}{}
	}
	candidate = strings.TrimSpace(candidate)
	if candidate != "" {
		if _, ok := requiredSet[candidate]; ok {
			return candidate
		}
	}
	if len(missing) == 1 {
		return missing[0]
	}

	lower := strings.ToLower(question)
	if _, ok := requiredSet["project.name"]; ok {
		if strings.Contains(lower, "name") || strings.Contains(lower, "call this") {
			return "project.name"
		}
	}
	if _, ok := requiredSet["project.description"]; ok {
		if strings.Contains(lower, "one sentence") || strings.Contains(lower, "what does this project do") || strings.Contains(lower, "what are you building") {
			return "project.description"
		}
	}
	if _, ok := requiredSet["stack.languages"]; ok {
		if strings.Contains(lower, "language") || strings.Contains(lower, "typescript") || strings.Contains(lower, "python") || strings.Contains(lower, "go") {
			return "stack.languages"
		}
	}
	return ""
}

func (m *InterviewModel) applyAnswerAssessment(answer string) interview.AnswerAssessment {
	target := ""
	if m.currentMeta != nil {
		target = strings.TrimSpace(m.currentMeta.TargetField)
	}
	assessment := interview.AssessAnswerForField(target, answer)

	signals := &m.engine.State().Signals
	signals.LastAnswerQuality = assessment.Quality
	signals.NeedsFollowUp = assessment.NeedsFollowUp
	signals.FollowUpReason = assessment.Reason
	signals.AnswerNuggets = append([]string(nil), assessment.Nuggets...)

	if target == "" {
		return assessment
	}

	m.setFieldCovered(target, assessment.Sufficient)
	if assessment.Sufficient {
		signals.MissingFields = removeField(signals.MissingFields, target)
		return assessment
	}
	if !containsField(signals.MissingFields, target) {
		signals.MissingFields = append(signals.MissingFields, target)
	}
	return assessment
}

func (m *InterviewModel) setFieldCovered(field string, covered bool) {
	card := m.currentCard()
	if card == nil || strings.TrimSpace(field) == "" {
		return
	}
	allowed := false
	for _, required := range card.RequiredFields {
		if field == required {
			allowed = true
			break
		}
	}
	if !allowed {
		return
	}

	if m.coveredFields == nil {
		m.coveredFields = map[interview.SectionID]map[string]bool{}
	}
	if m.coveredFields[card.ID] == nil {
		m.coveredFields[card.ID] = map[string]bool{}
	}
	if covered {
		m.coveredFields[card.ID][field] = true
		return
	}
	delete(m.coveredFields[card.ID], field)
}

func (m *InterviewModel) estimatedMissingForCurrentSection() []string {
	card := m.currentCard()
	if card == nil || len(card.RequiredFields) == 0 {
		return nil
	}

	base := m.engine.MissingRequiredForCurrentSection()
	if len(base) == 0 {
		return nil
	}
	covered := map[string]bool{}
	if bySection, ok := m.coveredFields[card.ID]; ok {
		for field, done := range bySection {
			if done {
				covered[field] = true
			}
		}
	}

	missing := make([]string, 0, len(base))
	for _, field := range base {
		if covered[field] {
			continue
		}
		missing = append(missing, field)
	}
	if len(missing) == 0 {
		return nil
	}
	return missing
}

func containsField(fields []string, field string) bool {
	field = strings.TrimSpace(field)
	if field == "" {
		return false
	}
	for _, item := range fields {
		if strings.TrimSpace(item) == field {
			return true
		}
	}
	return false
}

func removeField(fields []string, field string) []string {
	field = strings.TrimSpace(field)
	if field == "" || len(fields) == 0 {
		return fields
	}
	out := make([]string, 0, len(fields))
	for _, item := range fields {
		if strings.TrimSpace(item) == field {
			continue
		}
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func parseQuestionAndMeta(raw string) (string, *questionMeta) {
	trimmed := strings.TrimSpace(raw)
	match := metaCommentRe.FindStringSubmatch(trimmed)
	if len(match) < 2 {
		return cleanQuestion(trimmed), nil
	}

	question := strings.TrimSpace(strings.TrimSuffix(trimmed, match[0]))
	meta := &questionMeta{}
	if err := json.Unmarshal([]byte(match[1]), meta); err != nil {
		return cleanQuestion(question), nil
	}

	return cleanQuestion(question), meta
}

func cleanQuestion(raw string) string {
	clean := strings.TrimSpace(raw)
	clean = strings.Trim(clean, "`\"")
	// Collapse newlines into spaces but preserve the conversational flow
	// of "acknowledgment. question?" format.
	clean = strings.ReplaceAll(clean, "\n", " ")
	clean = strings.TrimSpace(clean)
	if clean == "" {
		return ""
	}
	// Only append "?" if there's no sentence-ending punctuation at all.
	// This avoids turning "Solid choice." into "Solid choice.?" when the AI
	// outputs an acknowledgment without a follow-up question.
	if !strings.HasSuffix(clean, "?") && !strings.HasSuffix(clean, ".") {
		clean += "?"
	}
	return clean
}

func sectionTransitionText(prev *interview.SectionCard, next *interview.SectionCard) string {
	if next == nil {
		return ""
	}
	switch next.ID {
	case interview.SectionStructure:
		return "Good foundation. Let's get into the technical details."
	case interview.SectionConstraints:
		return "Nice, the shape is clear. Now let's lock in the guardrails."
	case interview.SectionSynthesis:
		return "Almost done. Let me make sure I captured everything correctly."
	default:
		return fmt.Sprintf("Moving on to: %s", next.Title)
	}
}

func splitValues(raw string) []string {
	normalized := strings.NewReplacer("\n", ",", ";", ",", "|", ",").Replace(raw)
	parts := strings.Split(normalized, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		item := strings.TrimSpace(p)
		if item == "" {
			continue
		}
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func splitLines(raw string) []string {
	parts := strings.Split(raw, "\n")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(strings.TrimPrefix(part, "-"))
		if item == "" {
			continue
		}
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (m *InterviewModel) demoAdvanceCmd(delay time.Duration) tea.Cmd {
	if !m.demoAuto {
		return nil
	}
	return tea.Tick(delay, func(time.Time) tea.Msg {
		return demoAdvanceMsg{}
	})
}

func (m *InterviewModel) demoSubmitCmd(delay time.Duration) tea.Cmd {
	if !m.demoAuto {
		return nil
	}
	return tea.Tick(delay, func(time.Time) tea.Msg {
		return demoSubmitMsg{}
	})
}

func (m *InterviewModel) demoTypeCmd(delay time.Duration) tea.Cmd {
	if !m.demoAuto {
		return nil
	}
	if delay < 10*time.Millisecond {
		delay = 10 * time.Millisecond
	}
	return tea.Tick(delay, func(time.Time) tea.Msg {
		return demoTypeMsg{}
	})
}

func (m *InterviewModel) nextDemoTypeDelay() time.Duration {
	if m.demoTypingPos <= 0 || m.demoTypingPos > len(m.demoTypingRunes) {
		return 24 * time.Millisecond
	}
	r := m.demoTypingRunes[m.demoTypingPos-1]
	switch r {
	case ' ':
		return 42 * time.Millisecond
	case ',', ';':
		return 88 * time.Millisecond
	case '.', '?', '!', ':':
		return 120 * time.Millisecond
	case '/':
		return 60 * time.Millisecond
	default:
		// Mild cadence variance without RNG so recordings are reproducible.
		switch m.demoTypingPos % 5 {
		case 0:
			return 20 * time.Millisecond
		case 1:
			return 28 * time.Millisecond
		case 2:
			return 24 * time.Millisecond
		case 3:
			return 26 * time.Millisecond
		default:
			return 22 * time.Millisecond
		}
	}
}

func defaultDemoInterviewScript() map[interview.SectionID][]string {
	return map[interview.SectionID][]string{
		interview.SectionVision: {
			"We're building CozyList for friend groups and roommates, and it solves noisy chat planning by keeping decisions and responsibilities in one clear place.",
			"The project is called CozyList.",
			"We're building CozyList, a shared planning app for friends to make weekend plans without group-chat chaos.",
			"Main users are friend groups, roommates, couples, and local communities organizing real-life hangouts.",
			"The core problem is planning in chat is noisy; decisions get buried and nobody remembers who is bringing what.",
			"For v1, success means groups can decide time, place, and responsibilities in one clean flow.",
			"Non-goals for v1 are native mobile apps, ads, and heavy admin dashboards.",
		},
		interview.SectionStructure: {
			"Primary language is TypeScript so frontend and backend conventions stay consistent.",
			"Core framework is Next.js with App Router so shipping feels fast and simple.",
			"Primary data store is Postgres; Redis handles reminders and short-lived queue state.",
			"Architecture is a modular monolith with clear modules for events, invites, summaries, and reminder jobs.",
			"Flow is create plan -> invite friends -> vote and confirm -> send reminder with final details.",
			"We'll deploy web on Vercel and use managed Postgres/Redis so setup stays simple.",
		},
		interview.SectionConstraints: {
			"Constraints: keep the UX lightweight, avoid dark patterns, and keep each feature understandable in under a minute.",
			"Performance goal is primary screens loading under two seconds with interactions that feel instant.",
			"Privacy baseline is private groups by default, minimal personal data collection, and no selling user data.",
			"Security baseline is private-by-default groups, role checks on invites, and safe session handling.",
			"Accessibility baseline is keyboard-friendly flows, strong contrast, and clear language for all skill levels.",
		},
		interview.SectionSynthesis: {
			"That summary matches what we want: lightweight planning, clear decisions, and friendly collaboration.",
			"Looks good to finalize and generate the single spec plus exports.",
		},
	}
}

type demoAnswerIntent struct {
	answer       string
	keywords     []string
	targetFields []string
}

func demoIntentAnswers(section interview.SectionID) []demoAnswerIntent {
	switch section {
	case interview.SectionVision:
		return []demoAnswerIntent{
			{
				answer:   "We're building CozyList for friend groups and roommates, and it solves noisy chat planning by keeping decisions and responsibilities in one clear place.",
				keywords: []string{"what are you building who is it for and what problem does it solve", "what are you building", "who is it for", "what problem does it solve"},
			},
			{
				answer:       "The project is called CozyList.",
				keywords:     []string{"project name", "name", "called", "call this"},
				targetFields: []string{"project.name"},
			},
			{
				answer:       "We're building CozyList, a shared planning app for friends to make weekend plans without group-chat chaos.",
				keywords:     []string{"what are you building", "what does this project do", "one sentence", "product", "app"},
				targetFields: []string{"project.description"},
			},
			{
				answer:   "Main users are friend groups, roommates, couples, and local communities organizing real-life hangouts.",
				keywords: []string{"who is it for", "users", "audience", "customer", "for whom"},
			},
			{
				answer:   "The core problem is planning in chat is noisy; decisions get buried and nobody remembers who is bringing what.",
				keywords: []string{"problem", "pain", "solve", "why now", "friction"},
			},
			{
				answer:   "For v1, success means groups can decide time, place, and responsibilities in one clean flow.",
				keywords: []string{"success", "v1", "outcome", "done when", "definition of done"},
			},
			{
				answer:   "Non-goals for v1 are native mobile apps, ads, and heavy admin dashboards.",
				keywords: []string{"non-goal", "avoid", "not building", "won't", "scope out"},
			},
		}
	case interview.SectionStructure:
		return []demoAnswerIntent{
			{
				answer:       "Primary language is TypeScript so frontend and backend conventions stay consistent.",
				keywords:     []string{"language", "programming language", "typescript", "javascript", "stack", "tech stack"},
				targetFields: []string{"stack.languages"},
			},
			{
				answer:   "Core framework is Next.js with App Router so shipping feels fast and simple.",
				keywords: []string{"framework", "library", "next.js", "nextjs", "react"},
			},
			{
				answer:   "Primary data store is Postgres; Redis handles reminders and short-lived queue state.",
				keywords: []string{"database", "data store", "persistence", "postgres", "redis", "cache"},
			},
			{
				answer:   "Architecture is a modular monolith with clear modules for events, invites, summaries, and reminder jobs.",
				keywords: []string{"architecture", "pattern", "modular", "monolith", "service boundaries"},
			},
			{
				answer:   "Flow is create plan -> invite friends -> vote and confirm -> send reminder with final details.",
				keywords: []string{"flow", "user flow", "data flow", "journey", "sequence"},
			},
			{
				answer:   "We'll deploy web on Vercel and use managed Postgres/Redis so setup stays simple.",
				keywords: []string{"deploy", "hosting", "infrastructure", "production", "where will this run"},
			},
		}
	case interview.SectionConstraints:
		return []demoAnswerIntent{
			{
				answer:   "Constraints: keep the UX lightweight, avoid dark patterns, and keep each feature understandable in under a minute.",
				keywords: []string{"constraint", "must", "always", "never", "rule"},
			},
			{
				answer:   "Performance goal is primary screens loading under two seconds with interactions that feel instant.",
				keywords: []string{"performance", "latency", "speed", "fast", "load time"},
			},
			{
				answer:   "Privacy baseline is private groups by default, minimal personal data collection, and no selling user data.",
				keywords: []string{"privacy", "data handling", "personal data", "tracking"},
			},
			{
				answer:   "Security baseline is private-by-default groups, role checks on invites, and safe session handling.",
				keywords: []string{"security", "auth", "authorization", "permissions", "session"},
			},
			{
				answer:   "Accessibility baseline is keyboard-friendly flows, strong contrast, and clear language for all skill levels.",
				keywords: []string{"accessibility", "a11y", "keyboard", "contrast", "screen reader"},
			},
		}
	case interview.SectionSynthesis:
		return []demoAnswerIntent{
			{
				answer:   "That summary matches what we want: lightweight planning, clear decisions, and friendly collaboration.",
				keywords: []string{"miss", "misunderstand", "summary", "reflect", "anything to fix"},
			},
			{
				answer:   "Yes, include a short phased roadmap after the final spec so teams can execute quickly.",
				keywords: []string{"roadmap", "phases", "plan", "milestones"},
			},
			{
				answer:   "Looks good to finalize and generate the single spec plus exports.",
				keywords: []string{"finalize", "done", "finish", "ready"},
			},
		}
	default:
		return nil
	}
}

func normalizeDemoText(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	replacer := strings.NewReplacer(
		".", " ",
		",", " ",
		";", " ",
		":", " ",
		"?", " ",
		"!", " ",
		"(", " ",
		")", " ",
		"[", " ",
		"]", " ",
		"{", " ",
		"}", " ",
		"/", " ",
		"\\", " ",
		"-", " ",
		"_", " ",
		">", " ",
	)
	s = replacer.Replace(s)
	s = demoSpaceRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func (m *InterviewModel) demoSectionUsedMap(section interview.SectionID) map[string]bool {
	if m.demoUsedAnswers == nil {
		m.demoUsedAnswers = map[interview.SectionID]map[string]bool{}
	}
	used := m.demoUsedAnswers[section]
	if used == nil {
		used = map[string]bool{}
		m.demoUsedAnswers[section] = used
	}
	return used
}

func (m *InterviewModel) isDemoAnswerUsed(section interview.SectionID, answer string) bool {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return false
	}
	return m.demoSectionUsedMap(section)[answer]
}

func (m *InterviewModel) markDemoAnswerUsed(section interview.SectionID, answer string) {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return
	}
	m.demoSectionUsedMap(section)[answer] = true
}

func (m *InterviewModel) advanceDemoSectionStepForAnswer(section interview.SectionID, answer string) {
	answers := m.demoScript[section]
	if len(answers) == 0 {
		return
	}
	if m.demoSectionStep == nil {
		m.demoSectionStep = map[interview.SectionID]int{}
	}
	step := m.demoSectionStep[section]
	target := strings.TrimSpace(answer)
	for i, candidate := range answers {
		if strings.TrimSpace(candidate) != target {
			continue
		}
		if i >= step {
			m.demoSectionStep[section] = i + 1
		}
		return
	}
}

func demoIntentScore(intent demoAnswerIntent, questionNorm string, targetField string) int {
	score := 0
	for _, field := range intent.targetFields {
		if strings.TrimSpace(field) != "" && field == targetField {
			score += 100
			break
		}
	}
	if questionNorm == "" {
		return score
	}
	for _, keyword := range intent.keywords {
		keywordNorm := normalizeDemoText(keyword)
		if keywordNorm == "" {
			continue
		}
		if strings.Contains(questionNorm, keywordNorm) {
			score += 8
		}
	}
	return score
}

func (m *InterviewModel) nextDemoAnswerForCurrentSection() string {
	card := m.currentCard()
	if card == nil {
		return "/done"
	}
	if m.demoSectionStep == nil {
		m.demoSectionStep = map[interview.SectionID]int{}
	}
	questionNorm := normalizeDemoText(m.currentQuestion)
	targetField := ""
	if m.currentMeta != nil {
		targetField = strings.TrimSpace(m.currentMeta.TargetField)
	}

	intents := demoIntentAnswers(card.ID)
	bestAnswer := ""
	bestScore := 0
	for _, intent := range intents {
		answer := strings.TrimSpace(intent.answer)
		if answer == "" || m.isDemoAnswerUsed(card.ID, answer) {
			continue
		}
		score := demoIntentScore(intent, questionNorm, targetField)
		if score > bestScore {
			bestScore = score
			bestAnswer = answer
		}
	}
	if bestScore > 0 && bestAnswer != "" {
		m.markDemoAnswerUsed(card.ID, bestAnswer)
		m.advanceDemoSectionStepForAnswer(card.ID, bestAnswer)
		return bestAnswer
	}

	answers := m.demoScript[card.ID]
	step := m.demoSectionStep[card.ID]
	for step < len(answers) && m.isDemoAnswerUsed(card.ID, answers[step]) {
		step++
	}
	if step < len(answers) {
		m.demoSectionStep[card.ID] = step + 1
		answer := strings.TrimSpace(answers[step])
		m.markDemoAnswerUsed(card.ID, answer)
		return answer
	}

	// Section-safe fallbacks keep the demo aligned even if question counts vary.
	switch card.ID {
	case interview.SectionVision:
		return "The vibe is simple: open the app, decide quickly, and keep everyone aligned."
	case interview.SectionStructure:
		return "We can keep this modular first and split services later only when usage demands it."
	case interview.SectionConstraints:
		return "Keep it accessible, privacy-first, and understandable for everyday users."
	case interview.SectionSynthesis:
		return "/done"
	default:
		return "/done"
	}
}

func isAffirmative(s string) bool {
	v := strings.ToLower(strings.TrimSpace(s))
	switch v {
	case "y", "yes", "true", "ok", "sure":
		return true
	default:
		return false
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (m *InterviewModel) saveErrString() string {
	if m.saveErr == nil {
		return ""
	}
	return "Failed to save .spec: " + m.saveErr.Error()
}

func shortenAPIError(err error) string {
	s := err.Error()
	// Strip raw HTTP noise — user doesn't need to see POST URLs
	if idx := strings.Index(s, ":"); idx > 0 && strings.Contains(s[:idx], "http") {
		s = strings.TrimSpace(s[idx+1:])
	}
	if strings.Contains(s, "rate limit") || strings.Contains(s, "rate_limit") {
		return "AI rate limited"
	}
	if strings.Contains(s, "authentication") || strings.Contains(s, "invalid.*api.*key") || strings.Contains(s, "401") {
		return "AI authentication failed — check your API key"
	}
	if strings.Contains(s, "timeout") || strings.Contains(s, "deadline") {
		return "AI request timed out"
	}
	if len(s) > 80 {
		s = s[:77] + "..."
	}
	return "AI unavailable: " + s
}

// indentContinuation adds indent to all lines after the first.
// This aligns wrapped text with the first line when a prefix is prepended.
func indentContinuation(text, indent string) string {
	lines := strings.Split(text, "\n")
	if len(lines) <= 1 {
		return text
	}
	for i := 1; i < len(lines); i++ {
		lines[i] = indent + lines[i]
	}
	return strings.Join(lines, "\n")
}
