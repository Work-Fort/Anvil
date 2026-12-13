// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"fmt"

	"github.com/Work-Fort/Anvil/cmd/cmdutil"
	"github.com/Work-Fort/Anvil/pkg/config"
	"github.com/Work-Fort/Anvil/pkg/kernel"
	"github.com/spf13/cobra"
)

func newInstallCmd() *cobra.Command {
	var (
		arch       string
		setDefault bool
		outputJSON bool
	)
	cmd := &cobra.Command{
		Use:   "install <version>",
		Short: "Install a kernel from the build cache",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if arch == "" {
				arch = kernel.HostArch()
			}
			stats, err := kernel.CachedBuild(args[0], arch, config.GlobalPaths)
			if err != nil {
				return err
			}
			path, err := kernel.InstallBuiltKernel(stats, setDefault, config.GlobalPaths)
			if err != nil {
				return err
			}
			if outputJSON {
				return cmdutil.WriteJSON(cmd, map[string]any{"version": args[0], "arch": arch, "install_path": path, "set_default": setDefault})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Installed %s (%s) to %s\n", args[0], arch, path)
			return nil
		},
	}
	cmd.Flags().StringVarP(&arch, "arch", "a", "", "Architecture: x86_64 or aarch64 (default: host)")
	cmd.Flags().BoolVar(&setDefault, "set-default", true, "Make this the default kernel")
	cmdutil.JSONFlag(cmd, &outputJSON)
	return cmd
}

func newInfoCmd() *cobra.Command {
	var outputJSON bool
	cmd := &cobra.Command{
		Use:   "info <version>",
		Short: "Show details of an installed kernel",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			kernels, _, err := kernel.List(config.GlobalPaths)
			if err != nil {
				return err
			}
			for _, k := range kernels {
				if k.Version != args[0] {
					continue
				}
				if outputJSON {
					return cmdutil.WriteJSON(cmd, k)
				}
				fmt.Fprintf(cmd.OutOrStdout(), "version: %s\ndefault: %v\npath: %s\nfiles: %v\n", k.Version, k.IsDefault, k.Path, k.Files)
				return nil
			}
			return fmt.Errorf("kernel version %s not found", args[0])
		},
	}
	cmdutil.JSONFlag(cmd, &outputJSON)
	return cmd
}
