package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Solvely-Colin/specit/internal/export"
	"github.com/Solvely-Colin/specit/internal/spec"
)

var (
	exportFile      string
	exportFormat    string
	exportOutputDir string
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Generate tool config files from a .spec",
	RunE: func(cmd *cobra.Command, args []string) error {
		specPath, err := filepath.Abs(exportFile)
		if err != nil {
			return fmt.Errorf("resolve spec path: %w", err)
		}

		outputRoot, err := filepath.Abs(exportOutputDir)
		if err != nil {
			return fmt.Errorf("resolve output directory: %w", err)
		}
		if err := ensureOutputRoot(outputRoot); err != nil {
			return err
		}

		s, err := spec.Load(specPath)
		if err != nil {
			return err
		}

		registry := export.DefaultRegistry()
		formats := make([]export.Format, 0)

		if exportFormat != "" {
			formats = append(formats, export.Format(exportFormat))
		} else {
			formats = export.DetectTools(filepath.Dir(specPath))
			if len(formats) == 0 {
				return fmt.Errorf("no supported tools detected; use --format to choose one explicitly")
			}
		}

		type generatedFile struct {
			relPath string
			content string
		}
		pendingWrites := make([]generatedFile, 0)

		for _, format := range formats {
			exporter := registry.Get(format)
			if exporter == nil {
				return fmt.Errorf("unsupported export format: %s", format)
			}

			result, err := exporter.Export(s)
			if err != nil {
				return fmt.Errorf("export %s: %w", format, err)
			}

			for relPath, content := range result.Files {
				cleanedRelPath, err := sanitizeRelativeExportPath(relPath)
				if err != nil {
					return fmt.Errorf("invalid export file path %q from %s: %w", relPath, format, err)
				}
				if _, err := joinUnderRoot(outputRoot, cleanedRelPath); err != nil {
					return fmt.Errorf("invalid export file path %q from %s: %w", relPath, format, err)
				}
				pendingWrites = append(pendingWrites, generatedFile{relPath: cleanedRelPath, content: content})
			}
		}

		sort.SliceStable(pendingWrites, func(i, j int) bool {
			return pendingWrites[i].relPath < pendingWrites[j].relPath
		})

		generated := make([]string, 0, len(pendingWrites))
		for _, file := range pendingWrites {
			outPath, err := joinUnderRoot(outputRoot, file.relPath)
			if err != nil {
				return fmt.Errorf("resolve output path for %q: %w", file.relPath, err)
			}
			outDir := filepath.Dir(outPath)
			if err := ensureNoSymlinkComponents(outputRoot, outDir); err != nil {
				return fmt.Errorf("unsafe output path for %q: %w", file.relPath, err)
			}
			if err := os.MkdirAll(outDir, 0o755); err != nil {
				return fmt.Errorf("create output dir for %q: %w", outPath, err)
			}
			if err := ensureNoSymlinkComponents(outputRoot, outDir); err != nil {
				return fmt.Errorf("unsafe output path for %q: %w", file.relPath, err)
			}
			if err := writeFileAtomicNoSymlink(outPath, []byte(file.content), 0o644); err != nil {
				return fmt.Errorf("write %q: %w", outPath, err)
			}
			generated = append(generated, file.relPath)
		}

		sort.Strings(generated)
		for _, file := range generated {
			fmt.Fprintf(cmd.OutOrStdout(), "✓ Generated %s\n", file)
		}

		return nil
	},
}

func init() {
	exportCmd.Flags().StringVar(&exportFile, "file", ".spec", "Path to .spec file")
	exportCmd.Flags().StringVar(&exportFormat, "format", "", "Target export format (specit, gsd, gsd-2)")
	exportCmd.Flags().StringVar(&exportOutputDir, "output-dir", ".", "Output directory for generated files")
	rootCmd.AddCommand(exportCmd)
}

func ensureOutputRoot(root string) error {
	info, err := os.Lstat(root)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(root, 0o755); err != nil {
				return fmt.Errorf("create output directory %q: %w", root, err)
			}
			return nil
		}
		return fmt.Errorf("stat output directory %q: %w", root, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("output directory %q must not be a symlink", root)
	}
	if !info.IsDir() {
		return fmt.Errorf("output path %q is not a directory", root)
	}
	return nil
}

func sanitizeRelativeExportPath(path string) (string, error) {
	cleaned := filepath.Clean(strings.TrimSpace(path))
	if cleaned == "" || cleaned == "." {
		return "", fmt.Errorf("path is empty")
	}
	if filepath.IsAbs(cleaned) {
		return "", fmt.Errorf("path must be relative")
	}
	if cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path must stay within output directory")
	}
	return cleaned, nil
}

func joinUnderRoot(root, rel string) (string, error) {
	path := filepath.Join(root, rel)
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path escapes output directory")
	}
	return path, nil
}

func ensureNoSymlinkComponents(root, target string) error {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return err
	}
	if rel == "." {
		return nil
	}

	current := root
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		if part == "" || part == "." {
			continue
		}
		current = filepath.Join(current, part)

		info, err := os.Lstat(current)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("component %q is a symlink", current)
		}
		if !info.IsDir() {
			return fmt.Errorf("component %q is not a directory", current)
		}
	}
	return nil
}

func writeFileAtomicNoSymlink(path string, data []byte, perm os.FileMode) (err error) {
	if info, statErr := os.Lstat(path); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to write through symlink")
		}
	} else if !os.IsNotExist(statErr) {
		return statErr
	}

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".specit-export-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() {
		if err != nil {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err = tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmpPath, path); err != nil {
		return err
	}
	return nil
}
