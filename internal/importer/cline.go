package importer

import "github.com/Solvely-Colin/specit/internal/spec"

type ClineImporter struct{}

func NewClineImporter() *ClineImporter {
	return &ClineImporter{}
}

func (i *ClineImporter) Format() Format {
	return FormatCline
}

func (i *ClineImporter) Name() string {
	return ".clinerules"
}

func (i *ClineImporter) Import(content []byte) (*spec.Spec, error) {
	return importMarkdown(content, false)
}
