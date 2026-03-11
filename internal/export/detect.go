package export

import (
	"os"
	"path/filepath"

	"github.com/Solvely-Colin/specit/internal/planning"
)

func DetectTools(projectRoot string) []Format {
	formats := make([]Format, 0, 6)

	if pathIsDir(filepath.Join(projectRoot, ".cursor")) {
		formats = append(formats, FormatCursor)
	}
	if pathIsFile(filepath.Join(projectRoot, "CLAUDE.md")) {
		formats = append(formats, FormatClaudeMD)
	}
	if pathIsFile(filepath.Join(projectRoot, "AGENTS.md")) {
		formats = append(formats, FormatAgentsMD)
	}
	if pathExists(filepath.Join(projectRoot, ".windsurfrules")) {
		formats = append(formats, FormatWindsurf)
	}
	if pathExists(filepath.Join(projectRoot, ".clinerules")) {
		formats = append(formats, FormatCline)
	}
	if pathIsFile(filepath.Join(projectRoot, ".github", "copilot-instructions.md")) {
		formats = append(formats, FormatCopilot)
	}

	for _, framework := range planning.ExportableFrameworks() {
		if framework.Export == nil || framework.Export.Root == "" || framework.Export.Format == "" {
			continue
		}
		if pathIsDir(filepath.Join(projectRoot, framework.Export.Root)) {
			formats = append(formats, Format(framework.Export.Format))
		}
	}

	return formats
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func pathIsFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func pathIsDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
