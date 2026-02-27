package importer

import "github.com/Solvely-Colin/specit/internal/spec"

type ClaudeImporter struct{}

func NewClaudeImporter() *ClaudeImporter {
	return &ClaudeImporter{}
}

func (i *ClaudeImporter) Format() Format {
	return FormatClaudeMD
}

func (i *ClaudeImporter) Name() string {
	return "CLAUDE.md"
}

func (i *ClaudeImporter) Import(content []byte) (*spec.Spec, error) {
	return importMarkdown(content, false)
}
