package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "specit",
	Short: "The intuitive project spec",
	Long:  "SpecIt — AI-powered TUI that interviews you about your project and generates a universal .spec file for any AI coding tool.",
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
