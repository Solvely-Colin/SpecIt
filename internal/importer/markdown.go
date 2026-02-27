package importer

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Solvely-Colin/specit/internal/spec"
)

var (
	headingRE      = regexp.MustCompile(`^\s{0,3}(#{1,6})\s+(.+?)\s*$`)
	bulletRE       = regexp.MustCompile(`^\s*[-*]\s+(.+?)\s*$`)
	conceptBoldRE  = regexp.MustCompile(`^\*\*(.+?)\*\*\s*:\s*(.+)$`)
	nonWordRE      = regexp.MustCompile(`[^a-z0-9]+`)
	multiSpaceRE   = regexp.MustCompile(`\s+`)
	frontmatterRE  = regexp.MustCompile(`(?s)^---\s*\n.*?\n---\s*\n?`)
	projectTitleRE = regexp.MustCompile(`(?i)^project\s*:\s*(.+)$`)
)

type markdownSection struct {
	Level int
	Path  []string
	Lines []string
}

type markdownDoc struct {
	Title    string
	Preamble []string
	Sections []markdownSection
}

func importMarkdown(content []byte, stripFrontmatter bool) (*spec.Spec, error) {
	text := string(content)
	if stripFrontmatter {
		text = stripYAMLFrontmatter(text)
	}

	doc := parseMarkdown(text)
	out := &spec.Spec{Version: "1.0"}

	title := cleanProjectTitle(doc.Title)
	if title != "" {
		out.Project.Name = title
	}

	preamble := strings.TrimSpace(linesToText(doc.Preamble))
	if preamble != "" {
		out.Project.Description = preamble
	}

	for _, section := range doc.Sections {
		applySection(out, section)
	}

	if out.Project.Name == "" && out.Project.Description == "" && out.Domain == nil && out.Architecture == nil && out.Stack == nil && out.Style == nil && out.Constraints == nil && len(out.Phases) == 0 {
		return nil, fmt.Errorf("no importable content found")
	}

	return out, nil
}

func parseMarkdown(content string) markdownDoc {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")

	doc := markdownDoc{}
	stack := make([]string, 0, 6)

	var current *markdownSection
	flushCurrent := func() {
		if current == nil {
			return
		}
		doc.Sections = append(doc.Sections, *current)
		current = nil
	}

	for _, line := range lines {
		match := headingRE.FindStringSubmatch(line)
		if match == nil {
			if current == nil {
				doc.Preamble = append(doc.Preamble, line)
			} else {
				current.Lines = append(current.Lines, line)
			}
			continue
		}

		flushCurrent()

		level := len(match[1])
		title := strings.TrimSpace(match[2])
		if level == 1 && doc.Title == "" {
			doc.Title = title
		}

		if level-1 < len(stack) {
			stack = stack[:level-1]
		}
		stack = append(stack, title)

		path := make([]string, len(stack))
		copy(path, stack)

		current = &markdownSection{Level: level, Path: path, Lines: make([]string, 0, 8)}
	}

	flushCurrent()
	return doc
}

func applySection(out *spec.Spec, section markdownSection) {
	if len(section.Path) == 0 {
		return
	}

	top := normalizeHeading(section.Path[0])
	current := normalizeHeading(section.Path[len(section.Path)-1])
	text := strings.TrimSpace(linesToText(nonBulletLines(section.Lines)))
	bullets := extractBullets(section.Lines)
	kv := extractBulletKeyValues(bullets)

	if isGoalsHeading(current) {
		out.Project.Goals = appendDedup(out.Project.Goals, bullets)
		return
	}
	if isNonGoalsHeading(current) {
		out.Project.NonGoals = appendDedup(out.Project.NonGoals, bullets)
		return
	}

	if isStackHeading(current) || isStackHeading(top) {
		applyStack(out, current, text, bullets, kv)
		return
	}

	if isArchitectureHeading(current) || isArchitectureHeading(top) {
		applyArchitecture(out, top, current, text, bullets, kv)
		return
	}

	if isStyleHeading(current) || isStyleHeading(top) {
		applyStyle(out, top, current, text, bullets, kv)
		return
	}

	if isConstraintHeading(current) || isConstraintHeading(top) {
		applyConstraints(out, top, current, bullets, kv)
		return
	}

	if isDomainHeading(current) || isDomainHeading(top) {
		applyDomain(out, top, current, text, bullets, kv)
		return
	}

	if isPhasesHeading(current) || isPhasesHeading(top) {
		applyPhases(out, top, current, text, bullets, section.Path)
	}
}

