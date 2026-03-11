// Package export defines the interface for generating tool-specific config files from a .spec.
package export

import (
	"github.com/Solvely-Colin/specit/internal/spec"
)

// Format identifies an export target format.
type Format string

const (
	FormatAgentsMD Format = "agents.md"
	FormatClaudeMD Format = "claude"
	FormatCursor   Format = "cursor"
	FormatWindsurf Format = "windsurf"
	FormatCline    Format = "cline"
	FormatCopilot  Format = "copilot"
	FormatSpecIt   Format = "specit"
	FormatGSD      Format = "gsd"
	FormatGSD2     Format = "gsd-2"
)

// Result is the output of an export operation.
type Result struct {
	Format Format
	// Files maps relative file path → content.
	// Most exporters produce one file; Cursor produces multiple .mdc files.
	Files map[string]string
}

// Exporter converts a .spec into a tool-specific configuration.
type Exporter interface {
	// Format returns which format this exporter targets.
	Format() Format
	// Name returns a human-readable name (e.g., "AGENTS.md").
	Name() string
	// Export generates the tool-specific config files from a spec.
	Export(s *spec.Spec) (*Result, error)
}

// Registry holds all available exporters.
type Registry struct {
	exporters map[Format]Exporter
}

// NewRegistry creates an empty exporter registry.
func NewRegistry() *Registry {
	return &Registry{
		exporters: make(map[Format]Exporter),
	}
}

// Register adds an exporter to the registry.
func (r *Registry) Register(e Exporter) {
	r.exporters[e.Format()] = e
}

// Get returns an exporter by format, or nil if not found.
func (r *Registry) Get(f Format) Exporter {
	return r.exporters[f]
}

// All returns all registered exporters.
func (r *Registry) All() []Exporter {
	out := make([]Exporter, 0, len(r.exporters))
	for _, e := range r.exporters {
		out = append(out, e)
	}
	return out
}

// Formats returns all registered format names.
func (r *Registry) Formats() []Format {
	out := make([]Format, 0, len(r.exporters))
	for f := range r.exporters {
		out = append(out, f)
	}
	return out
}
