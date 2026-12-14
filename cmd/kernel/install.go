// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"fmt"
	"path/filepath"

	"github.com/Work-Fort/Anvil/cmd/cmdutil"
	"github.com/Work-Fort/Anvil/pkg/config"
	"github.com/Work-Fort/Anvil/pkg/kernel"
	"github.com/spf13/cobra"
)

func newInstallCmd() *cobra.Command {
	var (
		arch       string
		setDefault bool
		profile    string
		outputJSON bool
	)
	cmd := &cobra.Command{
		Use:   "install <version>",
		Short: "Install a kernel from the build cache",
		Long: `Install a kernel from the build cache.

Each install gets its own timestamped name, such as 6.18.67-20261213T042147.
Use that name with "kernel info", "kernel set", "kernel remove" and
"firecracker test".`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if arch == "" {
				arch = kernel.HostArch()
			}
			stats, err := kernel.CachedBuild(args[0], arch, profile, config.GlobalPaths)
			if err != nil {
				return err
			}
			name, err := kernel.InstallBuiltKernel(stats, setDefault, config.GlobalPaths)
			if err != nil {
				return err
			}
			if outputJSON {
				return cmdutil.WriteJSON(cmd, map[string]any{
					"kernel_version":    args[0],
					"arch":              arch,
					"installed_version": name,
					"path":              filepath.Join(config.GlobalPaths.KernelsDir, name),
					"set_default":       setDefault,
				})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Installed %s (%s) as %s\n", args[0], arch, name)
			return nil
		},
	}
	cmd.Flags().StringVarP(&arch, "arch", "a", "", "Architecture: x86_64 or aarch64 (default: host)")
	cmd.Flags().BoolVar(&setDefault, "set-default", true, "Make this the default kernel")
	cmd.Flags().StringVarP(&profile, "profile", "p", "", "Profile the kernel was built with")
	cmdutil.JSONFlag(cmd, &outputJSON)
	return cmd
}

func newInfoCmd() *cobra.Command {
	var outputJSON bool
	cmd := &cobra.Command{
		Use:   "info <installed-version>",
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
