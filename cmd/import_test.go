package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateImportOutputPathRejectsSymlink(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target.spec")
	if err := os.WriteFile(target, []byte("version: \"1.0\"\n"), 0o644); err != nil {
		t.Fatalf("write target: %v", err)
	}

	link := filepath.Join(root, "link.spec")
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("symlink output: %v", err)
	}

	if err := validateImportOutputPath(link); err == nil {
		t.Fatal("expected symlink output path to be rejected")
	}
}
