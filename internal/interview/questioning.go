package interview

import (
	"fmt"
	"hash/fnv"
	"regexp"
	"sort"
	"strings"
)

var weakQuestionPhrases = []string{
	"can you elaborate",
	"tell me more",
	"what are your requirements",
	"anything else",
	"other details",
}

var ambiguousTerms = []string{
	"real-time",
	"fast",
	"scalable",
	"simple",
	"secure",
	"modern",
	"robust",
	"easy",
	"user-friendly",
	"high performance",
}

var uncertainAnswerPhrases = []string{
	"not sure",
	"don't know",
	"dont know",
	"tbd",
	"maybe",
	"whatever",
	"anything works",
	"no idea",
	"unsure",
	"haven't decided",
	"havent decided",
	"not decided",
	"later",
}

// skipPhrases signal the user explicitly wants to move on. These should NOT
// trigger follow-ups or clarifiers — they're a deliberate opt-out.
var skipPhrases = []string{
	"skip",
	"no opinion",
	"no preference",
	"doesn't matter",
	"doesnt matter",
	"don't care",
	"dont care",
	"move on",
	"next",
	"pass",
	"idk",
	"n/a",
	"na",
	"whatever works",
	"no strong opinion",
}

// deferPhrases signal the user wants the AI to make a recommendation.
// Distinct from skip (which opts out entirely) — defer asks for expert input.
var deferPhrases = []string{
	"you pick",
	"you tell me",
	"you decide",
	"you choose",
	"your call",
	"up to you",
	"what do you think",
	"what do you recommend",
	"what would you recommend",
	"what do you suggest",
	"what would you suggest",
	"what should i use",
	"what should we use",
	"what's best",
	"whats best",
	"best practice",
	"best practices",
	"recommend something",
	"suggest something",
	"dealer's choice",
	"dealers choice",
	"idk you tell me",
	"idk what do you think",
	"not sure what do you think",
	"help me decide",
	"any recommendations",
	"any suggestions",
}

var decisionSignalPhrases = []string{
	"we will",
	"we'll",
	"we are going to",
	"i will",
	"i'll",
	"must",
	"decided",
	"going with",
	"plan to use",
	"stick with",
}

var hedgePhrases = []string{
	"probably",
	"likely",
	"leaning",
	"maybe",
	"might",
}

var knownLanguages = []string{
	"typescript", "javascript", "python", "go", "golang", "java", "kotlin", "swift",
	"rust", "c#", "csharp", "c++", "cpp", "c", "ruby", "php", "scala", "elixir",
	"clojure", "dart", "haskell", "lua", "r",
}

var nonNuggetTokens = map[string]struct{}{
	"the": {}, "and": {}, "for": {}, "with": {}, "that": {}, "this": {}, "from": {},
	"into": {}, "have": {}, "will": {}, "your": {}, "our": {}, "about": {}, "there": {},
	"should": {}, "could": {}, "would": {}, "project": {}, "build": {}, "building": {},
	"using": {}, "need": {}, "needs": {}, "want": {}, "wants": {}, "just": {}, "like": {},
}

var (
	projectNamePattern = regexp.MustCompile(`(?i)(?:called|named|name is|project(?: name)? is)\s+["']?([a-z0-9][a-z0-9 _-]{1,40})["']?`)
	quotedNamePattern  = regexp.MustCompile(`["']([a-zA-Z0-9][a-zA-Z0-9 _-]{1,40})["']`)
	wordPattern        = regexp.MustCompile(`[A-Za-z0-9#+.-]+`)
)

type AnswerAssessment struct {
	Sufficient    bool
	NeedsFollowUp bool
	Quality       string
	Reason        string
	Nuggets       []string
}

