package importer

import "github.com/Solvely-Colin/specit/internal/spec"

type CopilotImporter struct{}

func NewCopilotImporter() *CopilotImporter {
	return &CopilotImporter{}
}

func (i *CopilotImporter) Format() Format {
	return FormatCopilot
}

func (i *CopilotImporter) Name() string {
	return "copilot-instructions.md"
}

func (i *CopilotImporter) Import(content []byte) (*spec.Spec, error) {
	return importMarkdown(content, false)
}
