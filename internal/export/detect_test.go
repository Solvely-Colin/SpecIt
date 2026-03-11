package export

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectToolsFindsPlanningBundlesFromRegistry(t *testing.T) {
	root := t.TempDir()

	for _, dir := range []string{".specit", ".planning", ".gsd"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}

	formats := DetectTools(root)
	seen := map[Format]bool{}
	for _, format := range formats {
		seen[format] = true
	}

	for _, expected := range []Format{FormatSpecIt, FormatGSD, FormatGSD2} {
		if !seen[expected] {
			t.Fatalf("expected %s in detected formats, got %v", expected, formats)
		}
	}
}
