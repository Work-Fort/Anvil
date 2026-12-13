// SPDX-License-Identifier: Apache-2.0
package archive

import (
	"fmt"

	"github.com/Work-Fort/Anvil/cmd/cmdutil"
	"github.com/Work-Fort/Anvil/pkg/config"
	"github.com/Work-Fort/Anvil/pkg/kernel"
	"github.com/spf13/cobra"
)

func archiveDir() (string, error) {
	dir := config.GetKernelsArchiveLocation()
	if dir == "" {
		return "", fmt.Errorf("kernels.archive.location not configured")
	}
	return dir, nil
}

// NewArchiveCmd creates the archive command and its subcommands.
func NewArchiveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Manage archived kernels",
	}
	cmd.AddCommand(newAddCmd(), newListCmd(), newGetCmd())
	return cmd
}

func archFlag(cmd *cobra.Command, target *string, usage string) {
	cmd.Flags().StringVarP(target, "arch", "a", "", usage)
}

func newAddCmd() *cobra.Command {
	var arch, profile string
	cmd := &cobra.Command{
		Use:   "add <version>",
		Short: "Archive a kernel from the build cache",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if arch == "" {
				arch = kernel.HostArch()
			}
			dir, err := archiveDir()
			if err != nil {
				return err
			}
			stats, err := kernel.CachedBuild(args[0], arch, profile, config.GlobalPaths)
			if err != nil {
				return err
			}
			if err := kernel.ArchiveInstalledKernel(stats, dir); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Archived %s (%s) to %s\n", args[0], arch, dir)
			return nil
		},
	}
	archFlag(cmd, &arch, "Architecture: x86_64 or aarch64 (default: host)")
	cmd.Flags().StringVarP(&profile, "profile", "p", "", "Profile the kernel was built with")
	return cmd
}

func newListCmd() *cobra.Command {
	var (
		arch       string
		outputJSON bool
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List archived kernels",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := archiveDir()
			if err != nil {
				return err
			}
			entries, err := kernel.ArchiveList(arch, dir)
			if err != nil {
				return err
			}
			if outputJSON {
				return cmdutil.WriteJSON(cmd, map[string]any{"archives": cmdutil.List(entries), "count": len(entries)})
			}
			for _, e := range entries {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\n", e.Version, e.Arch, e.Path)
			}
			return nil
		},
	}
	archFlag(cmd, &arch, "Only this architecture")
	cmdutil.JSONFlag(cmd, &outputJSON)
	return cmd
}

func newGetCmd() *cobra.Command {
	var (
		arch       string
		outputJSON bool
	)
	cmd := &cobra.Command{
		Use:   "get <version>",
		Short: "Show details of an archived kernel",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if arch == "" {
				arch = kernel.HostArch()
			}
			dir, err := archiveDir()
			if err != nil {
				return err
			}
			d, err := kernel.ArchiveGet(args[0], arch, dir)
			if err != nil {
				return err
			}
			if outputJSON {
				return cmdutil.WriteJSON(cmd, d)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "version: %s\narch: %s\npath: %s\nsize: %d\n", d.Version, d.Arch, d.FullPath, d.Size)
			return nil
		},
	}
	archFlag(cmd, &arch, "Architecture: x86_64 or aarch64 (default: host)")
	cmdutil.JSONFlag(cmd, &outputJSON)
	return cmd
}
