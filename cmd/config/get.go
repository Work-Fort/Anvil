// SPDX-License-Identifier: Apache-2.0
package config

import (
	"fmt"

	"github.com/Work-Fort/Anvil/cmd/cmdutil"

	"github.com/Work-Fort/Anvil/pkg/config"
	"github.com/spf13/cobra"
)

func newGetCmd() *cobra.Command {
	var outputJSON bool
	var showSecrets bool

	cmd := &cobra.Command{
		Use:   "get [key]",
		Short: "Get configuration value",
		Long: `Get a configuration value and show its source.

The source indicates where the value comes from in precedence order:
  - ENV: Environment variable (ANVIL_*)
  - Local: Local config file (./anvil.yaml)
  - User: User config file (~/.config/anvil/config.yaml)
  - Default: Built-in default value`,
		Args: cobra.ExactArgs(1),
		Example: `  # Get a configuration value
  anvil config get use-tui

  # Get nested value
  anvil config get firecracker.version

  # Output shows value and source:
  # use-tui = true (from ENV: ANVIL_USE_TUI)
  # log-level = debug (from ./anvil.yaml)
  # github-token = <redacted> (from ~/.config/anvil/config.yaml)
  # default-arch = x86_64 (default)`,
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]

			// Call business logic
			configValue, err := config.GetConfigValue(key)
			if err != nil {
				return err
			}
			if !showSecrets {
				redacted := configValue.Redacted()
				configValue = &redacted
			}
			if outputJSON {
				return cmdutil.WriteJSON(cmd, map[string]any{"key": configValue.Key, "value": configValue.Value, "source": configValue.Source})
			}

			// Display value with source
			fmt.Printf("%s = %v (%s)\n", configValue.Key, configValue.Value, configValue.Source)

			return nil
		},
	}

	cmdutil.JSONFlag(cmd, &outputJSON)
	cmd.Flags().BoolVar(&showSecrets, "show-secrets", false, "Show secret values (such as github-token) instead of redacting them")
	return cmd
}