func applyStack(out *spec.Spec, current, text string, bullets []string, kv map[string]string) {
	if out.Stack == nil {
		out.Stack = &spec.Stack{}
	}

	for key, value := range kv {
		nk := normalizeHeading(key)
		switch {
		case containsAny(nk, "language", "languages"):
			out.Stack.Languages = appendDedup(out.Stack.Languages, splitCSV(value))
		case containsAny(nk, "framework", "frameworks"):
			out.Stack.Frameworks = appendDedup(out.Stack.Frameworks, splitCSV(value))
		case containsAny(nk, "database", "databases", "db"):
			out.Stack.Databases = appendDedup(out.Stack.Databases, splitCSV(value))
		case containsAny(nk, "infrastructure", "infra"):
			out.Stack.Infrastructure = appendDedup(out.Stack.Infrastructure, splitCSV(value))
		case containsAny(nk, "package manager", "package manager", "package-manager"):
			if out.Stack.PackageManager == "" {
				out.Stack.PackageManager = strings.TrimSpace(value)
			}
		case containsAny(nk, "build tools", "build tool"):
			out.Stack.BuildTools = appendDedup(out.Stack.BuildTools, splitCSV(value))
		case containsAny(nk, "deployment", "deploy"):
			if out.Stack.Deployment == "" {
				out.Stack.Deployment = strings.TrimSpace(value)
			}
		}
	}

	if len(kv) == 0 && len(bullets) > 0 {
		switch {
		case containsAny(current, "language", "languages"):
			out.Stack.Languages = appendDedup(out.Stack.Languages, bullets)
		case containsAny(current, "framework", "frameworks"):
			out.Stack.Frameworks = appendDedup(out.Stack.Frameworks, bullets)
		case containsAny(current, "database", "databases", "db"):
			out.Stack.Databases = appendDedup(out.Stack.Databases, bullets)
		case containsAny(current, "infrastructure", "infra"):
			out.Stack.Infrastructure = appendDedup(out.Stack.Infrastructure, bullets)
		case containsAny(current, "build tools", "build tool"):
			out.Stack.BuildTools = appendDedup(out.Stack.BuildTools, bullets)
		}
	}

	if containsAny(current, "package manager") && out.Stack.PackageManager == "" {
		out.Stack.PackageManager = firstNonEmpty(text, firstBullet(bullets))
	}
	if containsAny(current, "deployment", "deploy") && out.Stack.Deployment == "" {
		out.Stack.Deployment = firstNonEmpty(text, firstBullet(bullets))
	}
}

func applyArchitecture(out *spec.Spec, top, current, text string, bullets []string, kv map[string]string) {
	if out.Architecture == nil {
		out.Architecture = &spec.Architecture{}
	}

	for key, value := range kv {
		nk := normalizeHeading(key)
		switch {
		case containsAny(nk, "pattern", "patterns"):
			out.Architecture.Patterns = appendDedup(out.Architecture.Patterns, splitCSV(value))
		case containsAny(nk, "structure", "directory", "layout"):
			if out.Architecture.Structure == "" {
				out.Architecture.Structure = strings.TrimSpace(value)
			}
		case containsAny(nk, "data flow", "dataflow"):
			if out.Architecture.DataFlow == "" {
				out.Architecture.DataFlow = strings.TrimSpace(value)
			}
		}
	}

	if containsAny(current, "pattern", "patterns") && len(kv) == 0 {
		out.Architecture.Patterns = appendDedup(out.Architecture.Patterns, bullets)
	}

	if containsAny(current, "structure", "directory", "layout") && out.Architecture.Structure == "" {
		out.Architecture.Structure = firstNonEmpty(text, firstBullet(bullets))
	}

	if containsAny(current, "data flow", "dataflow") && out.Architecture.DataFlow == "" {
		out.Architecture.DataFlow = firstNonEmpty(text, firstBullet(bullets))
	}

	if containsAny(current, "module", "modules") {
		for _, bullet := range bullets {
			if bullet == "" {
				continue
			}
			out.Architecture.Modules = append(out.Architecture.Modules, spec.Module{Name: bullet})
		}
	}

	if containsAny(current, "service", "services") {
		for _, bullet := range bullets {
			if bullet == "" {
				continue
			}
			out.Architecture.Services = append(out.Architecture.Services, spec.Service{Name: bullet})
		}
	}

	if current == top && out.Architecture.Structure == "" && text != "" {
		out.Architecture.Structure = text
	}
}

