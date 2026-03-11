package interview

import (
	"strings"
	"testing"

	"github.com/Solvely-Colin/specit/internal/spec"
)

func TestShouldAdvanceRespectsMinTurns(t *testing.T) {
	e := New(nil, nil)
	card := e.CurrentCard()
	if card == nil {
		t.Fatal("expected current card")
	}
	if card.MinTurns <= 0 {
		t.Fatalf("expected min turns > 0, got %d", card.MinTurns)
	}

	e.state.Signals.TurnsInSection = card.MinTurns - 1
	e.state.Signals.MissingFields = nil
	if e.ShouldAdvance() {
		t.Fatalf("should not advance before min turns (%d)", card.MinTurns)
	}

	e.state.Signals.TurnsInSection = card.MinTurns
	e.state.Signals.MissingFields = nil
	if !e.ShouldAdvance() {
		t.Fatalf("should advance at min turns (%d) when no missing fields", card.MinTurns)
	}
}

func TestGenerateFallbackQuestionTargetsMissingRequiredField(t *testing.T) {
	card := sectionCards[0]
	state := &InterviewState{
		Spec:       &spec.Spec{Version: "1.0", Project: spec.Project{}},
		Section:    card.ID,
		SectionIdx: 0,
	}

	q := GenerateFallbackQuestion(&card, state)
	if !strings.Contains(strings.ToLower(q), "name") {
		t.Fatalf("expected fallback to target project.name, got %q", q)
	}

	state.Signals.TurnsInSection = 2
	state.Signals.MissingFields = []string{"project.description"}
	q = GenerateFallbackQuestion(&card, state)
	if !strings.Contains(strings.ToLower(q), "one sentence") {
		t.Fatalf("expected fallback to target project.description, got %q", q)
	}
}

func TestIsWeakQuestion(t *testing.T) {
	if !IsWeakQuestion("Can you elaborate?", nil) {
		t.Fatal("expected generic phrase to be weak")
	}

	recent := []string{"What exact project name should we lock into the spec?"}
	if !IsWeakQuestion("What exact project name should we lock into the spec?", recent) {
		t.Fatal("expected duplicate question to be weak")
	}

	if IsWeakQuestion("Which API latency target matters most for your launch?", recent) {
		t.Fatal("expected concrete question not to be weak")
	}
}

func TestAssessAnswerForFieldProjectName(t *testing.T) {
	weak := AssessAnswerForField("project.name", "not sure yet")
	if weak.Sufficient {
		t.Fatal("expected uncertain project name answer to be insufficient")
	}
	if !weak.NeedsFollowUp {
		t.Fatal("expected follow-up for uncertain project name")
	}

	solid := AssessAnswerForField("project.name", "The project is called Orbit Desk.")
	if !solid.Sufficient {
		t.Fatalf("expected project name to be captured, got reason: %s", solid.Reason)
	}
	if solid.NeedsFollowUp {
		t.Fatal("did not expect follow-up for clear project name")
	}
}

func TestAssessAnswerForFieldStackLanguages(t *testing.T) {
	insufficient := AssessAnswerForField("stack.languages", "still deciding")
	if insufficient.Sufficient {
		t.Fatal("expected undecided stack language answer to be insufficient")
	}

	sufficient := AssessAnswerForField("stack.languages", "We'll use TypeScript for app code and Go for workers.")
	if !sufficient.Sufficient {
		t.Fatalf("expected language answer to be sufficient, got reason: %s", sufficient.Reason)
	}
}

func TestAssessAnswerForFieldNoTargetAmbiguous(t *testing.T) {
	assessment := AssessAnswerForField("", "It should be fast and simple for users.")
	if !assessment.NeedsFollowUp {
		t.Fatal("expected ambiguous untargeted answer to trigger follow-up")
	}
	if assessment.Reason == "" {
		t.Fatal("expected follow-up reason to be populated")
	}
}

func TestBuildQuestionPlannerIncludesAdaptiveHints(t *testing.T) {
	card := sectionCards[0]
	state := &InterviewState{
		Section: card.ID,
		Signals: Signals{
			Depth:             DepthDeep,
			TurnsInSection:    2,
			LastAnswerQuality: "rich",
			MissingFields:     []string{"project.name"},
			AnswerNuggets:     []string{"billing", "agents"},
		},
		Transcript: []Turn{
			{Role: "assistant", Section: card.ID, Text: "What should we call this project?"},
			{Role: "user", Section: card.ID, Text: "It's a fast billing platform with agent workflows."},
		},
	}

	planner := BuildQuestionPlanner(&card, state)
	if !strings.Contains(planner, "question_shape_hint:") {
		t.Fatalf("expected planner to include question_shape_hint, got:\n%s", planner)
	}
	if !strings.Contains(planner, "followup_budget:") {
		t.Fatalf("expected planner to include followup_budget, got:\n%s", planner)
	}
	if !strings.Contains(planner, "anchor_terms_for_next_question:") {
		t.Fatalf("expected planner to include anchor terms, got:\n%s", planner)
	}
}

func TestAssessAnswerForFieldTargetedHedgedRequiresConfirmation(t *testing.T) {
	assessment := AssessAnswerForField("stack.languages", "We're probably going with TypeScript for the app.")
	if !assessment.Sufficient {
		t.Fatalf("expected hedged but concrete language answer to be sufficient, got reason: %s", assessment.Reason)
	}
	if !assessment.NeedsFollowUp {
		t.Fatal("expected targeted hedged answer to require confirmation follow-up")
	}
}
