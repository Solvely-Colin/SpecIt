package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Solvely-Colin/specit/internal/diff"
	"github.com/Solvely-Colin/specit/internal/spec"
)

var (
	diffFile      string
	diffUpdate    bool
	diffThreshold int
)

var diffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Compare current codebase against .spec stack",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := spec.Load(diffFile)
		if err != nil {
			return err
		}

		projectRoot, err := projectRootFromSpecPath(diffFile)
		if err != nil {
			return fmt.Errorf("resolve project root from --file path: %w", err)
		}

		report, err := diff.Analyze(s, projectRoot)
		if err != nil {
			return err
		}
		report.SetThreshold(diffThreshold)

		fmt.Fprintln(cmd.OutOrStdout(), report.Format())

		if diffUpdate && len(report.Items) > 0 {
			applyDriftToSpec(s, report)
			if err := s.Save(diffFile); err != nil {
				return fmt.Errorf("save updated spec: %w", err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Updated %s with %d drift item(s).\n", diffFile, len(report.Items))
		}

		return nil
	},
}

func init() {
	diffCmd.Flags().StringVar(&diffFile, "file", ".spec", "Path to .spec file")
	diffCmd.Flags().BoolVar(&diffUpdate, "update", false, "Apply detected stack drift into the spec file")
	diffCmd.Flags().IntVar(&diffThreshold, "threshold", 3, "Drift item threshold to trigger warning")
	rootCmd.AddCommand(diffCmd)
}

func applyDriftToSpec(s *spec.Spec, report *diff.DriftReport) {
	if s.Stack == nil {
		s.Stack = &spec.Stack{}
	}

	for _, item := range report.Items {
		value := strings.TrimSpace(item.Current)
		if value == "" {
			continue
		}

		switch item.Category {
		case "language":
			s.Stack.Languages = appendIfMissing(s.Stack.Languages, value)
		case "framework":
			s.Stack.Frameworks = appendIfMissing(s.Stack.Frameworks, value)
		case "database":
			s.Stack.Databases = appendIfMissing(s.Stack.Databases, value)
		}
	}
}

func appendIfMissing(values []string, value string) []string {
	for _, existing := range values {
		if strings.EqualFold(strings.TrimSpace(existing), value) {
			return values
		}
	}
	return append(values, value)
}
