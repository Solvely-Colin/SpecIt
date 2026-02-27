package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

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
		s, err := spec.Load(exportFile)
		if err != nil {
			return err
		}

		registry := export.DefaultRegistry()
		formats := make([]export.Format, 0)

		if exportFormat != "" {
			formats = append(formats, export.Format(exportFormat))
		} else {
			formats = export.DetectTools(".")
			if len(formats) == 0 {
				return fmt.Errorf("no supported tools detected; use --format to choose one explicitly")
			}
		}

		generated := make([]string, 0)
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
				outPath := filepath.Join(exportOutputDir, relPath)
				if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
					return fmt.Errorf("create output dir for %q: %w", outPath, err)
				}
				if err := os.WriteFile(outPath, []byte(content), 0o644); err != nil {
					return fmt.Errorf("write %q: %w", outPath, err)
				}
				generated = append(generated, relPath)
			}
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
	exportCmd.Flags().StringVar(&exportFormat, "format", "", "Target export format (agents.md, claude, cursor, windsurf, cline, copilot)")
	exportCmd.Flags().StringVar(&exportOutputDir, "output-dir", ".", "Output directory for generated files")
	rootCmd.AddCommand(exportCmd)
}
