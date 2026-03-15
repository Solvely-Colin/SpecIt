package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/Solvely-Colin/specit/internal/auth"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage AI provider authentication",
	Long:  "Log in to AI providers (Claude, Copilot, Gemini, Codex) via OAuth so you can use your existing subscriptions without API keys.",
}

var authLoginCmd = &cobra.Command{
	Use:   "login [provider]",
	Short: "Authenticate with an AI provider via OAuth",
	Long: `Start an OAuth login flow for one of the supported providers.

Supported providers:
  anthropic        Claude Pro/Max (browser auth)
  github-copilot   GitHub Copilot (device code)
  google-gemini-cli   Google Gemini CLI (browser auth)
  openai-codex     OpenAI Codex/ChatGPT Plus (browser auth)

If no provider is specified, you'll be shown a list to choose from.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		allProviders := auth.AllProviders()

		var provider auth.OAuthProvider
		if len(args) == 1 {
			id := auth.ProviderID(args[0])
			for _, p := range allProviders {
				if p.ID() == id {
					provider = p
					break
				}
			}
			if provider == nil {
				return fmt.Errorf("unknown provider %q; run 'specit auth login' to see options", args[0])
			}
		} else {
			fmt.Println("Available providers:")
			for i, p := range allProviders {
				fmt.Printf("  %d. %s (%s)\n", i+1, p.DisplayName(), p.ID())
			}
			fmt.Print("\nEnter number (1-", len(allProviders), "): ")

			var choice int
			if _, err := fmt.Fscan(os.Stdin, &choice); err != nil {
				return fmt.Errorf("invalid input: %w", err)
			}
			if choice < 1 || choice > len(allProviders) {
				return fmt.Errorf("invalid choice %d", choice)
			}
			provider = allProviders[choice-1]
		}

		fmt.Printf("\n  Starting %s login...\n", provider.DisplayName())

		result, err := provider.Login()
		if err != nil {
			return fmt.Errorf("%s login failed: %w", provider.DisplayName(), err)
		}

		store, err := auth.NewStore()
		if err != nil {
			return fmt.Errorf("open credential store: %w", err)
		}

		if result.BaseURL != "" {
			result.Credential.BaseURL = result.BaseURL
		}

		if err := store.Save(result.ProviderID, result.Credential); err != nil {
			return fmt.Errorf("save credentials: %w", err)
		}

		fmt.Printf("\n  ✓ Logged in to %s. Credentials saved.\n", provider.DisplayName())
		return nil
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout [provider]",
	Short: "Remove stored credentials for a provider",
	Long:  "Removes the OAuth tokens for the specified provider from ~/.config/specit/auth.json.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := auth.ProviderID(args[0])

		store, err := auth.NewStore()
		if err != nil {
			return fmt.Errorf("open credential store: %w", err)
		}

		cred, err := store.Load(id)
		if err != nil {
			return fmt.Errorf("load credentials: %w", err)
		}
		if cred == nil {
			return fmt.Errorf("no credentials stored for %q", id)
		}

		if err := store.Delete(id); err != nil {
			return fmt.Errorf("delete credentials: %w", err)
		}

		fmt.Printf("✓ Removed credentials for %s.\n", id)
		return nil
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show authentication status for all providers",
	Long:  "Lists all OAuth providers and whether you have valid, expired, or no credentials stored.",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := auth.NewStore()
		if err != nil {
			return fmt.Errorf("open credential store: %w", err)
		}

		creds, err := store.ListAll()
		if err != nil {
			return fmt.Errorf("list credentials: %w", err)
		}

		allProviders := auth.AllProviders()

		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "PROVIDER\tSTATUS\tEXPIRES")
		fmt.Fprintln(w, "--------\t------\t-------")

		for _, p := range allProviders {
			cred, ok := creds[p.ID()]
			if !ok {
				fmt.Fprintf(w, "%s\tnot logged in\t-\n", p.DisplayName())
				continue
			}

			if cred.IsExpired() {
				status := "expired (no refresh token)"
				if cred.Refresh != "" {
					status = "expired (has refresh token)"
				}
				fmt.Fprintf(w, "%s\t%s\t%s\n", p.DisplayName(), status, time.UnixMilli(cred.Expires).Format(time.RFC3339))
			} else {
				fmt.Fprintf(w, "%s\t✓ authenticated\t%s\n",
					p.DisplayName(),
					time.UnixMilli(cred.Expires).Format(time.RFC3339),
				)
			}
		}

		return w.Flush()
	},
}

func init() {
	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authLogoutCmd)
	authCmd.AddCommand(authStatusCmd)
	rootCmd.AddCommand(authCmd)
}
