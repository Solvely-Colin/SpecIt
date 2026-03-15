package importer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type DetectedSource struct {
	Format Format
	Path   string
}

func DetectConfigs(projectRoot string) []DetectedSource {
	sources := make([]DetectedSource, 0, 6)

	if pathIsFile(filepath.Join(projectRoot, "AGENTS.md")) {
		sources = append(sources, DetectedSource{Format: FormatAgentsMD, Path: filepath.Join(projectRoot, "AGENTS.md")})
	}
	if pathIsFile(filepath.Join(projectRoot, "CLAUDE.md")) {
		sources = append(sources, DetectedSource{Format: FormatClaudeMD, Path: filepath.Join(projectRoot, "CLAUDE.md")})
	}
	if pathIsFile(filepath.Join(projectRoot, ".cursorrules")) {
		sources = append(sources, DetectedSource{Format: FormatCursor, Path: filepath.Join(projectRoot, ".cursorrules")})
	} else if pathIsDir(filepath.Join(projectRoot, ".cursor", "rules")) {
		sources = append(sources, DetectedSource{Format: FormatCursor, Path: filepath.Join(projectRoot, ".cursor", "rules")})
	}
	if pathIsFile(filepath.Join(projectRoot, ".windsurfrules")) {
		sources = append(sources, DetectedSource{Format: FormatWindsurf, Path: filepath.Join(projectRoot, ".windsurfrules")})
	}
	if pathIsFile(filepath.Join(projectRoot, ".clinerules")) {
		sources = append(sources, DetectedSource{Format: FormatCline, Path: filepath.Join(projectRoot, ".clinerules")})
	}
	if pathIsFile(filepath.Join(projectRoot, "copilot-instructions.md")) {
		sources = append(sources, DetectedSource{Format: FormatCopilot, Path: filepath.Join(projectRoot, "copilot-instructions.md")})
	} else if pathIsFile(filepath.Join(projectRoot, ".github", "copilot-instructions.md")) {
		sources = append(sources, DetectedSource{Format: FormatCopilot, Path: filepath.Join(projectRoot, ".github", "copilot-instructions.md")})
	}

	return sources
}

func ResolveFrom(projectRoot string, from string) (DetectedSource, error) {
	normalized := strings.ToLower(strings.TrimSpace(from))
	switch normalized {
	case "agents", "agents.md", "agentsmd", "agent", "agents.md format":
		return DetectedSource{Format: FormatAgentsMD, Path: filepath.Join(projectRoot, "AGENTS.md")}, nil
	case "claude", "claude.md":
		return DetectedSource{Format: FormatClaudeMD, Path: filepath.Join(projectRoot, "CLAUDE.md")}, nil
	case "cursor", ".cursorrules", "cursorrules":
		if pathIsFile(filepath.Join(projectRoot, ".cursorrules")) {
			return DetectedSource{Format: FormatCursor, Path: filepath.Join(projectRoot, ".cursorrules")}, nil
		}
		return DetectedSource{Format: FormatCursor, Path: filepath.Join(projectRoot, ".cursor", "rules")}, nil
	case "windsurf", ".windsurfrules":
		if !pathIsFile(filepath.Join(projectRoot, ".windsurfrules")) {
			return DetectedSource{}, fmt.Errorf("source path does not exist: %s", filepath.Join(projectRoot, ".windsurfrules"))
		}
		return DetectedSource{Format: FormatWindsurf, Path: filepath.Join(projectRoot, ".windsurfrules")}, nil
	case "cline", ".clinerules":
		if !pathIsFile(filepath.Join(projectRoot, ".clinerules")) {
			return DetectedSource{}, fmt.Errorf("source path does not exist: %s", filepath.Join(projectRoot, ".clinerules"))
		}
		return DetectedSource{Format: FormatCline, Path: filepath.Join(projectRoot, ".clinerules")}, nil
	case "copilot", "copilot-instructions.md", "copilot instructions":
		if pathIsFile(filepath.Join(projectRoot, "copilot-instructions.md")) {
			return DetectedSource{Format: FormatCopilot, Path: filepath.Join(projectRoot, "copilot-instructions.md")}, nil
		}
		return DetectedSource{Format: FormatCopilot, Path: filepath.Join(projectRoot, ".github", "copilot-instructions.md")}, nil
	default:
		candidate := filepath.Join(projectRoot, from)
		if pathExists(candidate) {
			format, ok := DetectFormatFromPath(candidate)
			if !ok {
				return DetectedSource{}, fmt.Errorf("cannot infer format from %q", from)
			}
			return DetectedSource{Format: format, Path: candidate}, nil
		}
	}

	return DetectedSource{}, fmt.Errorf("unsupported --from value %q", from)
}

func DetectFormatFromPath(path string) (Format, bool) {
	base := strings.ToLower(filepath.Base(path))
	switch base {
	case "agents.md":
		return FormatAgentsMD, true
	case "claude.md":
		return FormatClaudeMD, true
	case ".cursorrules":
		return FormatCursor, true
	case ".windsurfrules":
		return FormatWindsurf, true
	case ".clinerules":
		return FormatCline, true
	case "copilot-instructions.md":
		return FormatCopilot, true
	}

	if strings.EqualFold(filepath.ToSlash(path), ".cursor/rules") || strings.HasSuffix(filepath.ToSlash(path), "/.cursor/rules") {
		return FormatCursor, true
	}

	if pathIsDir(path) && filepath.Base(path) == "rules" && filepath.Base(filepath.Dir(path)) == ".cursor" {
		return FormatCursor, true
	}

	return "", false
}

func pathExists(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink == 0
}

func pathIsFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink == 0 && !info.IsDir()
}

func pathIsDir(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink == 0 && info.IsDir()
}
