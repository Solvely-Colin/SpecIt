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

	savedSpec bool
	saveErr   error
}

func NewInterviewModel(t Theme, w, h int, client ai.Client, detected *detect.DetectedStack) *InterviewModel {
	in := textinput.New()
	in.Focus()
	in.Prompt = t.InputLabel.Render("Answer > ")
	in.CharLimit = 500
	in.Width = max(24, w/2)

	vp := viewport.New(max(24, w/2), max(8, h/3))
	pv := viewport.New(max(20, w/3), max(8, h-6))

	prog := progress.New(progress.WithDefaultGradient())

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = t.StreamingDot

	m := &InterviewModel{
		theme:    t,
		width:    w,
		height:   h,
		client:   client,
		detected: detected,
		engine:   interview.New(client, detected),
		mode:     modeScripted,
		input:    in,
		history:  vp,
		preview:  pv,
		progress: prog,
		spinner:  sp,
	}
	m.sections = m.engine.Sections()
	if detected != nil {
		m.chat = append(m.chat, chatEntry{question: false, text: "Detected stack: " + detected.Summary()})
	}
	m.updateLayout(w, h)
	m.refreshHistory()
	return m
}

func (m *InterviewModel) Init() tea.Cmd { return m.spinner.Tick }

func (m *InterviewModel) Update(msg tea.Msg) (ScreenModel, tea.Cmd) {
	cmds := make([]tea.Cmd, 0, 4)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.updateLayout(msg.Width, msg.Height)
		m.refreshHistory()
		return m, nil

	case completeDelayMsg:
		return m, transitionTo(ScreenDone)

	case aiStreamChunkMsg:
		m.streamingText.WriteString(msg.text)
		return m, waitForStream(m.streamCh)

	case aiStreamDoneMsg:
		question := cleanQuestion(m.streamingText.String())
		if msg.err != nil {
			errMsg := shortenAPIError(msg.err)
			m.chat = append(m.chat, chatEntry{question: false, text: "⚠ " + errMsg + " (continuing with scripted questions)"})
			m.refreshHistory()
			if m.mode == modeStreamingFollowUp {
				m.advanceScripted()
			} else if m.mode == modeStreamingDepth {
				m.mode = modeDepthConfirm
			}
			return m, nil
		}

		if question == "" {
			if m.mode == modeStreamingFollowUp {
				m.advanceScripted()
			} else if m.mode == modeStreamingDepth {
				m.mode = modeDepthConfirm
			}
			return m, nil
		}

		m.currentDynamicQuestion = question
		if m.mode == modeStreamingFollowUp {
			m.mode = modeFollowUp
		} else if m.mode == modeStreamingDepth {
			m.mode = modeDepthQuestion
		}
		return m, nil

	case aiStreamClosedMsg:
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)

	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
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
			if m.mode == modeComplete {
				return m, transitionTo(ScreenDone)
			}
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
	h := m.height
	panelHeight := max(12, h-2)
	hFrame := m.theme.Panel.GetHorizontalFrameSize()

	leftPanelWidth := clamp(52, int(float64(w)*0.6), 100)
	rightPanelWidth := clamp(30, w-leftPanelWidth-1, 60)
	innerLeft := max(24, leftPanelWidth-hFrame)
	innerRight := max(20, rightPanelWidth-hFrame)

	left := m.theme.Panel.Width(leftPanelWidth - hFrame).Height(panelHeight).Render(m.renderInterviewPane(innerLeft))
	right := m.theme.Panel.Width(rightPanelWidth - hFrame).Height(panelHeight).Render(m.renderPreviewPane(innerRight))
	gap := lipgloss.NewStyle().Width(1).Render(" ")

	return lipgloss.JoinHorizontal(lipgloss.Top, left, gap, right)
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
		m.refreshHistory()

		if m.client != nil {
			m.mode = modeStreamingFollowUp
			m.streamingText.Reset()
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
		m.refreshHistory()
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
		m.refreshHistory()

		if isAffirmative(answer) && m.client != nil {
			m.mode = modeStreamingDepth
			m.streamingText.Reset()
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
		m.refreshHistory()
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
		return
	}

	m.questionIdx++
	if m.questionIdx >= len(s.Questions) {
		m.mode = modeDepthConfirm
		return
	}
	m.mode = modeScripted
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
	return nil
}

func (m *InterviewModel) completeInterview() tea.Cmd {
	m.mode = modeComplete
	built := m.engine.ApplyAnswers()
	m.saveErr = built.Save(".spec")
	m.savedSpec = m.saveErr == nil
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
	vFrame := m.theme.Panel.GetVerticalFrameSize()

	leftPanelWidth := clamp(52, int(float64(w)*0.6), 100)
	rightPanelWidth := clamp(30, w-leftPanelWidth-1, 60)
	innerWidth := max(24, leftPanelWidth-hFrame)
	rightInnerWidth := max(20, rightPanelWidth-hFrame)

	m.input.Width = max(20, innerWidth-4)

	m.history.Width = innerWidth
	// Chrome: header(3) + progress(1) + desc(1) + gaps(3) + question(3) + input(3) + helpbar(1) = 15
	chrome := 15
	vpHeight := max(4, h-vFrame-chrome)
	m.history.Height = vpHeight

	m.preview.Width = rightInnerWidth
	m.preview.Height = max(8, h-vFrame-4)

	m.progress.Width = min(50, max(10, innerWidth-2))
}