func BuildQuestionPlanner(card *SectionCard, state *InterviewState) string {
	if state == nil || card == nil {
		return ""
	}

	missing := currentMissingHints(card, state)
	lastUser := lastTurnText(state.Transcript, "user", state.Section)
	ambiguous := extractAmbiguousTerms(lastUser)
	recent := RecentAssistantQuestions(state.Transcript, state.Section, 3)
	move := recommendedMove(card, state, missing, ambiguous)
	shape := pickQuestionShape(move, state, lastUser, missing, ambiguous)
	followupBudget := followupBudgetForDepth(state.Signals.Depth)
	anchors := anchorTerms(state, lastUser, ambiguous)

	maxTurns := card.MaxTurns
	if maxTurns <= 0 {
		maxTurns = 10
	}

	disengaged := state.Signals.ConsecutiveShortCount >= 3

	lines := []string{
		"QUESTION PLANNER:",
		fmt.Sprintf("- depth_mode: %s", state.Signals.Depth),
		fmt.Sprintf("- turns_in_section: %d/%d", state.Signals.TurnsInSection, maxTurns),
		fmt.Sprintf("- avg_user_answer_words: %d", state.Signals.AvgAnswerLen),
		fmt.Sprintf("- last_answer_quality: %s", safeDefault(state.Signals.LastAnswerQuality, "unknown")),
		fmt.Sprintf("- followup_required: %t", state.Signals.NeedsFollowUp),
		fmt.Sprintf("- followup_reason: %s", safeDefault(state.Signals.FollowUpReason, "none")),
		fmt.Sprintf("- user_appears_disengaged: %t", disengaged),
		fmt.Sprintf("- recommended_move: %s", move),
		fmt.Sprintf("- question_shape_hint: %s", shape),
		fmt.Sprintf("- followup_budget: %d", followupBudget),
	}

	if len(state.Signals.AnswerNuggets) > 0 {
		lines = append(lines, "- extracted_nuggets: "+strings.Join(state.Signals.AnswerNuggets, ", "))
	}
	if len(anchors) > 0 {
		lines = append(lines, "- anchor_terms_for_next_question: "+strings.Join(anchors, ", "))
	}
	if len(state.Memory.OpenThreads) > 0 {
		lines = append(lines, "- open_thread_priority: "+clipText(strings.TrimSpace(state.Memory.OpenThreads[0]), 96))
	}

	if len(missing) == 0 {
		lines = append(lines, "- priority_targets: none")
	} else {
		lines = append(lines, "- priority_targets:")
		for _, field := range missing {
			lines = append(lines, "  - "+field+": "+fieldPromptIntent(field))
		}
	}

	if len(recent) > 0 {
		lines = append(lines, "- avoid_repeating_recent_questions:")
		for _, q := range recent {
			lines = append(lines, "  - "+q)
		}
		openers := recentQuestionOpeners(recent)
		if len(openers) > 0 {
			lines = append(lines, "- avoid_question_openers: "+strings.Join(openers, " | "))
		}
	}

	if lastUser != "" {
		lines = append(lines, "- latest_user_answer: "+clipText(lastUser, 180))
	}
	if len(ambiguous) > 0 {
		lines = append(lines, "- ambiguous_terms_to_clarify: "+strings.Join(ambiguous, ", "))
	}
	if state.Signals.LastAnswerQuality == "rich" {
		lines = append(lines, "- adaptation_note: answer is rich; push into tradeoff, sequencing, or risk.")
	}
	if state.Signals.LastAnswerQuality == "weak" {
		lines = append(lines, "- adaptation_note: answer is weak; ask one specific clarifier then continue.")
	}
	if state.Signals.LastAnswerQuality == "deferred" {
		lines = append(lines, "- adaptation_note: user asked YOU to recommend. Make a concrete, opinionated pick grounded in their stack/project context. State it as your recommendation, give one reason, then ask to confirm.")
	}

	// Tell the AI what's already been captured so it doesn't re-ask.
	covered := alreadyCoveredTopics(card, state)
	if len(covered) > 0 {
		lines = append(lines, "- already_covered:")
		for _, topic := range covered {
			lines = append(lines, "  - "+topic)
		}
	}

	// Soft guidance for sections with no required fields but important coverage goals.
	if card.ID == SectionConstraints && len(missing) == 0 {
		hasConstraints := state.Spec != nil && state.Spec.Constraints != nil &&
			(len(state.Spec.Constraints.Always) > 0 || len(state.Spec.Constraints.Never) > 0 ||
				len(state.Spec.Constraints.Security) > 0 || len(state.Spec.Constraints.Performance) > 0)
		if !hasConstraints && state.Signals.TurnsInSection < 3 {
			lines = append(lines, "- soft_goal: at least one constraint category (always/never/security/performance) should have content before advancing")
		}
	}

	lines = append(lines, "- ask_one_question_only: true")
	lines = append(lines, "- keep_it_specific_and_decision_oriented: true")
	lines = append(lines, "- vary_question_shape_each_turn: true")
	lines = append(lines, "- ask_from_a_new_angle_when_possible: true")

	return strings.Join(lines, "\n")
}

