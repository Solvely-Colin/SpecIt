package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportUsesSpecDirectoryForAutoDetection(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "project")
	if err := os.MkdirAll(filepath.Join(projectDir, ".planning"), 0o755); err != nil {
		t.Fatalf("mkdir .planning: %v", err)
	}

	specPath := filepath.Join(projectDir, "sample.spec")
	specBody := "version: \"1.0\"\nproject:\n  name: Demo\n  description: Demo app\n"
	if err := os.WriteFile(specPath, []byte(specBody), 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	prevFile, prevFormat, prevOutput := exportFile, exportFormat, exportOutputDir
	exportFile = specPath
	exportFormat = ""
	exportOutputDir = projectDir
	t.Cleanup(func() {
		exportFile = prevFile
		exportFormat = prevFormat
		exportOutputDir = prevOutput
	})

	var out bytes.Buffer
	exportCmd.SetOut(&out)
	exportCmd.SetErr(&out)

	if err := exportCmd.RunE(exportCmd, nil); err != nil {
		t.Fatalf("export command failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(projectDir, ".planning", "PROJECT.md")); err != nil {
		t.Fatalf("expected .planning export output: %v", err)
	}
	if !strings.Contains(out.String(), ".planning/PROJECT.md") {
		t.Fatalf("expected generated output list to mention .planning/PROJECT.md, got %q", out.String())
	}
}