func (m *InterviewModel) refreshHistory() {
	if len(m.chat) == 0 {
		m.history.SetContent("")
		return
	}

	wrapStyle := lipgloss.NewStyle().Width(m.history.Width)
	lines := make([]string, 0, len(m.chat)*2)
	for _, entry := range m.chat {
		if entry.question {
			lines = append(lines, wrapStyle.Render(m.theme.ChatQuestion.Render("Q: "+entry.text)))
		} else {
			lines = append(lines, wrapStyle.Render(m.theme.ChatAnswer.Render("A: "+entry.text)))
		}
		lines = append(lines, "")
	}
	m.history.SetContent(strings.Join(lines, "\n"))
	m.history.GotoBottom()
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

	pct := m.progressPercent()
	head := m.theme.SectionHeader.Render(fmt.Sprintf("Section %d/%d: %s", sectionNumber, totalSections, sectionTitle))
	bar := m.progress.ViewAs(pct)
	desc := m.theme.Dim.Render(sectionDesc)

	questionBlock := m.renderCurrentQuestion(width)
	inputBlock := m.renderInputBlock()

	helpKeys := []string{
		m.theme.HelpKey.Render("enter") + m.theme.HelpBar.Render(" submit"),
		m.theme.HelpKey.Render("↑↓") + m.theme.HelpBar.Render(" scroll"),
		m.theme.HelpKey.Render("esc") + m.theme.HelpBar.Render(" quit"),
	}
	helpBar := strings.Join(helpKeys, "  ·  ")

	return lipgloss.JoinVertical(lipgloss.Left,
		head,
		bar,
		desc,
		"",
		m.history.View(),
		"",
		questionBlock,
		"",
		inputBlock,
		"",
		helpBar,
	)
}

func (m *InterviewModel) renderCurrentQuestion(width int) string {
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
	case modeStreamingFollowUp:
		if m.streamingText.Len() == 0 {
			question = "AI is generating a follow-up question..."
		} else {
			question = strings.TrimSpace(m.streamingText.String())
		}
	case modeFollowUp:
		question = m.currentDynamicQuestion
	case modeDepthConfirm:
		s := m.currentSection()
		if s != nil {
			question = fmt.Sprintf("Want to go deeper on %s?", s.Title)
			help = "Type yes to generate more questions for this section, or no to continue."
			typ = interview.QuestionConfirm
		}
	case modeStreamingDepth:
		if m.streamingText.Len() == 0 {
			question = "AI is generating a deeper question..."
		} else {
			question = strings.TrimSpace(m.streamingText.String())
		}
	case modeDepthQuestion:
		question = m.currentDynamicQuestion
	case modeComplete:
		if m.savedSpec {
			question = "✨ Spec saved to .spec"
			help = "Interview complete. Transitioning to the next screen..."
		} else {
			question = "Interview complete, but saving failed."
			help = m.saveErrString()
		}
	}

	if question == "" {
		question = "All done."
	}

	parts := []string{m.theme.Heading.Render(question)}
	if help != "" {
		parts = append(parts, m.theme.Dim.Render(help))
	}

	if typ == interview.QuestionChoice || typ == interview.QuestionMulti || typ == interview.QuestionConfirm {
		if len(options) == 0 && typ == interview.QuestionConfirm {
			options = []string{"yes", "no"}
		}
		if len(options) > 0 {
			for _, option := range options {
				parts = append(parts, m.theme.Secondary.Render("- "+option))
			}
		}
	}

	return lipgloss.NewStyle().MaxWidth(width).Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
}

func (m *InterviewModel) renderInputBlock() string {
	if m.mode == modeStreamingFollowUp || m.mode == modeStreamingDepth {
		return m.spinner.View() + m.theme.Dim.Render(" Thinking...")
	}
	if m.mode == modeComplete {
		if m.savedSpec {
			return m.theme.Success.Render("✨ Spec saved to .spec")
		}
		return m.theme.Error.Render(m.saveErrString())
	}
	return m.input.View()
}

func (m *InterviewModel) renderPreviewPane(width int) string {
	title := m.theme.PanelTitle.Render("Live .spec preview")
	content := m.previewYAML()
	wrapStyle := lipgloss.NewStyle().Width(max(20, width))
	m.preview.SetContent(wrapStyle.Render(content))
	return lipgloss.JoinVertical(lipgloss.Left, title, m.preview.View())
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