func RecentAssistantQuestions(transcript []Turn, section SectionID, limit int) []string {
	if limit <= 0 {
		limit = 3
	}
	out := make([]string, 0, limit)
	for i := len(transcript) - 1; i >= 0; i-- {
		turn := transcript[i]
		if turn.Role != "assistant" {
			continue
		}
		if section != "" && turn.Section != section {
			continue
		}
		text := clipText(strings.TrimSpace(turn.Text), 120)
		if text == "" {
			continue
		}
		out = append(out, text)
		if len(out) >= limit {
			break
		}
	}
	reverse(out)
	return out
}

func IsWeakQuestion(question string, recentAssistant []string) bool {
	q := normalizeQuestionText(question)
	if q == "" {
		return true
	}
	if strings.Count(question, "?") > 1 {
		return true
	}
	if wc := len(strings.Fields(q)); wc < 4 || wc > 30 {
		return true
	}
	for _, fragment := range weakQuestionPhrases {
		if strings.Contains(q, fragment) {
			return true
		}
	}
	for _, prior := range recentAssistant {
		if normalizeQuestionText(prior) == q {
			return true
		}
	}
	return false
}

func GenerateFallbackQuestion(card *SectionCard, state *InterviewState) string {
	if card == nil {
		return "What is the next concrete decision we should capture?"
	}

	missing := currentMissingHints(card, state)
	if len(missing) > 0 {
		return SuggestedQuestionForField(missing[0], state)
	}

	if state != nil {
		if state.Signals.NeedsFollowUp {
			reason := strings.TrimSpace(state.Signals.FollowUpReason)
			if reason != "" {
				return fmt.Sprintf("Before we move on, can you clarify this: %s?", clipText(reason, 110))
			}
		}
		if len(state.Memory.OpenThreads) > 0 {
			thread := strings.TrimSpace(state.Memory.OpenThreads[0])
			if thread != "" {
				return fmt.Sprintf("You flagged %q earlier - what decision should we lock in there?", clipText(thread, 72))
			}
		}
		lastUser := lastTurnText(state.Transcript, "user", state.Section)
		ambiguous := extractAmbiguousTerms(lastUser)
		if len(ambiguous) > 0 {
			return fmt.Sprintf("You said %q - what does that mean concretely for this build?", ambiguous[0])
		}
	}

	if strings.TrimSpace(card.StarterQ) != "" {
		return strings.TrimSpace(card.StarterQ)
	}
	return "What is the next concrete decision we should capture for this section?"
}

func SuggestedQuestionForField(field string, state *InterviewState) string {
	turn := 0
	section := SectionID("")
	if state != nil {
		turn = state.Signals.TurnsInSection
		section = state.Section
	}

	switch field {
	case "project.name":
		return chooseQuestionVariant(
			[]string{
				"What exact project name should we lock into the spec?",
				"What name should we commit to for this project?",
				"Which project name should I write as the source-of-truth?",
			},
			string(section)+"|project.name",
			turn,
		)
	case "project.description":
		return "In one sentence, what does this project do for users?"
	case "stack.languages":
		if state != nil && state.Detected != nil {
			return chooseQuestionVariant(
				[]string{
					"Which primary language should we standardize on for this codebase?",
					"Which language should be the default for new code here?",
					"What primary implementation language should we lock in?",
				},
				string(section)+"|stack.languages|detected",
				turn,
			)
		}
		return chooseQuestionVariant(
			[]string{
				"Which primary language should we build this project in?",
				"Which language should drive the first implementation?",
				"What language do you want as the project default?",
			},
			string(section)+"|stack.languages",
			turn,
		)
	default:
		return chooseQuestionVariant(
			[]string{
				"What concrete decision should we capture next for this project?",
				"What's the next implementation decision we should lock in?",
				"What decision would unblock building this right now?",
			},
			string(section)+"|default",
			turn,
		)
	}
}

