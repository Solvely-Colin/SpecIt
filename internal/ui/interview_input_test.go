package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestInterviewInputAcceptsLongAnswers(t *testing.T) {
	m := NewInterviewModel(DefaultTheme(), 120, 40, nil, nil, "demo", "")
	m.mode = modeWaiting
	m.currentQuestion = "Walk me through the full workflow."

	answer := strings.Repeat("x", 750)
	m.input.SetValue(answer)

	if m.input.CharLimit != interviewInputCharLimit {
		t.Fatalf("expected interview char limit %d, got %d", interviewInputCharLimit, m.input.CharLimit)
	}
	if got := m.input.Value(); got != answer {
		t.Fatalf("expected full answer to remain in the textarea, got length %d want %d", len(got), len(answer))
	}

	m.handleSubmit(answer)

	if len(m.chat) < 2 {
		t.Fatalf("expected question and answer in chat, got %d entries", len(m.chat))
	}
	if got := m.chat[len(m.chat)-1].text; got != answer {
		t.Fatalf("expected submitted answer to preserve full length, got %d want %d", len(got), len(answer))
	}
}

func TestInterviewInputScrollsWhenContentExceedsVisibleHeight(t *testing.T) {
	m := NewInterviewModel(DefaultTheme(), 120, 40, nil, nil, "demo", "")
	m.mode = modeWaiting
	m.currentQuestion = "Describe the rollout."
	m.setFocus(focusInput)
	m.input.SetWidth(32)
	m.input.SetHeight(3)

	lines := []string{
		"row-01", "row-02", "row-03", "row-04",
		"row-05", "row-06", "row-07", "row-08",
	}
	m.input.SetValue(strings.Join(lines, "\n"))

	for range lines {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(tea.KeyMsg{Type: tea.KeyUp})
		_ = cmd
	}
	topView := m.input.View()
	if !strings.Contains(topView, "row-01") {
		t.Fatalf("expected top of textarea to be visible after scrolling up, view:\n%s", topView)
	}
	if strings.Contains(topView, "row-08") {
		t.Fatalf("did not expect bottom row in top view, view:\n%s", topView)
	}

	for range lines {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(tea.KeyMsg{Type: tea.KeyDown})
		_ = cmd
	}
	bottomView := m.input.View()
	if !strings.Contains(bottomView, "row-08") {
		t.Fatalf("expected bottom of textarea to be visible after scrolling down, view:\n%s", bottomView)
	}
	if strings.Contains(bottomView, "row-01") {
		t.Fatalf("did not expect top row in bottom view, view:\n%s", bottomView)
	}
}
