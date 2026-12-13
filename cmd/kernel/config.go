// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"fmt"
	"strings"

	"github.com/Work-Fort/Anvil/cmd/cmdutil"
	"github.com/Work-Fort/Anvil/pkg/kconfig"
	"github.com/spf13/cobra"
)

func optionName(name string) string {
	return strings.TrimPrefix(name, "CONFIG_")
}

// newConfigCmd creates the commands that inspect and edit kernel .config files.
func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect and edit kernel .config files",
	}
	cmd.AddCommand(newConfigGetCmd(), newConfigSetCmd(), newConfigListCmd(), newConfigDiffCmd())
	return cmd
}

func newConfigGetCmd() *cobra.Command {
	var outputJSON bool
	cmd := &cobra.Command{
		Use:   "get <file> <option>",
		Short: "Get a CONFIG_* option",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := kconfig.ParseFile(args[0])
			if err != nil {
				return err
			}
			name := optionName(args[1])
			value, found := cfg.Get(name)
			if outputJSON {
				return cmdutil.WriteJSON(cmd, map[string]any{"option": "CONFIG_" + name, "value": value, "found": found})
			}
			if !found {
				return fmt.Errorf("CONFIG_%s not found in %s", name, args[0])
			}
			fmt.Fprintln(cmd.OutOrStdout(), value)
			return nil
		},
	}
	cmdutil.JSONFlag(cmd, &outputJSON)
	return cmd
}

func newConfigSetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set <file> <option> <value>",
		Short: "Set a CONFIG_* option (y, n, or a string or integer value)",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := kconfig.ParseFile(args[0])
			if err != nil {
				return err
			}
			if err := cfg.Set(optionName(args[1]), args[2]); err != nil {
				return err
			}
			if err := cfg.WriteFile(args[0]); err != nil {
				return fmt.Errorf("failed to write config: %w", err)
			}
			return nil
		},
	}
}

func newConfigListCmd() *cobra.Command {
	var (
		filter     string
		outputJSON bool
	)
	cmd := &cobra.Command{
		Use:   "list <file>",
		Short: "List CONFIG_* options",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := kconfig.ParseFile(args[0])
			if err != nil {
				return err
			}
			options := cfg.List(filter)
			if outputJSON {
				items := make([]map[string]string, len(options))
				for i, o := range options {
					items[i] = map[string]string{"option": "CONFIG_" + o.Name, "value": o.Value}
				}
				return cmdutil.WriteJSON(cmd, map[string]any{"count": len(items), "options": items})
			}
			for _, o := range options {
				fmt.Fprintf(cmd.OutOrStdout(), "CONFIG_%s=%s\n", o.Name, o.Value)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&filter, "filter", "", "Only options whose name contains this (case-insensitive)")
	cmdutil.JSONFlag(cmd, &outputJSON)
	return cmd
}

func newConfigDiffCmd() *cobra.Command {
	var outputJSON bool
	cmd := &cobra.Command{
		Use:   "diff <file-a> <file-b>",
		Short: "Show differences between two .config files",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := kconfig.ParseFile(args[0])
			if err != nil {
				return err
			}
			b, err := kconfig.ParseFile(args[1])
			if err != nil {
				return err
			}
			entries := kconfig.Diff(a, b)
			if outputJSON {
				items := make([]map[string]string, len(entries))
				for i, e := range entries {
					items[i] = map[string]string{"option": "CONFIG_" + e.Name, "type": string(e.Type), "value_a": e.ValueA, "value_b": e.ValueB}
				}
				return cmdutil.WriteJSON(cmd, map[string]any{"count": len(items), "changes": items})
			}
			for _, e := range entries {
				fmt.Fprintf(cmd.OutOrStdout(), "%s CONFIG_%s: %q -> %q\n", e.Type, e.Name, e.ValueA, e.ValueB)
			}
			return nil
		},
	}
	cmdutil.JSONFlag(cmd, &outputJSON)
	return cmd
}
