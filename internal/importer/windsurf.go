package importer

import "github.com/Solvely-Colin/specit/internal/spec"

type WindsurfImporter struct{}

func NewWindsurfImporter() *WindsurfImporter {
	return &WindsurfImporter{}
}

func (i *WindsurfImporter) Format() Format {
	return FormatWindsurf
}

func (i *WindsurfImporter) Name() string {
	return ".windsurfrules"
}

func (i *WindsurfImporter) Import(content []byte) (*spec.Spec, error) {
	return importMarkdown(content, false)
}
