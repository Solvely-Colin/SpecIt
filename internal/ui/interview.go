package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Solvely-Colin/specit/internal/ai"
	"github.com/Solvely-Colin/specit/internal/detect"
	"github.com/Solvely-Colin/specit/internal/interview"
)

type interviewMode int

const (
	modeScripted interviewMode = iota
	modeStreamingFollowUp
	modeFollowUp
	modeDepthConfirm
	modeStreamingDepth
	modeDepthQuestion
	modeComplete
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

type InterviewModel struct {
	theme    Theme
	width    int
	height   int
	client   ai.Client
	detected *detect.DetectedStack

	engine   *interview.Engine
	sections []interview.Section

	sectionIdx  int
	questionIdx int
	mode        interviewMode
	depthCount  int

	currentDynamicQuestion string
	streamingText          strings.Builder
	streamCh               <-chan tea.Msg

	chat     []chatEntry
	history  viewport.Model
	preview  viewport.Model
	input    textinput.Model
	progress progress.Model
	spinner  spinner.Model

	savedSpec     bool
	saveErr       error
	providerLabel string
	// Cached layout dimensions (single source of truth, set by updateLayout)
	leftPanelW  int
	rightPanelW int
	innerLeftW  int
	innerRightW int
	panelInnerH int
}

func NewInterviewModel(t Theme, w, h int, client ai.Client, detected *detect.DetectedStack, providerLabel string) *InterviewModel {
	in := textinput.New()
	in.Focus()
	in.Prompt = t.Primary.Bold(true).Render("❯ ")
	in.CharLimit = 500
	in.Width = max(24, w/2)

	vp := viewport.New(max(24, w/2), max(8, h/3))
	pv := viewport.New(max(20, w/3), max(8, h-6))

	prog := progress.New(progress.WithGradient(string(t.Colors.Primary), string(t.Colors.Secondary)), progress.WithoutPercentage())

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = t.StreamingDot

	m := &InterviewModel{
		theme:         t,
		width:         w,
		height:        h,
		client:        client,
		detected:      detected,
		providerLabel: providerLabel,
		engine:        interview.New(client, detected),
		mode:          modeScripted,
		input:         in,
		history:       vp,
		preview:       pv,
		progress:      prog,
		spinner:       sp,
	}
	m.sections = m.engine.Sections()
	if detected != nil {
		m.chat = append(m.chat, chatEntry{question: false, text: "Detected stack: " + detected.Summary()})
	}
	m.updateLayout(w, h)
	m.refreshViewport()
	m.refreshPreview()
	return m
}

func (m *InterviewModel) Init() tea.Cmd { return m.spinner.Tick }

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
		question := cleanQuestion(m.streamingText.String())
		if msg.err != nil {
			errMsg := shortenAPIError(msg.err)
			m.chat = append(m.chat, chatEntry{question: false, text: "⚠ " + errMsg + " (continuing with scripted questions)"})
			m.refreshPreview()
			if m.mode == modeStreamingFollowUp {
				m.advanceScripted()
			} else if m.mode == modeStreamingDepth {
				m.mode = modeDepthConfirm
			}
			m.refreshViewport()
			return m, nil
		}

		if question == "" {
			if m.mode == modeStreamingFollowUp {
				m.advanceScripted()
			} else if m.mode == modeStreamingDepth {
				m.mode = modeDepthConfirm
			}
			m.refreshViewport()
			return m, nil
		}

		m.currentDynamicQuestion = question
		if m.mode == modeStreamingFollowUp {
			m.mode = modeFollowUp
		} else if m.mode == modeStreamingDepth {
			m.mode = modeDepthQuestion
		}
		m.refreshViewport()
		return m, nil

	case aiStreamClosedMsg:
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)

	case tea.KeyMsg:
		switch msg.String() {
		case "enter", "ctrl+j":
			if m.mode == modeStreamingFollowUp || m.mode == modeStreamingDepth {
				return m, nil
			}
			answer := strings.TrimSpace(m.input.Value())
			if answer == "" {
				return m, nil
			}
			m.input.SetValue("")
			return m, m.handleSubmit(answer)
		case "esc":
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	cmds = append(cmds, cmd)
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

	// Left panel with titled border
	leftTop := renderTitledPanelTop("Interview", m.theme.Colors.Text, m.theme.Colors.Border, leftPanelWidth)
	leftBody := m.theme.Panel.Copy().BorderTop(false).Width(leftPanelWidth - hFrame).Height(panelInnerH).Render(m.renderInterviewPane(innerLeft))
	left := leftTop + "\n" + leftBody

	// Right panel with titled border
	rightTop := renderTitledPanelTop("◇ Live Preview", m.theme.Colors.Text, m.theme.Colors.Muted, rightPanelWidth)
	rightBody := m.theme.PreviewPanel.Copy().BorderTop(false).Width(rightPanelWidth - hFrame).Height(panelInnerH).Render(m.renderPreviewPane(innerRight))
	right := rightTop + "\n" + rightBody

	gap := lipgloss.NewStyle().Width(1).Render(" ")
	panels := lipgloss.JoinHorizontal(lipgloss.Top, left, gap, right)

	// Header bar
	section := m.currentSection()
	totalSections := max(1, len(m.sections))
	sectionNumber := min(m.sectionIdx+1, totalSections)
	sectionTitle := "Interview"
	if section != nil {
		sectionTitle = section.Title
	}
	headerRight := fmt.Sprintf("Section %d/%d: %s", sectionNumber, totalSections, sectionTitle)
	headerBar := renderAppHeaderBar(m.theme, w, headerRight)
	topSep := m.theme.Separator.Render(strings.Repeat("─", w))

	// Status bar
	bottomSep := m.theme.Separator.Render(strings.Repeat("─", w))
	statusRight := m.providerLabel
	if statusRight == "" {
		statusRight = "local"
	}
	statusBar := renderAppStatusBar(m.theme, w, [][2]string{
		{"esc", "quit"},
		{"enter", "submit"},
		{"↑↓", "scroll"},
	}, statusRight)

	return lipgloss.JoinVertical(lipgloss.Left,
		headerBar,
		topSep,
		panels,
		bottomSep,
		statusBar,
	)
}

