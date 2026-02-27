package importer

import "github.com/Solvely-Colin/specit/internal/spec"

type Format string

const (
	FormatAgentsMD Format = "agents.md"
	FormatClaudeMD Format = "claude"
	FormatCursor   Format = "cursor"
	FormatWindsurf Format = "windsurf"
	FormatCline    Format = "cline"
	FormatCopilot  Format = "copilot"
)

type Importer interface {
	Format() Format
	Name() string
	Import(content []byte) (*spec.Spec, error)
}

type Registry struct {
	importers map[Format]Importer
}

func NewRegistry() *Registry {
	return &Registry{importers: make(map[Format]Importer)}
}

func (r *Registry) Register(i Importer) {
	r.importers[i.Format()] = i
}

func (r *Registry) Get(f Format) Importer {
	return r.importers[f]
}

func (r *Registry) Formats() []Format {
	formats := make([]Format, 0, len(r.importers))
	for f := range r.importers {
		formats = append(formats, f)
	}
	return formats
}
