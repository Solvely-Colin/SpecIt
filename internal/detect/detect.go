// Package detect identifies the technology stack of an existing codebase.
package detect

// DetectedStack holds what was found in the project directory.
type DetectedStack struct {
	Languages      []Language
	Frameworks     []Framework
	Databases      []string
	PackageManager string
	HasTests       bool
	HasCI          bool
	HasDocker      bool
	FileCount      int
	DirStructure   string // brief summary like "src/ with 47 files"
}

// Language is a detected programming language with confidence.
type Language struct {
	Name       string
	FileCount  int
	Confidence float64 // 0.0–1.0
}

// Framework is a detected framework with its source evidence.
type Framework struct {
	Name     string
	Version  string
	Evidence string // e.g., "found in package.json"
}

// Detector scans a project directory and returns what it finds.
type Detector struct {
	root string
}

// New creates a codebase detector for the given project root.
func New(root string) *Detector {
	return &Detector{root: root}
}