func (m *InterviewModel) handleSubmit(answer string) tea.Cmd {
	s := m.currentSection()

	switch m.mode {
	case modeScripted:
		q := m.currentScriptedQuestion()
		if q == nil || s == nil {
			return m.completeInterview()
		}
		m.recordAnswer(s.ID, *q, answer)
		m.chat = append(m.chat,
			chatEntry{question: true, text: q.Text},
			chatEntry{question: false, text: answer},
		)
		m.refreshPreview()

		if m.client != nil {
			m.mode = modeStreamingFollowUp
			m.streamingText.Reset()
			m.refreshViewport()
			return m.startFollowUpStream(*s, *q, answer)
		}

		m.advanceScripted()
		return nil

	case modeFollowUp:
		if s == nil {
			return m.completeInterview()
		}
		q := interview.Question{ID: fmt.Sprintf("%s_followup_%d_%d", s.ID, m.sectionIdx, m.questionIdx), Text: m.currentDynamicQuestion, Type: interview.QuestionFreeText}
		m.recordAnswer(s.ID, q, answer)
		m.chat = append(m.chat,
			chatEntry{question: true, text: m.currentDynamicQuestion},
			chatEntry{question: false, text: answer},
		)
		m.currentDynamicQuestion = ""
		m.refreshPreview()
		m.advanceScripted()
		return nil

	case modeDepthConfirm:
		if s == nil {
			return m.completeInterview()
		}
		prompt := fmt.Sprintf("Want to go deeper on %s?", s.Title)
		m.chat = append(m.chat,
			chatEntry{question: true, text: prompt},
			chatEntry{question: false, text: answer},
		)
		m.refreshPreview()

		if isAffirmative(answer) && m.client != nil {
			m.mode = modeStreamingDepth
			m.streamingText.Reset()
			m.refreshViewport()
			return m.startDepthStream(*s)
		}

		return m.nextSection()

	case modeDepthQuestion:
		if s == nil {
			return m.completeInterview()
		}
		m.depthCount++
		q := interview.Question{ID: fmt.Sprintf("%s_deeper_%d", s.ID, m.depthCount), Text: m.currentDynamicQuestion, Type: interview.QuestionFreeText}
		m.recordAnswer(s.ID, q, answer)
		m.chat = append(m.chat,
			chatEntry{question: true, text: m.currentDynamicQuestion},
			chatEntry{question: false, text: answer},
		)
		m.currentDynamicQuestion = ""
		m.mode = modeDepthConfirm
		m.refreshViewport()
		m.refreshPreview()
		return nil

	case modeComplete:
		return transitionTo(ScreenDone)
	}

	return nil
}

func (m *InterviewModel) currentSection() *interview.Section {
	if m.sectionIdx < 0 || m.sectionIdx >= len(m.sections) {
		return nil
	}
	return &m.sections[m.sectionIdx]
}

func (m *InterviewModel) currentScriptedQuestion() *interview.Question {
	s := m.currentSection()
	if s == nil || m.questionIdx < 0 || m.questionIdx >= len(s.Questions) {
		return nil
	}
	return &s.Questions[m.questionIdx]
}

