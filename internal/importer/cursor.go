package importer

import "github.com/Solvely-Colin/specit/internal/spec"

type CursorImporter struct{}

func NewCursorImporter() *CursorImporter {
	return &CursorImporter{}
}

func (i *CursorImporter) Format() Format {
	return FormatCursor
}

func (i *CursorImporter) Name() string {
	return "Cursor Rules"
}

func (i *CursorImporter) Import(content []byte) (*spec.Spec, error) {
	return importMarkdown(content, true)
}