func applyStyle(out *spec.Spec, top, current, text string, bullets []string, kv map[string]string) {
	if out.Style == nil {
		out.Style = &spec.Style{}
	}

	if containsAny(current, "format", "formatting") || (containsAny(top, "style", "convention") && containsAny(current, "style", "convention")) {
		if out.Style.Formatting == nil {
			out.Style.Formatting = map[string]string{}
		}
		for key, value := range kv {
			if _, ok := out.Style.Formatting[key]; !ok {
				out.Style.Formatting[key] = strings.TrimSpace(value)
			}
		}
		if len(kv) == 0 {
			for _, bullet := range bullets {
				if key, value, ok := splitKeyValue(bullet); ok {
					if _, exists := out.Style.Formatting[key]; !exists {
						out.Style.Formatting[key] = value
					}
				} else {
					out.Style.Patterns = appendDedup(out.Style.Patterns, []string{bullet})
				}
			}
		}
		return
	}

	if containsAny(current, "naming", "name") {
		if out.Style.Naming == nil {
			out.Style.Naming = map[string]string{}
		}
		for key, value := range kv {
			if _, ok := out.Style.Naming[key]; !ok {
				out.Style.Naming[key] = strings.TrimSpace(value)
			}
		}
		for _, bullet := range bullets {
			if key, value, ok := splitKeyValue(bullet); ok {
				if _, exists := out.Style.Naming[key]; !exists {
					out.Style.Naming[key] = value
				}
			}
		}
		return
	}

	if containsAny(current, "file organization", "file org", "organization") {
		out.Style.FileOrg = appendDedup(out.Style.FileOrg, bullets)
		return
	}

	if containsAny(current, "import ordering", "imports") {
		if out.Style.ImportOrdering == "" {
			out.Style.ImportOrdering = firstNonEmpty(text, firstBullet(bullets))
		}
		return
	}

	if containsAny(current, "pattern", "convention") {
		out.Style.Patterns = appendDedup(out.Style.Patterns, bullets)
	}
}

func applyConstraints(out *spec.Spec, top, current string, bullets []string, kv map[string]string) {
	if out.Constraints == nil {
		out.Constraints = &spec.Constraints{}
	}

	target := "always"
	switch {
	case containsAny(current, "never", "must never", "do not"):
		target = "never"
	case containsAny(current, "security"):
		target = "security"
	case containsAny(current, "performance"):
		target = "performance"
	case containsAny(current, "accessibility"):
		target = "accessibility"
	case containsAny(current, "always", "must", "required"):
		target = "always"
	case containsAny(top, "never"):
		target = "never"
	}

	for _, bullet := range bullets {
		switch target {
		case "never":
			out.Constraints.Never = appendDedup(out.Constraints.Never, []string{bullet})
		case "security":
			out.Constraints.Security = appendDedup(out.Constraints.Security, []string{bullet})
		case "performance":
			out.Constraints.Performance = appendDedup(out.Constraints.Performance, []string{bullet})
		case "accessibility":
			out.Constraints.Accessibility = appendDedup(out.Constraints.Accessibility, []string{bullet})
		default:
			out.Constraints.Always = appendDedup(out.Constraints.Always, []string{bullet})
		}
	}

	if len(kv) == 0 {
		return
	}
	if out.Constraints.Custom == nil {
		out.Constraints.Custom = map[string]string{}
	}
	for key, value := range kv {
		if _, ok := out.Constraints.Custom[key]; !ok {
			out.Constraints.Custom[key] = strings.TrimSpace(value)
		}
	}
}

func applyDomain(out *spec.Spec, top, current, text string, bullets []string, kv map[string]string) {
	if out.Domain == nil {
		out.Domain = &spec.Domain{}
	}

	if containsAny(current, "domain", "context", "business") || (containsAny(top, "domain", "context", "business") && current == top) {
		if text != "" {
			if out.Domain.Context == "" {
				out.Domain.Context = text
			} else if !strings.Contains(out.Domain.Context, text) {
				out.Domain.Context += "\n" + text
			}
		}
	}

	if containsAny(current, "concept", "key concept") {
		for _, bullet := range bullets {
			name, description, ok := parseConcept(bullet)
			if !ok {
				continue
			}
			out.Domain.Concepts = append(out.Domain.Concepts, spec.Concept{Name: name, Description: description})
		}
		return
	}

	if containsAny(current, "terminology") {
		if out.Domain.Terminology == nil {
			out.Domain.Terminology = map[string]string{}
		}
		for key, value := range kv {
			if _, ok := out.Domain.Terminology[key]; !ok {
				out.Domain.Terminology[key] = strings.TrimSpace(value)
			}
		}
		for _, bullet := range bullets {
			if key, value, ok := splitKeyValue(bullet); ok {
				if _, exists := out.Domain.Terminology[key]; !exists {
					out.Domain.Terminology[key] = value
				}
			}
		}
	}
}

