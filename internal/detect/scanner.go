package detect

import (
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const maxConfigReadBytes int64 = 1 << 20

var skipDirs = map[string]struct{}{
	".git":         {},
	"node_modules": {},
	"vendor":       {},
	"__pycache__":  {},
	".next":        {},
	"dist":         {},
	"build":        {},
	"bin":          {},
	".venv":        {},
}

var languageByExtension = map[string]string{
	".go":    "Go",
	".ts":    "TypeScript",
	".tsx":   "TypeScript",
	".js":    "JavaScript",
	".jsx":   "JavaScript",
	".py":    "Python",
	".rs":    "Rust",
	".rb":    "Ruby",
	".java":  "Java",
	".swift": "Swift",
	".kt":    "Kotlin",
	".cs":    "C#",
	".php":   "PHP",
}

type scanState struct {
	files         []string
	fileCount     int
	totalCode     int
	hasTests      bool
	languageCount map[string]int
	dirCodeCount  map[string]int
}

func (d *Detector) Scan() (*DetectedStack, error) {
	state, err := d.walkProject()
	if err != nil {
		return nil, err
	}

	ds := &DetectedStack{
		FileCount:      state.fileCount,
		HasTests:       state.hasTests,
		DirStructure:   inferDirStructure(state.dirCodeCount, state.totalCode),
		PackageManager: detectPackageManager(state.files),
	}

	ds.Languages = buildLanguageSummary(state.languageCount, state.totalCode)

	frameworks, hasCI, hasDocker := detectFrameworks(d.root, state.files)
	ds.Frameworks = frameworks
	ds.HasCI = hasCI
	ds.HasDocker = hasDocker

	ds.Databases = detectDatabases(d.root, state.files)

	return ds, nil
}

func (d *Detector) walkProject() (*scanState, error) {
	state := &scanState{
		languageCount: make(map[string]int),
		dirCodeCount:  make(map[string]int),
	}

	err := filepath.WalkDir(d.root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if os.IsPermission(walkErr) {
				if entry != nil && entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			return walkErr
		}

		if entry.IsDir() {
			if shouldSkipDir(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		if !entry.Type().IsRegular() {
			return nil
		}

		rel, relErr := filepath.Rel(d.root, path)
		if relErr != nil {
			return nil
		}

		rel = filepath.ToSlash(rel)
		state.fileCount++
		state.files = append(state.files, rel)

		lowerRel := strings.ToLower(rel)
		if isTestPath(lowerRel) {
			state.hasTests = true
		}

		ext := strings.ToLower(filepath.Ext(entry.Name()))
		lang, ok := languageByExtension[ext]
		if !ok {
			return nil
		}

		state.totalCode++
		state.languageCount[lang]++
		state.dirCodeCount[topLevelDir(rel)]++

		return nil
	})
	if err != nil {
		return nil, err
	}

	return state, nil
}

func shouldSkipDir(name string) bool {
	_, ok := skipDirs[name]
	return ok
}

func isTestPath(lowerPath string) bool {
	if strings.Contains(lowerPath, "/test/") || strings.Contains(lowerPath, "/tests/") {
		return true
	}
	base := filepath.Base(lowerPath)
	return strings.HasSuffix(base, "_test.go") ||
		strings.Contains(base, ".test.") ||
		strings.Contains(base, ".spec.")
}

func topLevelDir(rel string) string {
	parts := strings.SplitN(rel, "/", 2)
	if len(parts) == 0 || parts[0] == "" || parts[0] == "." {
		return "project root"
	}
	if len(parts) == 1 {
		return "project root"
	}
	return parts[0]
}

func buildLanguageSummary(counts map[string]int, total int) []Language {
	if total == 0 {
		return nil
	}

	languages := make([]Language, 0, len(counts))
	for name, count := range counts {
		confidence := math.Min(1.0, float64(count)/float64(total))
		languages = append(languages, Language{
			Name:       name,
			FileCount:  count,
			Confidence: confidence,
		})
	}

	sort.Slice(languages, func(i, j int) bool {
		if languages[i].FileCount == languages[j].FileCount {
			return languages[i].Name < languages[j].Name
		}
		return languages[i].FileCount > languages[j].FileCount
	})

	return languages
}

func inferDirStructure(dirCounts map[string]int, totalCode int) string {
	if totalCode == 0 {
		return "no recognizable source directories"
	}

	type dirStat struct {
		name  string
		count int
	}

	stats := make([]dirStat, 0, len(dirCounts))
	for name, count := range dirCounts {
		stats = append(stats, dirStat{name: name, count: count})
	}

	sort.Slice(stats, func(i, j int) bool {
		if stats[i].count == stats[j].count {
			return stats[i].name < stats[j].name
		}
		return stats[i].count > stats[j].count
	})

	mainDir := stats[0]
	if mainDir.name == "project root" {
		return "project root with " + strconv.Itoa(mainDir.count) + " files"
	}

	return mainDir.name + "/ with " + strconv.Itoa(mainDir.count) + " files"
}

func readLimitedFile(path string, limit int64) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, limit))
	if err != nil {
		return "", err
	}

	return string(content), nil
}
