package validate

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Solvely-Colin/specit/internal/spec"
)

var skipDirs = map[string]struct{}{
	".git":         {},
	"node_modules": {},
	"vendor":       {},
	"dist":         {},
	"build":        {},
	"__pycache__":  {},
	".next":        {},
}

var extToLanguage = map[string]string{
	".go":    "Go",
	".ts":    "TypeScript",
	".tsx":   "TypeScript",
	".js":    "JavaScript",
	".jsx":   "JavaScript",
	".py":    "Python",
	".java":  "Java",
	".rb":    "Ruby",
	".rs":    "Rust",
	".php":   "PHP",
	".cs":    "C#",
	".cpp":   "C++",
	".c":     "C",
	".swift": "Swift",
	".kt":    "Kotlin",
	".kts":   "Kotlin",
}

var sourceFileExts = map[string]struct{}{
	".go": {}, ".ts": {}, ".tsx": {}, ".js": {}, ".jsx": {},
	".py": {}, ".java": {}, ".rb": {}, ".rs": {}, ".php": {},
	".cs": {}, ".cpp": {}, ".c": {}, ".h": {}, ".hpp": {},
	".swift": {}, ".kt": {}, ".kts": {}, ".scala": {},
	".sh": {}, ".bash": {}, ".zsh": {}, ".sql": {},
	".yaml": {}, ".yml": {}, ".json": {}, ".toml": {}, ".md": {},
}

type LanguageMismatchRule struct{}

func (r LanguageMismatchRule) Name() string { return "language-mismatch" }

func (r LanguageMismatchRule) Description() string {
	return "Flags source languages present in code that are not declared in stack.languages"
}

