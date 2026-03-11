package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Solvely-Colin/specit/internal/spec"
	"github.com/Solvely-Colin/specit/internal/validate"
)

var (
	validateFile string
	validateCI   bool
	validateJSON bool
)

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate a project against its .spec",
	RunE: func(cmd *cobra.Command, args []string) error {
		if validateCI && validateJSON {
			return fmt.Errorf("--ci and --json cannot be used together")
		}

		s, err := spec.Load(validateFile)
		if err != nil {
			return err
		}

		projectRoot, err := projectRootFromSpecPath(validateFile)
		if err != nil {
			return fmt.Errorf("resolve project root from --file path: %w", err)
		}

		engine := validate.DefaultEngine()
		report, err := engine.Validate(s, projectRoot)
		if err != nil {
			return err
		}

		if validateCI {
			fmt.Fprintln(cmd.OutOrStdout(), report.FormatCI())
			if !report.Passed {
				return errors.New("validation failed")
			}
			return nil
		}

		if validateJSON {
			out, err := report.FormatJSON()
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), string(out))
			if !report.Passed {
				return errors.New("validation failed")
			}
			return nil
		}

		fmt.Fprintln(cmd.OutOrStdout(), report.FormatHuman())
		if !report.Passed {
			return errors.New("validation failed")
		}

		return nil
	},
}

func init() {
	validateCmd.Flags().StringVar(&validateFile, "file", ".spec", "Path to .spec file")
	validateCmd.Flags().BoolVar(&validateCI, "ci", false, "CI output format with pass/fail semantics")
	validateCmd.Flags().BoolVar(&validateJSON, "json", false, "Emit JSON report")
	rootCmd.AddCommand(validateCmd)
}
