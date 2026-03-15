package importer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectConfigsIgnoresDirectoryShapedWindsurfAndClineSources(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".windsurfrules"), 0o755); err != nil {
		t.Fatalf("mkdir .windsurfrules: %v", err)
	}
	if err := os.Mkdir(filepath.Join(root, ".clinerules"), 0o755); err != nil {
		t.Fatalf("mkdir .clinerules: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("write AGENTS.md: %v", err)
	}

	sources := DetectConfigs(root)
	if len(sources) != 1 {
		t.Fatalf("expected only AGENTS.md to be detected, got %+v", sources)
	}
	if sources[0].Format != FormatAgentsMD {
		t.Fatalf("expected AGENTS.md format, got %s", sources[0].Format)
	}
}

func TestResolveFromRejectsDirectoryShapedWindsurfSource(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".windsurfrules"), 0o755); err != nil {
		t.Fatalf("mkdir .windsurfrules: %v", err)
	}

	_, err := ResolveFrom(root, "windsurf")
	if err == nil {
		t.Fatal("expected windsurf directory source to be rejected")
	}
}