func (r LanguageMismatchRule) Check(s *spec.Spec, projectRoot string) ([]Violation, error) {
	if s == nil || s.Stack == nil || len(s.Stack.Languages) == 0 {
		return nil, nil
	}

	declared := make(map[string]struct{}, len(s.Stack.Languages))
	for _, l := range s.Stack.Languages {
		declared[normalizeToken(l)] = struct{}{}
	}

	allowedExts := make(map[string]struct{}, len(extToLanguage))
	for ext := range extToLanguage {
		allowedExts[ext] = struct{}{}
	}

	seen := map[string]string{}
	err := walkProjectFiles(projectRoot, allowedExts, func(path string, ext string) error {
		lang := extToLanguage[ext]
		if _, ok := declared[normalizeToken(lang)]; !ok {
			if _, exists := seen[ext]; !exists {
				seen[ext] = relPath(projectRoot, path)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	violations := make([]Violation, 0, len(seen))
	for ext, file := range seen {
		violations = append(violations, Violation{
			Severity: SeverityError,
			Rule:     r.Name(),
			Message:  fmt.Sprintf("Found %s files but %s is not in stack.languages", ext, extToLanguage[ext]),
			File:     file,
		})
	}

	return violations, nil
}

type FileExtensionRule struct{}

func (r FileExtensionRule) Name() string { return "typescript-everywhere" }

func (r FileExtensionRule) Description() string {
	return "Flags .js files when spec implies TypeScript-only code"
}

func (r FileExtensionRule) Check(s *spec.Spec, projectRoot string) ([]Violation, error) {
	if s == nil || s.Stack == nil {
		return nil, nil
	}

	hasTS := false
	hasJS := false
	for _, l := range s.Stack.Languages {
		n := normalizeToken(l)
		if n == "typescript" {
			hasTS = true
		}
		if n == "javascript" {
			hasJS = true
		}
	}

	if !hasTS || hasJS {
		return nil, nil
	}

	violations := []Violation{}
	err := walkProjectFiles(projectRoot, map[string]struct{}{".js": {}}, func(path string, ext string) error {
		violations = append(violations, Violation{
			Severity: SeverityError,
			Rule:     r.Name(),
			Message:  "Found .js file but JavaScript is not in stack.languages",
			File:     relPath(projectRoot, path),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	return violations, nil
}

type MaxFileLengthRule struct{}

func (r MaxFileLengthRule) Name() string { return "max-file-length" }

func (r MaxFileLengthRule) Description() string {
	return "Checks source files against style.formatting.max_file_length"
}

func (r MaxFileLengthRule) Check(s *spec.Spec, projectRoot string) ([]Violation, error) {
	if s == nil || s.Style == nil || s.Style.Formatting == nil {
		return nil, nil
	}

	raw, ok := s.Style.Formatting["max_file_length"]
	if !ok || strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	limit, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || limit <= 0 {
		return []Violation{{
			Severity: SeverityWarning,
			Rule:     r.Name(),
			Message:  fmt.Sprintf("Invalid max_file_length value: %q", raw),
		}}, nil
	}

	violations := []Violation{}
	err = walkProjectFiles(projectRoot, sourceFileExts, func(path string, ext string) error {
		lines, lineErr := countLines(path)
		if lineErr != nil {
			return lineErr
		}
		if lines > limit {
			violations = append(violations, Violation{
				Severity: SeverityWarning,
				Rule:     r.Name(),
				Message:  fmt.Sprintf("File exceeds max_file_length (%d > %d lines)", lines, limit),
				File:     relPath(projectRoot, path),
				Line:     lines,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return violations, nil
}

type ConstraintNeverRule struct{}

func (r ConstraintNeverRule) Name() string { return "constraint-never" }

func (r ConstraintNeverRule) Description() string {
	return "Checks constraints.never rules with best-effort pattern detection"
}

func (r ConstraintNeverRule) Check(s *spec.Spec, projectRoot string) ([]Violation, error) {
	if s == nil || s.Constraints == nil || len(s.Constraints.Never) == 0 {
		return nil, nil
	}

	violations := []Violation{}
	for _, c := range s.Constraints.Never {
		lc := strings.ToLower(c)

		switch {
		case strings.Contains(lc, "never use any type"):
			vv, err := findPatternViolations(projectRoot, r.Name(), sourceSubset(map[string]struct{}{".ts": {}, ".tsx": {}}), []string{": any", "as any"}, c)
			if err != nil {
				return nil, err
			}
			violations = append(violations, vv...)

		case strings.Contains(lc, "never use class components"):
			vv, err := findPatternViolations(projectRoot, r.Name(), sourceSubset(map[string]struct{}{".ts": {}, ".tsx": {}, ".js": {}, ".jsx": {}}), []string{"extends React.Component", "extends Component"}, c)
			if err != nil {
				return nil, err
			}
			violations = append(violations, vv...)

		case strings.Contains(lc, "never commit secrets"):
			vv, err := checkNeverCommitSecrets(projectRoot, r.Name())
			if err != nil {
				return nil, err
			}
			violations = append(violations, vv...)

		default:
			vv, err := checkGenericNeverConstraint(projectRoot, r.Name(), c)
			if err != nil {
				return nil, err
			}
			violations = append(violations, vv...)
		}
	}

	return violations, nil
}

type ConstraintAlwaysRule struct{}

func (r ConstraintAlwaysRule) Name() string { return "constraint-always" }

func (r ConstraintAlwaysRule) Description() string {
	return "Checks constraints.always rules with best-effort validation"
}

func (r ConstraintAlwaysRule) Check(s *spec.Spec, projectRoot string) ([]Violation, error) {
	if s == nil || s.Constraints == nil || len(s.Constraints.Always) == 0 {
		return nil, nil
	}

	violations := []Violation{}
	for _, c := range s.Constraints.Always {
		lc := strings.ToLower(c)

		switch {
		case strings.Contains(lc, "typescript strict mode") || (strings.Contains(lc, "strict mode") && strings.Contains(lc, "typescript")):
			ok, file, err := isTSStrictModeEnabled(projectRoot)
			if err != nil {
				return nil, err
			}
			if !ok {
				violations = append(violations, Violation{
					Severity: SeverityError,
					Rule:     r.Name(),
					Message:  "Constraint requires TypeScript strict mode, but tsconfig.json does not set strict=true",
					File:     file,
				})
			}

		case strings.Contains(lc, "always add error handling"):
			violations = append(violations, Violation{
				Severity: SeverityInfo,
				Rule:     r.Name(),
				Message:  "Constraint mentions error handling; automatic validation is informational only",
			})

		default:
			vv, err := checkGenericAlwaysConstraint(projectRoot, r.Name(), c)
			if err != nil {
				return nil, err
			}
			violations = append(violations, vv...)
		}
	}

	return violations, nil
}

type DatabaseMismatchRule struct{}

func (r DatabaseMismatchRule) Name() string { return "database-mismatch" }

func (r DatabaseMismatchRule) Description() string {
	return "Detects database dependencies in package.json that are missing from stack.databases"
}

func (r DatabaseMismatchRule) Check(s *spec.Spec, projectRoot string) ([]Violation, error) {
	packageJSONPath := filepath.Join(projectRoot, "package.json")
	if _, err := os.Stat(packageJSONPath); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	data, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return nil, err
	}

	type packageJSON struct {
		Dependencies         map[string]any `json:"dependencies"`
		DevDependencies      map[string]any `json:"devDependencies"`
		PeerDependencies     map[string]any `json:"peerDependencies"`
		OptionalDependencies map[string]any `json:"optionalDependencies"`
	}

	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, err
	}

	declared := map[string]struct{}{}
	if s != nil && s.Stack != nil {
		for _, db := range s.Stack.Databases {
			declared[normalizeDatabaseName(db)] = struct{}{}
		}
	}

	dbDeps := databaseDepsFromPackage(pkg)
	violations := []Violation{}
	for dep, db := range dbDeps {
		if _, ok := declared[normalizeDatabaseName(db)]; ok {
			continue
		}
		violations = append(violations, Violation{
			Severity: SeverityError,
			Rule:     r.Name(),
			Message:  fmt.Sprintf("Found %q dependency but %s is not in stack.databases", dep, db),
			File:     "package.json",
		})
	}

	return violations, nil
}

func walkProjectFiles(root string, allowedExts map[string]struct{}, fn func(path string, ext string) error) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		name := d.Name()
		if d.IsDir() {
			if _, skip := skipDirs[name]; skip {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(name))
		if len(allowedExts) > 0 {
			if _, ok := allowedExts[ext]; !ok {
				return nil
			}
		}

		return fn(path, ext)
	})
}

func relPath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}

func normalizeToken(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func countLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)
	count := 0
	for scanner.Scan() {
		count++
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return count, nil
}

func sourceSubset(exts map[string]struct{}) map[string]struct{} {
	out := map[string]struct{}{}
	for ext := range exts {
		out[ext] = struct{}{}
	}
	return out
}

func findPatternViolations(projectRoot, ruleName string, exts map[string]struct{}, patterns []string, constraint string) ([]Violation, error) {
	violations := []Violation{}
	err := walkProjectFiles(projectRoot, exts, func(path string, ext string) error {
		line, match, err := scanFileForAny(path, patterns, false)
		if err != nil {
			return err
		}
		if line > 0 {
			violations = append(violations, Violation{
				Severity: SeverityError,
				Rule:     ruleName,
				Message:  fmt.Sprintf("Constraint violated (%q): found %q", constraint, match),
				File:     relPath(projectRoot, path),
				Line:     line,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return violations, nil
}

func scanFileForAny(path string, patterns []string, caseInsensitive bool) (int, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()

	lowered := patterns
	if caseInsensitive {
		lowered = make([]string, len(patterns))
		for i, p := range patterns {
			lowered[i] = strings.ToLower(p)
		}
	}

	scanner := bufio.NewScanner(f)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		candidate := line
		if caseInsensitive {
			candidate = strings.ToLower(line)
		}
		for i, p := range lowered {
			if strings.Contains(candidate, p) {
				return lineNo, patterns[i], nil
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return 0, "", err
	}

	return 0, "", nil
}

func checkNeverCommitSecrets(projectRoot, ruleName string) ([]Violation, error) {
	gitignorePath := filepath.Join(projectRoot, ".gitignore")
	gitignoreData, _ := os.ReadFile(gitignorePath)
	ignoreRules := string(gitignoreData)
	envIgnored := strings.Contains(ignoreRules, ".env")

	violations := []Violation{}
	err := walkProjectFiles(projectRoot, nil, func(path string, ext string) error {
		base := filepath.Base(path)
		if base == ".env" || strings.HasPrefix(base, ".env.") {
			if !envIgnored {
				violations = append(violations, Violation{
					Severity: SeverityError,
					Rule:     ruleName,
					Message:  "Constraint violated (\"never commit secrets\"): .env file found but .gitignore does not ignore .env",
					File:     relPath(projectRoot, path),
				})
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return violations, nil
}

func checkGenericNeverConstraint(projectRoot, ruleName, constraint string) ([]Violation, error) {
	violations := []Violation{}
	lc := strings.ToLower(constraint)

	for _, ext := range extractExtensions(constraint) {
		err := walkProjectFiles(projectRoot, map[string]struct{}{ext: {}}, func(path string, fileExt string) error {
			violations = append(violations, Violation{
				Severity: SeverityError,
				Rule:     ruleName,
				Message:  fmt.Sprintf("Constraint violated (%q): found %s file", constraint, ext),
				File:     relPath(projectRoot, path),
			})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	keywords := extractQuotedTerms(constraint)
	if len(keywords) == 0 {
		if idx := strings.Index(lc, "never "); idx == 0 {
			kw := strings.TrimSpace(constraint[len("never "):])
			if kw != "" && len(kw) <= 32 {
				keywords = append(keywords, kw)
			}
		}
	}

	for _, kw := range keywords {
		err := walkProjectFiles(projectRoot, sourceFileExts, func(path string, ext string) error {
			line, _, err := scanFileForAny(path, []string{kw}, true)
			if err != nil {
				return err
			}
			if line > 0 {
				violations = append(violations, Violation{
					Severity: SeverityError,
					Rule:     ruleName,
					Message:  fmt.Sprintf("Constraint violated (%q): found keyword %q", constraint, kw),
					File:     relPath(projectRoot, path),
					Line:     line,
				})
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return violations, nil
}

func checkGenericAlwaysConstraint(projectRoot, ruleName, constraint string) ([]Violation, error) {
	violations := []Violation{}

	for _, ext := range extractExtensions(constraint) {
		found := false
		err := walkProjectFiles(projectRoot, map[string]struct{}{ext: {}}, func(path string, fileExt string) error {
			found = true
			return fs.SkipAll
		})
		if err != nil && err != fs.SkipAll {
			return nil, err
		}
		if !found {
			violations = append(violations, Violation{
				Severity: SeverityWarning,
				Rule:     ruleName,
				Message:  fmt.Sprintf("Constraint may be unmet (%q): no %s files found", constraint, ext),
			})
		}
	}

	if len(extractExtensions(constraint)) == 0 {
		violations = append(violations, Violation{
			Severity: SeverityInfo,
			Rule:     ruleName,
			Message:  fmt.Sprintf("Constraint is informational and was not fully auto-validated: %q", constraint),
		})
	}

	return violations, nil
}

func extractExtensions(text string) []string {
	seen := map[string]struct{}{}
	out := []string{}
	fields := strings.Fields(text)
	for _, f := range fields {
		t := strings.Trim(strings.ToLower(f), "\"'`.,;:()[]{}")
		if strings.HasPrefix(t, ".") && len(t) >= 2 {
			if _, ok := seen[t]; !ok {
				seen[t] = struct{}{}
				out = append(out, t)
			}
		}
	}
	return out
}

func extractQuotedTerms(text string) []string {
	out := []string{}
	seen := map[string]struct{}{}
	for _, quote := range []string{"\"", "'", "`"} {
		parts := strings.Split(text, quote)
		for i := 1; i < len(parts); i += 2 {
			term := strings.TrimSpace(parts[i])
			if term == "" {
				continue
			}
			if _, ok := seen[term]; ok {
				continue
			}
			seen[term] = struct{}{}
			out = append(out, term)
		}
	}
	return out
}

func isTSStrictModeEnabled(projectRoot string) (bool, string, error) {
	path := filepath.Join(projectRoot, "tsconfig.json")
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return false, "tsconfig.json", nil
		}
		return false, "", err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return false, "", err
	}

	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		return false, relPath(projectRoot, path), nil
	}

	compilerOpts, ok := parsed["compilerOptions"].(map[string]any)
	if !ok {
		return false, relPath(projectRoot, path), nil
	}

	strictVal, ok := compilerOpts["strict"].(bool)
	if !ok {
		return false, relPath(projectRoot, path), nil
	}

	return strictVal, relPath(projectRoot, path), nil
}

func databaseDepsFromPackage(pkg struct {
	Dependencies         map[string]any `json:"dependencies"`
	DevDependencies      map[string]any `json:"devDependencies"`
	PeerDependencies     map[string]any `json:"peerDependencies"`
	OptionalDependencies map[string]any `json:"optionalDependencies"`
}) map[string]string {
	depToDB := map[string]string{
		"pg":             "PostgreSQL",
		"postgres":       "PostgreSQL",
		"mysql":          "MySQL",
		"mysql2":         "MySQL",
		"sqlite3":        "SQLite",
		"better-sqlite3": "SQLite",
		"mongodb":        "MongoDB",
		"mongoose":       "MongoDB",
		"redis":          "Redis",
		"ioredis":        "Redis",
		"@prisma/client": "Prisma",
		"prisma":         "Prisma",
		"drizzle-orm":    "Drizzle",
		"drizzle-kit":    "Drizzle",
	}

	result := map[string]string{}
	check := func(deps map[string]any) {
		for dep := range deps {
			if db, ok := depToDB[strings.ToLower(dep)]; ok {
				result[dep] = db
			}
		}
	}

	check(pkg.Dependencies)
	check(pkg.DevDependencies)
	check(pkg.PeerDependencies)
	check(pkg.OptionalDependencies)

	return result
}

func normalizeDatabaseName(s string) string {
	n := normalizeToken(s)
	switch {
	case strings.Contains(n, "postgres"):
		return "postgresql"
	case strings.Contains(n, "mysql"):
		return "mysql"
	case strings.Contains(n, "sqlite"):
		return "sqlite"
	case strings.Contains(n, "mongo"):
		return "mongodb"
	case strings.Contains(n, "redis"):
		return "redis"
	case strings.Contains(n, "prisma"):
		return "prisma"
	case strings.Contains(n, "drizzle"):
		return "drizzle"
	default:
		return n
	}
}