func applyPhases(out *spec.Spec, top, current, text string, bullets []string, path []string) {
	if isPhasesHeading(current) {
		for _, bullet := range bullets {
			out.Phases = append(out.Phases, spec.Phase{Name: bullet})
		}
		return
	}

	if isPhasesHeading(top) && len(path) > 1 {
		phase := spec.Phase{Name: path[len(path)-1]}
		if text != "" {
			phase.Description = text
		}
		if len(bullets) > 0 {
			phase.Tasks = appendDedup(phase.Tasks, bullets)
		}
		out.Phases = append(out.Phases, phase)
	}
}

func stripYAMLFrontmatter(content string) string {
	return frontmatterRE.ReplaceAllString(content, "")
}

func cleanProjectTitle(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return ""
	}

	if match := projectTitleRE.FindStringSubmatch(title); len(match) == 2 {
		title = strings.TrimSpace(match[1])
	}

	normalized := normalizeHeading(title)
	if containsAny(normalized, "claude md", "agents md", "copilot instructions", "rules", "instructions") {
		return ""
	}
	return title
}

func normalizeHeading(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = nonWordRE.ReplaceAllString(value, " ")
	value = multiSpaceRE.ReplaceAllString(value, " ")
	return strings.TrimSpace(value)
}

func containsAny(value string, patterns ...string) bool {
	for _, pattern := range patterns {
		if strings.Contains(value, normalizeHeading(pattern)) {
			return true
		}
	}
	return false
}

func extractBullets(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		match := bulletRE.FindStringSubmatch(line)
		if len(match) != 2 {
			continue
		}
		item := strings.TrimSpace(match[1])
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func extractBulletKeyValues(items []string) map[string]string {
	out := make(map[string]string)
	for _, item := range items {
		key, value, ok := splitKeyValue(item)
		if !ok {
			continue
		}
		if _, exists := out[key]; !exists {
			out[key] = value
		}
	}
	return out
}

func splitKeyValue(item string) (string, string, bool) {
	parts := strings.SplitN(item, ":", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	key := strings.TrimSpace(strings.Trim(parts[0], "*`"))
	value := strings.TrimSpace(parts[1])
	if key == "" || value == "" {
		return "", "", false
	}
	return key, value, true
}

func splitCSV(value string) []string {
	raw := strings.Split(value, ",")
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		out = append(out, item)
	}
	return out
}

func nonBulletLines(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if bulletRE.MatchString(line) {
			continue
		}
		out = append(out, line)
	}
	return out
}

func linesToText(lines []string) string {
	parts := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		parts = append(parts, trimmed)
	}
	return strings.Join(parts, "\n")
}

func appendDedup(dst []string, incoming []string) []string {
	seen := make(map[string]struct{}, len(dst))
	for _, item := range dst {
		normalized := strings.TrimSpace(item)
		if normalized == "" {
			continue
		}
		seen[normalized] = struct{}{}
	}
	for _, item := range incoming {
		normalized := strings.TrimSpace(item)
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		dst = append(dst, normalized)
	}
	return dst
}

func parseConcept(item string) (string, string, bool) {
	if match := conceptBoldRE.FindStringSubmatch(item); len(match) == 3 {
		return strings.TrimSpace(match[1]), strings.TrimSpace(match[2]), true
	}
	if key, value, ok := splitKeyValue(item); ok {
		return key, value, true
	}
	trimmed := strings.TrimSpace(item)
	if trimmed == "" {
		return "", "", false
	}
	return trimmed, "", true
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func firstBullet(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func isStackHeading(value string) bool {
	return containsAny(value, "tech stack", "stack", "technologies")
}

func isArchitectureHeading(value string) bool {
	return containsAny(value, "architecture", "structure")
}

func isStyleHeading(value string) bool {
	return containsAny(value, "style", "code style", "convention", "formatting")
}

func isConstraintHeading(value string) bool {
	return containsAny(value, "constraint", "rules", "must", "never", "always")
}

func isGoalsHeading(value string) bool {
	return containsAny(value, "goals", "objectives") && !isNonGoalsHeading(value)
}

func isNonGoalsHeading(value string) bool {
	return containsAny(value, "non goals", "non-goals", "out of scope")
}

func isDomainHeading(value string) bool {
	return containsAny(value, "domain", "context", "business")
}

func isPhasesHeading(value string) bool {
	return containsAny(value, "phases", "roadmap", "milestones")
}