func (m *InterviewModel) advanceScripted() {
	s := m.currentSection()
	if s == nil {
		m.mode = modeComplete
		m.refreshViewport()
		return
	}

	m.questionIdx++
	if m.questionIdx >= len(s.Questions) {
		m.mode = modeDepthConfirm
		m.refreshViewport()
		return
	}
	m.mode = modeScripted
	m.refreshViewport()
}

func (m *InterviewModel) nextSection() tea.Cmd {
	m.sectionIdx++
	m.questionIdx = 0
	m.depthCount = 0
	m.currentDynamicQuestion = ""

	if m.sectionIdx >= len(m.sections) {
		return m.completeInterview()
	}
	m.mode = modeScripted
	m.refreshViewport()
	return nil
}

func (m *InterviewModel) completeInterview() tea.Cmd {
	m.mode = modeComplete
	built := m.engine.ApplyAnswers()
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

func (m *InterviewModel) updateLayout(w, h int) {
	m.width = w
	m.height = h

	hFrame := m.theme.Panel.GetHorizontalFrameSize()

	leftPanelWidth := max(52, int(float64(w)*0.6))
	rightPanelWidth := max(30, w-leftPanelWidth-1)
	innerWidth := max(24, leftPanelWidth-hFrame)
	rightInnerWidth := max(20, rightPanelWidth-hFrame)

	m.leftPanelW = leftPanelWidth
	m.rightPanelW = rightPanelWidth
	m.innerLeftW = innerWidth
	m.innerRightW = rightInnerWidth

	inputBorderFrame := m.theme.FocusedBorder.GetHorizontalFrameSize()
	m.input.Width = max(20, innerWidth-inputBorderFrame-4)

	m.history.Width = innerWidth
	// Fixed chrome: head(1) + hRule(1) + progress(1) + desc(2) + gaps(2) + input(3) = 10
	panelInnerH := max(6, h-8)
	m.panelInnerH = panelInnerH
	m.history.Height = max(3, panelInnerH-10)

	m.preview.Width = rightInnerWidth
	m.preview.Height = max(8, h-10)

	m.progress.Width = max(10, innerWidth-8)
}

// refreshViewport rebuilds the entire viewport content: chat history followed
// by the current question, streaming indicator, or completion message.
func (m *InterviewModel) refreshViewport() {
	textWidth := max(12, m.history.Width-4)
	lines := make([]string, 0, len(m.chat)*2+4)

	// Render chat history
	for _, entry := range m.chat {
		wrapped := lipgloss.NewStyle().Width(textWidth)
		if entry.question {
			prefix := m.theme.Accent.Render("▸ ")
			text := wrapped.Render(m.theme.ChatBubbleQ.Render(entry.text))
			text = indentContinuation(text, "  ")
			lines = append(lines, prefix+text)
		} else {
			prefix := m.theme.Dim.Render("  › ")
			text := wrapped.Render(m.theme.ChatBubbleA.Render(entry.text))
			text = indentContinuation(text, "    ")
			lines = append(lines, prefix+text)
			lines = append(lines, "") // blank line between Q/A pairs
		}
	}

	// Append current question / streaming status / completion into viewport
	switch m.mode {
	case modeStreamingFollowUp, modeStreamingDepth:
		if m.streamingText.Len() == 0 {
			lines = append(lines, m.spinner.View()+" "+m.theme.Primary.Render("Generating question..."))
		} else {
			text := strings.TrimSpace(m.streamingText.String())
			body := lipgloss.NewStyle().Width(textWidth).Render(m.theme.Primary.Render(text))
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

	default:
		// modeScripted, modeFollowUp, modeDepthQuestion, modeDepthConfirm
		question := ""
		help := ""
		options := []string(nil)
		typ := interview.QuestionFreeText

		switch m.mode {
		case modeScripted:
			q := m.currentScriptedQuestion()
			if q != nil {
				question = q.Text
				help = q.Help
				options = q.Options
				typ = q.Type
			}
		case modeFollowUp, modeDepthQuestion:
			question = m.currentDynamicQuestion
		case modeDepthConfirm:
			s := m.currentSection()
			if s != nil {
				question = fmt.Sprintf("Want to go deeper on %s?", s.Title)
				help = "Type yes to generate more questions, or no to continue."
				typ = interview.QuestionConfirm
			}
		}

		if question != "" {
			body := lipgloss.NewStyle().Width(textWidth).Render(m.theme.Heading.Render(question))
			body = indentContinuation(body, "  ")
			lines = append(lines, m.theme.Accent.Render("▸ ")+body)
			if help != "" {
				lines = append(lines, m.theme.Dim.Render(help))
			}
			if typ == interview.QuestionChoice || typ == interview.QuestionMulti || typ == interview.QuestionConfirm {
				if len(options) == 0 && typ == interview.QuestionConfirm {
					options = []string{"yes", "no"}
				}
				for _, option := range options {
					lines = append(lines, m.theme.Secondary.Render("  ◆ "+option))
				}
			}
		}
	}

	m.history.SetContent(strings.Join(lines, "\n"))
	m.history.GotoBottom()
}

// refreshPreview rebuilds the preview pane content from current spec state.
func (m *InterviewModel) refreshPreview() {
	content := m.previewYAML()
	wrapStyle := lipgloss.NewStyle().Width(max(20, m.preview.Width))
	m.preview.SetContent(wrapStyle.Render(content))
}

func (m *InterviewModel) renderInterviewPane(width int) string {
	section := m.currentSection()
	totalSections := max(1, len(m.sections))
	sectionNumber := min(m.sectionIdx+1, totalSections)
	sectionTitle := "Interview"
	sectionDesc := ""
	if section != nil {
		sectionTitle = section.Title
		sectionDesc = section.Description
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

	inputBlock := m.renderInputBlock(width)

	return lipgloss.JoinVertical(lipgloss.Left,
		head,
		hRule,
		progressLine,
		desc,
		"",
		m.history.View(),
		"",
		inputBlock,
	)
}

func (m *InterviewModel) renderInputBlock(width int) string {
	if m.mode == modeStreamingFollowUp || m.mode == modeStreamingDepth {
		return m.spinner.View() + " " + m.theme.Primary.Render("Thinking...")
	}
	if m.mode == modeComplete {
		if m.savedSpec {
			return m.theme.Success.Render("✨ Spec saved to .spec")
		}
		return m.theme.Error.Render(m.saveErrString())
	}
	borderFrame := m.theme.FocusedBorder.GetHorizontalFrameSize()
	inputWidth := max(20, width-borderFrame-2)
	return m.theme.FocusedBorder.Width(inputWidth).Render(m.input.View())
}

func (m *InterviewModel) renderPreviewPane(width int) string {
	return m.preview.View()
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

func (m *InterviewModel) progressPercent() float64 {
	if len(m.sections) == 0 {
		return 1
	}
	base := float64(m.sectionIdx) / float64(len(m.sections))
	s := m.currentSection()
	if s == nil || len(s.Questions) == 0 {
		return clamp01(base)
	}

	q := float64(min(m.questionIdx, len(s.Questions))) / float64(len(s.Questions))
	return clamp01(base + q/float64(len(m.sections)))
}

func (m *InterviewModel) startFollowUpStream(section interview.Section, q interview.Question, answer string) tea.Cmd {
	if m.client == nil {
		return nil
	}

	ctx := m.sectionContext(section)
	userPrompt := fmt.Sprintf("Section: %s\nDescription: %s\nQuestion asked: %s\nUser answer: %s\n\nContext so far:\n%s", section.Title, section.Description, q.Text, answer, ctx)
	return m.startStream(interview.SystemPromptFollowUp, userPrompt)
}

func (m *InterviewModel) startDepthStream(section interview.Section) tea.Cmd {
	if m.client == nil {
		return nil
	}

	ctx := m.sectionContext(section)
	userPrompt := fmt.Sprintf("Section: %s\nDescription: %s\n\nExisting context:\n%s", section.Title, section.Description, ctx)
	return m.startStream(interview.SystemPromptGoDeeper, userPrompt)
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

		stream, err := m.client.ChatStream(context.Background(), req)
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

func (m *InterviewModel) sectionContext(section interview.Section) string {
	var b strings.Builder
	b.WriteString("Recent conversation:\n")
	for _, entry := range m.chat {
		prefix := "A"
		if entry.question {
			prefix = "Q"
		}
		b.WriteString(prefix)
		b.WriteString(": ")
		b.WriteString(entry.text)
		b.WriteString("\n")
	}
	b.WriteString("\nSection focus: ")
	b.WriteString(section.Title)
	b.WriteString("\n")
	return b.String()
}

func cleanQuestion(raw string) string {
	clean := strings.TrimSpace(raw)
	clean = strings.Trim(clean, "`\"")
	clean = strings.ReplaceAll(clean, "\n", " ")
	clean = strings.TrimSpace(clean)
	if clean == "" {
		return ""
	}
	if !strings.HasSuffix(clean, "?") {
		clean += "?"
	}
	return clean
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
