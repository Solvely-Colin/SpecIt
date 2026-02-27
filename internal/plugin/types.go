// Package plugin defines the plugin system for SpecIt.
// Plugins are external executables installed from git repos.
package plugin

// Type identifies what kind of plugin this is.
type Type string

const (
	TypeExporter  Type = "exporter"
	TypeValidator Type = "validator"
	TypeInterview Type = "interview"
	TypeTemplate  Type = "template"
	TypeAnalyzer  Type = "analyzer"
)

// Manifest describes a plugin's metadata (from plugin's manifest.yaml).
type Manifest struct {
	Name        string `yaml:"name" json:"name"`
	Version     string `yaml:"version" json:"version"`
	Description string `yaml:"description" json:"description"`
	Type        Type   `yaml:"type" json:"type"`
	Author      string `yaml:"author,omitempty" json:"author,omitempty"`
	Repository  string `yaml:"repository,omitempty" json:"repository,omitempty"`
	Binary      string `yaml:"binary,omitempty" json:"binary,omitempty"`
}

// InstalledPlugin tracks a locally installed plugin.
type InstalledPlugin struct {
	Manifest   Manifest `json:"manifest"`
	InstallDir string   `json:"install_dir"`
	BinaryPath string   `json:"binary_path"`
}
