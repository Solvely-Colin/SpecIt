package importer

import "github.com/Solvely-Colin/specit/internal/spec"

type AgentsImporter struct{}

func NewAgentsImporter() *AgentsImporter {
	return &AgentsImporter{}
}

func (i *AgentsImporter) Format() Format {
	return FormatAgentsMD
}

func (i *AgentsImporter) Name() string {
	return "AGENTS.md"
}

func (i *AgentsImporter) Import(content []byte) (*spec.Spec, error) {
	return importMarkdown(content, false)
}