func currentMissingHints(card *SectionCard, state *InterviewState) []string {
	if card == nil {
		return nil
	}
	if state != nil && state.Signals.TurnsInSection > 0 {
		if len(state.Signals.MissingFields) == 0 {
			return nil
		}
		return dedupeStrings(state.Signals.MissingFields)
	}
	if state == nil {
		return append([]string(nil), card.RequiredFields...)
	}
	return missingRequiredForCard(state.Spec, *card)
}

func recommendedMove(card *SectionCard, state *InterviewState, missing, ambiguous []string) string {
	// Disengaged users get fast, concrete questions — no clarifiers.
	if state.Signals.ConsecutiveShortCount >= 3 {
		if len(missing) > 0 {
			return "fill_required_field_quickly"
		}
		return "close_section_if_no_new_signal"
	}

	// Skipped answers should move forward, not trigger follow-ups.
	if state.Signals.LastAnswerQuality == "skipped" {
		if len(missing) > 0 {
			return "fill_required_field"
		}
		return "capture_next_concrete_decision"
	}

	// Deferred answers — user asked for a recommendation.
	if state.Signals.LastAnswerQuality == "deferred" {
		return "recommend_with_rationale"
	}

	if state.Signals.NeedsFollowUp {
		return "ask_targeted_followup_on_last_answer"
	}
	switch state.Signals.LastAnswerQuality {
	case "weak":
		return "recover_clarity_with_specific_followup"
	case "partial":
		return "resolve_partial_signal_before_advancing"
	case "rich":
		if len(missing) == 0 {
			return "probe_tradeoff_or_edge_case"
		}
	}
	if len(missing) > 0 {
		return "fill_required_field"
	}
	if len(ambiguous) > 0 {
		return "clarify_user_term"
	}
	if state.Signals.Depth == DepthDeep {
		return "probe_tradeoff_or_edge_case"
	}
	if state.Signals.AvgAnswerLen > 0 && state.Signals.AvgAnswerLen <= 8 {
		return "ask_one_short_clarifier_then_move"
	}
	minTurns := card.MinTurns
	if minTurns <= 0 {
		minTurns = 2
	}
	if state.Signals.TurnsInSection >= minTurns {
		return "close_section_if_no_new_signal"
	}
	return "capture_next_concrete_decision"
}

func followupBudgetForDepth(depth DepthMode) int {
	switch depth {
	case DepthBrief:
		return 1
	case DepthDeep:
		return 3
	default:
		return 2
	}
}

func pickQuestionShape(move string, state *InterviewState, lastUser string, missing, ambiguous []string) string {
	candidates := questionShapeCandidates(move, state, missing, ambiguous)
	if len(candidates) == 0 {
		return "decision_lock_in"
	}
	seed := fmt.Sprintf("%s|%d|%s|%s", state.Section, state.Signals.TurnsInSection, strings.ToLower(strings.TrimSpace(lastUser)), move)
	idx := stableIndex(seed, len(candidates))
	return candidates[idx]
}

func questionShapeCandidates(move string, state *InterviewState, missing, ambiguous []string) []string {
	switch move {
	case "recommend_with_rationale":
		return []string{
			"expert_recommendation",
			"opinionated_suggestion_with_tradeoff",
			"stack_aware_recommendation",
		}
	case "fill_required_field_quickly":
		return []string{
			"direct_decision_prompt",
			"one_sentence_precision",
		}
	case "ask_targeted_followup_on_last_answer", "recover_clarity_with_specific_followup":
		return []string{
			"narrow_clarifier",
			"define_ambiguous_term",
			"single_decision_lock_in",
		}
	case "resolve_partial_signal_before_advancing":
		return []string{
			"choice_disambiguation",
			"constraint_confirmation",
			"scope_boundary_check",
		}
	case "fill_required_field":
		if len(missing) > 0 {
			return []string{
				"required_field_lock_in",
				"one_sentence_precision",
				"direct_decision_prompt",
			}
		}
	case "clarify_user_term":
		return []string{
			"term_to_constraint_mapping",
			"term_to_metric_mapping",
			"term_to_scope_mapping",
		}
	case "probe_tradeoff_or_edge_case":
		return []string{
			"tradeoff_probe",
			"failure_mode_probe",
			"integration_risk_probe",
		}
	case "close_section_if_no_new_signal":
		return []string{
			"final_gap_scan",
			"confidence_check",
			"handoff_readiness_check",
		}
	}

	if state.Signals.Depth == DepthDeep {
		return []string{
			"tradeoff_probe",
			"failure_mode_probe",
			"sequence_and_dependency_probe",
		}
	}
	if len(ambiguous) > 0 {
		return []string{
			"define_ambiguous_term",
			"term_to_constraint_mapping",
		}
	}
	return []string{
		"direct_decision_prompt",
		"scope_boundary_check",
		"sequence_and_dependency_probe",
	}
}

