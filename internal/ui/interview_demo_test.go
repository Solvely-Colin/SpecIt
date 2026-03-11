package ui

import (
	"strings"
	"testing"

	"github.com/Solvely-Colin/specit/internal/interview"
)

func newDemoInterviewModelForTest() *InterviewModel {
	m := NewInterviewModel(DefaultTheme(), 120, 40, nil, nil, "demo", "")
	m.demoAuto = true
	m.demoScript = defaultDemoInterviewScript()
	m.demoSectionStep = map[interview.SectionID]int{}
	m.demoUsedAnswers = map[interview.SectionID]map[string]bool{}
	return m
}

func TestDemoAnswerMatchesMultiIntentVisionQuestion(t *testing.T) {
	m := newDemoInterviewModelForTest()
	m.sectionIdx = 0
	m.currentQuestion = "What are you building, who is it for, and what problem does it solve?"

	answer := m.nextDemoAnswerForCurrentSection()
	want := "We're building CozyList for friend groups and roommates"
	if !strings.Contains(answer, want) {
		t.Fatalf("expected multi-intent vision answer, got: %q", answer)
	}
}

func TestDemoAnswerHonorsTargetFieldForProjectName(t *testing.T) {
	m := newDemoInterviewModelForTest()
	m.sectionIdx = 0
	m.currentQuestion = "What should we call this project?"
	m.currentMeta = &questionMeta{TargetField: "project.name"}

	answer := m.nextDemoAnswerForCurrentSection()
	if answer != "The project is called CozyList." {
		t.Fatalf("expected project name answer, got: %q", answer)
	}
}

func TestDemoAnswerMatchesStructureLanguageQuestion(t *testing.T) {
	m := newDemoInterviewModelForTest()
	m.sectionIdx = 1
	m.currentQuestion = "What programming language should we standardize on?"

	answer := m.nextDemoAnswerForCurrentSection()
	if !strings.Contains(answer, "Primary language is TypeScript") {
		t.Fatalf("expected language answer, got: %q", answer)
	}
}
