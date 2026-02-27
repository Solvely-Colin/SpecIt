package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Solvely-Colin/specit/internal/plugin"
)

var pluginCmd = &cobra.Command{
	Use:   "plugin",
	Short: "Manage SpecIt plugins",
}

var pluginAddCmd = &cobra.Command{
	Use:   "add <repo-url>",
	Short: "Install a plugin from git",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := plugin.Install(args[0]); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Installed plugin from %s\n", args[0])
		return nil
	},
}

var pluginRemoveCmd = &cobra.Command{
	Use:   "remove <name>",
	Short: "Remove an installed plugin",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := plugin.Remove(args[0]); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Removed plugin %s\n", args[0])
		return nil
	},
}

var pluginListCmd = &cobra.Command{
	Use:   "list",
	Short: "List installed plugins",
	RunE: func(cmd *cobra.Command, args []string) error {
		installed, err := plugin.List()
		if err != nil {
			return err
		}
		if len(installed) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "No plugins installed")
			return nil
		}
		for _, item := range installed {
			fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\n", item.Manifest.Name, item.Manifest.Version, item.InstallDir)
		}
		return nil
	},
}

func init() {
	pluginCmd.AddCommand(pluginAddCmd)
	pluginCmd.AddCommand(pluginRemoveCmd)
	pluginCmd.AddCommand(pluginListCmd)
	rootCmd.AddCommand(pluginCmd)
}