func anchorTerms(state *InterviewState, lastUser string, ambiguous []string) []string {
	anchors := make([]string, 0, 5)
	anchors = append(anchors, state.Signals.AnswerNuggets...)
	anchors = append(anchors, ambiguous...)
	if len(anchors) == 0 && strings.TrimSpace(lastUser) != "" {
		anchors = append(anchors, extractNuggets(lastUser)...)
	}
	return dedupeStrings(anchors)
}

func stableIndex(seed string, n int) int {
	if n <= 1 {
		return 0
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(seed))
	return int(h.Sum32() % uint32(n))
}

func fieldPromptIntent(field string) string {
	switch field {
	case "project.name":
		return "lock the exact name"
	case "project.description":
		return "capture the core product statement"
	case "stack.languages":
		return "lock the primary implementation language"
	default:
		return "capture a concrete implementation decision"
	}
}

func lastTurnText(transcript []Turn, role string, section SectionID) string {
	role = strings.TrimSpace(role)
	for i := len(transcript) - 1; i >= 0; i-- {
		turn := transcript[i]
		if role != "" && turn.Role != role {
			continue
		}
		if section != "" && turn.Section != section {
			continue
		}
		text := strings.TrimSpace(turn.Text)
		if text != "" {
			return text
		}
	}
	return ""
}

func extractAmbiguousTerms(text string) []string {
	lower := strings.ToLower(text)
	out := make([]string, 0, 3)
	for _, term := range ambiguousTerms {
		if strings.Contains(lower, term) {
			out = append(out, term)
		}
	}
	if len(out) == 0 {
		return nil
	}
	sort.Strings(out)
	return dedupeStrings(out)
}

func clipText(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return strings.TrimSpace(s[:max-3]) + "..."
}

