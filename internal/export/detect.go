package export

import (
	"os"
	"path/filepath"

	"github.com/Solvely-Colin/specit/internal/planning"
)

func DetectTools(projectRoot string) []Format {
	formats := make([]Format, 0, 3)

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
