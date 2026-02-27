package detect

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
)

type packageJSON struct {
	Dependencies         map[string]string `json:"dependencies"`
	DevDependencies      map[string]string `json:"devDependencies"`
	PeerDependencies     map[string]string `json:"peerDependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
}

func detectFrameworks(root string, files []string) ([]Framework, bool, bool) {
	seen := make(map[string]Framework)
	hasCI := false
	hasDocker := false

	for _, rel := range files {
		lowerRel := strings.ToLower(rel)
		baseLower := strings.ToLower(filepath.Base(rel))

		if strings.HasPrefix(lowerRel, ".github/workflows/") {
			hasCI = true
		}

		if baseLower == "dockerfile" {
			hasDocker = true
			addFramework(seen, "Docker", "", "found in "+rel)
		}

		if baseLower == "docker-compose.yml" || baseLower == "docker-compose.yaml" {
			hasDocker = true
			addFramework(seen, "Docker", "", "found in "+rel)
		}

		switch baseLower {
		case "package.json":
			parsePackageJSONFrameworks(root, rel, seen)
		case "go.mod":
			parseGoModFrameworks(root, rel, seen)
		case "cargo.toml":
			parseCargoFrameworks(root, rel, seen)
		case "requirements.txt":
			parseRequirementsFrameworks(root, rel, seen)
		case "pyproject.toml":
			parsePyProjectFrameworks(root, rel, seen)
		case "gemfile":
			parseGemfileFrameworks(root, rel, seen)
		}
	}

	frameworks := make([]Framework, 0, len(seen))
	for _, fw := range seen {
		frameworks = append(frameworks, fw)
	}

	sort.Slice(frameworks, func(i, j int) bool {
		return frameworks[i].Name < frameworks[j].Name
	})

	return frameworks, hasCI, hasDocker
}

func detectPackageManager(files []string) string {
	has := make(map[string]bool)
	for _, rel := range files {
		has[strings.ToLower(filepath.Base(rel))] = true
	}

	switch {
	case has["pnpm-lock.yaml"]:
		return "pnpm"
	case has["bun.lockb"], has["bun.lock"]:
		return "bun"
	case has["yarn.lock"]:
		return "yarn"
	case has["package-lock.json"]:
		return "npm"
	case has["poetry.lock"]:
		return "poetry"
	case has["pipfile.lock"]:
		return "pipenv"
	case has["cargo.lock"]:
		return "cargo"
	case has["gemfile.lock"]:
		return "bundler"
	case has["go.sum"]:
		return "go modules"
	default:
		return ""
	}
}

func parsePackageJSONFrameworks(root, rel string, seen map[string]Framework) {
	content, err := readLimitedFile(filepath.Join(root, rel), maxConfigReadBytes)
	if err != nil {
		return
	}

	var pkg packageJSON
	if err := json.Unmarshal([]byte(content), &pkg); err != nil {
		return
	}

	deps := make(map[string]string)
	for name, version := range pkg.Dependencies {
		deps[name] = version
	}
	for name, version := range pkg.DevDependencies {
		if _, ok := deps[name]; !ok {
			deps[name] = version
		}
	}
	for name, version := range pkg.PeerDependencies {
		if _, ok := deps[name]; !ok {
			deps[name] = version
		}
	}
	for name, version := range pkg.OptionalDependencies {
		if _, ok := deps[name]; !ok {
			deps[name] = version
		}
	}

	check := map[string]string{
		"next":             "Next.js",
		"react":            "React",
		"vue":              "Vue",
		"@angular/core":    "Angular",
		"express":          "Express",
		"fastify":          "Fastify",
		"@nestjs/core":     "Nest",
		"svelte":           "Svelte",
		"astro":            "Astro",
		"nuxt":             "Nuxt",
		"@remix-run/react": "Remix",
		"tailwindcss":      "Tailwind",
		"prisma":           "Prisma",
		"drizzle-orm":      "Drizzle",
	}

	for dep, name := range check {
		version, ok := deps[dep]
		if !ok {
			continue
		}
		addFramework(seen, name, cleanVersion(version), "found in "+rel)
	}
}

func parseGoModFrameworks(root, rel string, seen map[string]Framework) {
	content, err := readLimitedFile(filepath.Join(root, rel), maxConfigReadBytes)
	if err != nil {
		return
	}

	matchers := []struct {
		prefix string
		name   string
	}{
		{prefix: "github.com/gin-gonic/gin", name: "Gin"},
		{prefix: "github.com/gofiber/fiber", name: "Fiber"},
		{prefix: "github.com/labstack/echo", name: "Echo"},
		{prefix: "github.com/go-chi/chi", name: "Chi"},
		{prefix: "github.com/spf13/cobra", name: "Cobra"},
		{prefix: "github.com/charmbracelet/bubbletea", name: "Bubble Tea"},
	}

	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || trimmed == "require (" || trimmed == ")" {
			continue
		}
		trimmed = strings.TrimPrefix(trimmed, "require ")
		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			continue
		}
		modulePath := fields[0]
		version := fields[1]

		for _, matcher := range matchers {
			if strings.HasPrefix(modulePath, matcher.prefix) {
				addFramework(seen, matcher.name, cleanVersion(version), "found in "+rel)
			}
		}
	}
}

func parseCargoFrameworks(root, rel string, seen map[string]Framework) {
	content, err := readLimitedFile(filepath.Join(root, rel), maxConfigReadBytes)
	if err != nil {
		return
	}

	for _, line := range strings.Split(strings.ToLower(content), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		switch {
		case strings.HasPrefix(trimmed, "actix-web"):
			addFramework(seen, "Actix", parseTomlVersion(trimmed), "found in "+rel)
		case strings.HasPrefix(trimmed, "axum"):
			addFramework(seen, "Axum", parseTomlVersion(trimmed), "found in "+rel)
		case strings.HasPrefix(trimmed, "tokio"):
			addFramework(seen, "Tokio", parseTomlVersion(trimmed), "found in "+rel)
		case strings.HasPrefix(trimmed, "rocket"):
			addFramework(seen, "Rocket", parseTomlVersion(trimmed), "found in "+rel)
		}
	}
}

func parseRequirementsFrameworks(root, rel string, seen map[string]Framework) {
	content, err := readLimitedFile(filepath.Join(root, rel), maxConfigReadBytes)
	if err != nil {
		return
	}

	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(strings.ToLower(line))
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		name, version := parsePythonPackage(trimmed)
		switch name {
		case "django":
			addFramework(seen, "Django", cleanVersion(version), "found in "+rel)
		case "flask":
			addFramework(seen, "Flask", cleanVersion(version), "found in "+rel)
		case "fastapi":
			addFramework(seen, "FastAPI", cleanVersion(version), "found in "+rel)
		case "sqlalchemy":
			addFramework(seen, "SQLAlchemy", cleanVersion(version), "found in "+rel)
		}
	}
}

func parsePyProjectFrameworks(root, rel string, seen map[string]Framework) {
	content, err := readLimitedFile(filepath.Join(root, rel), maxConfigReadBytes)
	if err != nil {
		return
	}

	lower := strings.ToLower(content)
	matchers := map[string]string{
		"django":     "Django",
		"flask":      "Flask",
		"fastapi":    "FastAPI",
		"sqlalchemy": "SQLAlchemy",
	}

	for key, name := range matchers {
		if strings.Contains(lower, key) {
			addFramework(seen, name, "", "found in "+rel)
		}
	}
}

func parseGemfileFrameworks(root, rel string, seen map[string]Framework) {
	content, err := readLimitedFile(filepath.Join(root, rel), maxConfigReadBytes)
	if err != nil {
		return
	}

	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		lower := strings.ToLower(trimmed)

		if strings.Contains(lower, "gem 'rails'") || strings.Contains(lower, "gem \"rails\"") {
			addFramework(seen, "Rails", parseGemVersion(trimmed), "found in "+rel)
		}
		if strings.Contains(lower, "gem 'sinatra'") || strings.Contains(lower, "gem \"sinatra\"") {
			addFramework(seen, "Sinatra", parseGemVersion(trimmed), "found in "+rel)
		}
	}
}

func addFramework(seen map[string]Framework, name, version, evidence string) {
	key := strings.ToLower(name)
	existing, ok := seen[key]
	if !ok {
		seen[key] = Framework{Name: name, Version: version, Evidence: evidence}
		return
	}

	if existing.Version == "" && version != "" {
		existing.Version = version
	}
	if existing.Evidence == "" && evidence != "" {
		existing.Evidence = evidence
	}
	seen[key] = existing
}

func cleanVersion(raw string) string {
	v := strings.TrimSpace(raw)
	v = strings.Trim(v, "\"'")
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimLeft(v, "^~>=< ")
	v = strings.TrimSpace(v)

	if idx := strings.IndexAny(v, " ,)"); idx >= 0 {
		v = v[:idx]
	}
	return v
}

func parseTomlVersion(line string) string {
	if idx := strings.Index(line, "version"); idx >= 0 {
		rest := line[idx:]
		if quote := strings.IndexAny(rest, "\"'"); quote >= 0 {
			q := rest[quote]
			rest = rest[quote+1:]
			if end := strings.IndexByte(rest, q); end >= 0 {
				return cleanVersion(rest[:end])
			}
		}
	}

	if eq := strings.Index(line, "="); eq >= 0 {
		return cleanVersion(line[eq+1:])
	}

	return ""
}

func parsePythonPackage(line string) (string, string) {
	separators := []string{"==", ">=", "<=", "~=", "!="}
	for _, sep := range separators {
		if idx := strings.Index(line, sep); idx >= 0 {
			return strings.TrimSpace(line[:idx]), strings.TrimSpace(line[idx+len(sep):])
		}
	}

	if idx := strings.IndexAny(line, " ;["); idx >= 0 {
		return strings.TrimSpace(line[:idx]), ""
	}

	return strings.TrimSpace(line), ""
}

func parseGemVersion(line string) string {
	if idx := strings.Index(line, ","); idx < 0 {
		return ""
	}

	rest := strings.TrimSpace(line[strings.Index(line, ",")+1:])
	if rest == "" {
		return ""
	}

	quote := strings.IndexAny(rest, "\"'")
	if quote < 0 {
		return ""
	}
	q := rest[quote]
	rest = rest[quote+1:]
	end := strings.IndexByte(rest, q)
	if end < 0 {
		return ""
	}

	return cleanVersion(rest[:end])
}