func dedupeStrings(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(items))
	for _, raw := range items {
		clean := strings.TrimSpace(raw)
		if clean == "" {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func normalizeQuestionText(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	replacer := strings.NewReplacer("?", "", ".", "", ",", "", "!", "", "'", "", "\"", "")
	s = replacer.Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func reverse(items []string) {
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
}

// IsDeferAnswer returns true if the user is asking the AI to make a
// recommendation rather than skipping entirely.
func IsDeferAnswer(answer string) bool {
	lower := strings.ToLower(strings.TrimSpace(answer))
	if lower == "" {
		return false
	}
	words := strings.Fields(lower)
	if len(words) <= 8 && containsAny(lower, deferPhrases) {
		return true
	}
	return false
}

// IsSkipAnswer returns true if the answer is an explicit opt-out / "no opinion"
// signal that should be accepted without follow-up.
func IsSkipAnswer(answer string) bool {
	lower := strings.ToLower(strings.TrimSpace(answer))
	if lower == "" {
		return false
	}
	// Defer takes priority over skip — "idk you tell me" is a defer, not a skip.
	if IsDeferAnswer(lower) {
		return false
	}
	words := strings.Fields(lower)
	if len(words) <= 3 && containsAny(lower, skipPhrases) {
		return true
	}
	return false
}

func AssessAnswerForField(field, answer string) AnswerAssessment {
	clean := strings.TrimSpace(answer)
	lower := strings.ToLower(clean)
	words := strings.Fields(clean)
	wordCount := len(words)
	ambiguous := extractAmbiguousTerms(clean)
	uncertain := containsAny(lower, uncertainAnswerPhrases)
	decisionSignal := containsAny(lower, decisionSignalPhrases)
	hedged := containsAny(lower, hedgePhrases)
	nuggets := extractNuggets(clean)

	// Defer answers — user wants the AI to recommend. This triggers a
	// recommendation turn, not a skip.
	if IsDeferAnswer(clean) {
		return AnswerAssessment{
			Sufficient:    false,
			NeedsFollowUp: true,
			Quality:       "deferred",
			Reason:        "user asked for a recommendation",
			Nuggets:       nil,
		}
	}

	// Skip/idk answers on non-required fields should be accepted immediately.
	if IsSkipAnswer(clean) {
		return AnswerAssessment{
			Sufficient:    true,
			NeedsFollowUp: false,
			Quality:       "skipped",
			Reason:        "user explicitly skipped",
			Nuggets:       nil,
		}
	}

	assessment := AnswerAssessment{
		Sufficient: false,
		Quality:    "weak",
		Reason:     "answer is too short",
		Nuggets:    nuggets,
	}

	switch {
	case wordCount == 0:
		assessment.Reason = "no answer provided"
	case uncertain:
		if decisionSignal && wordCount >= 10 {
			assessment.Sufficient = true
			assessment.Quality = "partial"
			assessment.Reason = "captured tentative direction; verify final choice"
			break
		}
		assessment.Reason = "answer is uncertain or not decided yet"
	case field == "project.name":
		name := extractProjectNameCandidate(clean)
		if name == "" {
			assessment.Reason = "project name is still unclear"
			break
		}
		assessment.Sufficient = true
		assessment.Quality = "solid"
		assessment.Reason = "project name captured"
	case field == "project.description":
		if wordCount < 8 {
			assessment.Reason = "need a clearer one-sentence project description"
			break
		}
		assessment.Sufficient = true
		assessment.Quality = "solid"
		assessment.Reason = "project description captured"
	case field == "stack.languages":
		langs := detectLanguages(clean)
		if len(langs) == 0 {
			assessment.Reason = "primary implementation language is still missing"
			break
		}
		assessment.Sufficient = true
		assessment.Quality = "solid"
		assessment.Reason = "language choice captured"
	default:
		if wordCount < 6 && !decisionSignal {
			assessment.Reason = "answer is too short to be actionable"
			break
		}
		assessment.Sufficient = true
		assessment.Quality = "usable"
		if decisionSignal {
			assessment.Reason = "captured a concrete decision"
		} else {
			assessment.Reason = "captured a concrete answer"
		}
	}

	if assessment.Sufficient && wordCount >= 14 && !uncertain {
		assessment.Quality = "rich"
	}
	if assessment.Sufficient && hedged && assessment.Quality == "rich" {
		assessment.Quality = "usable"
	}
	if assessment.Sufficient && len(ambiguous) > 0 && field == "" {
		assessment.NeedsFollowUp = true
		assessment.Quality = "partial"
		assessment.Reason = fmt.Sprintf("clarify what %q means concretely", ambiguous[0])
		return assessment
	}
	if assessment.Sufficient && field != "" && hedged {
		assessment.NeedsFollowUp = true
		assessment.Quality = "partial"
		assessment.Reason = "confirm this decision before moving on"
		return assessment
	}
	assessment.NeedsFollowUp = !assessment.Sufficient
	return assessment
}

func recentQuestionOpeners(questions []string) []string {
	if len(questions) == 0 {
		return nil
	}
	out := make([]string, 0, len(questions))
	seen := map[string]struct{}{}
	for _, q := range questions {
		parts := strings.Fields(strings.ToLower(strings.TrimSpace(q)))
		if len(parts) == 0 {
			continue
		}
		if len(parts) > 3 {
			parts = parts[:3]
		}
		opener := strings.Join(parts, " ")
		if opener == "" {
			continue
		}
		if _, ok := seen[opener]; ok {
			continue
		}
		seen[opener] = struct{}{}
		out = append(out, opener)
	}
	return out
}

func extractNuggets(answer string) []string {
	if strings.TrimSpace(answer) == "" {
		return nil
	}
	words := wordPattern.FindAllString(answer, -1)
	seen := map[string]struct{}{}
	out := make([]string, 0, 6)
	for _, token := range words {
		clean := strings.ToLower(strings.TrimSpace(token))
		if len(clean) < 4 {
			continue
		}
		if _, blocked := nonNuggetTokens[clean]; blocked {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
		if len(out) >= 6 {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func extractProjectNameCandidate(answer string) string {
	trimmed := strings.TrimSpace(answer)
	if trimmed == "" {
		return ""
	}
	if match := projectNamePattern.FindStringSubmatch(trimmed); len(match) >= 2 {
		return strings.TrimSpace(match[1])
	}
	if match := quotedNamePattern.FindStringSubmatch(trimmed); len(match) >= 2 {
		return strings.TrimSpace(match[1])
	}

	words := strings.Fields(trimmed)
	if len(words) > 0 && len(words) <= 4 && !containsAny(strings.ToLower(trimmed), uncertainAnswerPhrases) {
		return strings.TrimSpace(trimmed)
	}
	return ""
}

func detectLanguages(answer string) []string {
	lower := strings.ToLower(answer)
	out := make([]string, 0, 3)
	seen := map[string]struct{}{}
	for _, lang := range knownLanguages {
		if !containsWord(lower, lang) {
			continue
		}
		if _, ok := seen[lang]; ok {
			continue
		}
		seen[lang] = struct{}{}
		out = append(out, lang)
	}
	return out
}

func containsAny(text string, candidates []string) bool {
	for _, candidate := range candidates {
		if strings.Contains(text, candidate) {
			return true
		}
	}
	return false
}

func containsWord(text, word string) bool {
	if text == "" || word == "" {
		return false
	}
	idx := strings.Index(text, word)
	for idx >= 0 {
		leftOK := idx == 0 || !isWordChar(text[idx-1])
		right := idx + len(word)
		rightOK := right >= len(text) || !isWordChar(text[right])
		if leftOK && rightOK {
			return true
		}
		next := strings.Index(text[right:], word)
		if next < 0 {
			return false
		}
		idx = right + next
	}
	return false
}

func isWordChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_' || b == '#'
}

func safeDefault(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

// alreadyCoveredTopics builds a list of topics that have been captured in the
// spec from earlier sections, so the AI can skip re-asking about them. This
// prevents the common annoyance of "I already told you about security" when the
// user volunteered info during a different section.
func alreadyCoveredTopics(card *SectionCard, state *InterviewState) []string {
	if state == nil || state.Spec == nil || card == nil {
		return nil
	}
	s := state.Spec
	var covered []string

	switch card.ID {
	case SectionStructure:
		if s.Stack != nil {
			if len(s.Stack.Languages) > 0 {
				covered = append(covered, "languages: "+strings.Join(s.Stack.Languages, ", "))
			}
			if len(s.Stack.Frameworks) > 0 {
				covered = append(covered, "frameworks: "+strings.Join(s.Stack.Frameworks, ", "))
			}
			if len(s.Stack.Databases) > 0 {
				covered = append(covered, "databases: "+strings.Join(s.Stack.Databases, ", "))
			}
			if s.Stack.Deployment != "" {
				covered = append(covered, "deployment: "+s.Stack.Deployment)
			}
		}
		if s.Architecture != nil {
			if len(s.Architecture.Patterns) > 0 {
				covered = append(covered, "patterns: "+strings.Join(s.Architecture.Patterns, ", "))
			}
		}
	case SectionConstraints:
		if s.Constraints != nil {
			if len(s.Constraints.Always) > 0 {
				covered = append(covered, "always rules: "+strings.Join(s.Constraints.Always, ", "))
			}
			if len(s.Constraints.Never) > 0 {
				covered = append(covered, "never rules: "+strings.Join(s.Constraints.Never, ", "))
			}
			if len(s.Constraints.Security) > 0 {
				covered = append(covered, "security: "+strings.Join(s.Constraints.Security, ", "))
			}
			if len(s.Constraints.Performance) > 0 {
				covered = append(covered, "performance: "+strings.Join(s.Constraints.Performance, ", "))
			}
		}
		if s.Style != nil {
			if len(s.Style.Naming) > 0 {
				parts := make([]string, 0, len(s.Style.Naming))
				for k, v := range s.Style.Naming {
					parts = append(parts, k+": "+v)
				}
				covered = append(covered, "naming: "+strings.Join(parts, ", "))
			}
		}
	}

	return covered
}

func chooseQuestionVariant(options []string, seed string, turn int) string {
	if len(options) == 0 {
		return ""
	}
	if len(options) == 1 {
		return options[0]
	}
	idx := stableIndex(fmt.Sprintf("%s|%d", seed, turn), len(options))
	return options[idx]
}
