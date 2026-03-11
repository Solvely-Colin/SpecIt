package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/Solvely-Colin/specit/internal/ui"
)

var initForce bool
var initDemo bool

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Start an interactive interview to create a .spec file",
	Long:  "Launches the SpecIt TUI - an AI-powered interview that helps you define your project.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !initForce {
			if _, err := os.Stat(".spec"); err == nil {
				return fmt.Errorf(".spec already exists; rerun with --force to overwrite")
			} else if !os.IsNotExist(err) {
				return fmt.Errorf("check existing .spec: %w", err)
			}
		}

		if initDemo {
			if os.Getenv("SPECIT_AUTO_INTERVIEW") == "" {
				_ = os.Setenv("SPECIT_AUTO_INTERVIEW", "1")
			}
			if os.Getenv("SPECIT_OFFLINE_DEMO") == "" {
				_ = os.Setenv("SPECIT_OFFLINE_DEMO", "1")
			}
			if os.Getenv("OPENAI_API_KEY") == "" {
				_ = os.Setenv("OPENAI_API_KEY", "sk-demo-key-not-real")
			}
		}

		return ui.RunApp()
	},
}

func init() {
	initCmd.Flags().BoolVar(&initForce, "force", false, "Overwrite existing .spec without warning")
	initCmd.Flags().BoolVar(&initDemo, "demo", false, "Run in automated TUI demo mode for recordings")
	rootCmd.AddCommand(initCmd)
}
