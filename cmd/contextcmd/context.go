// SPDX-License-Identifier: Apache-2.0
package contextcmd

import (
	"fmt"
	"os"

	"github.com/Work-Fort/Anvil/cmd/cmdutil"
	"github.com/Work-Fort/Anvil/pkg/config"
	"github.com/spf13/cobra"
)

// NewContextCmd creates the context command.
func NewContextCmd(version string) *cobra.Command {
	var outputJSON bool
	cmd := &cobra.Command{
		Use:   "context",
		Short: "Show the mode and directories anvil is using",
		Long: `Show whether anvil is in repo mode (an anvil.yaml in the working
directory) or user mode, and the directories it resolves to.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			mode := "user"
			if config.IsRepoMode() {
				mode = "repo"
			}
			if version == "" {
				version = "dev"
			}
			p := config.GlobalPaths
			paths := map[string]string{
				"data_dir":         p.DataDir,
				"cache_dir":        p.CacheDir,
				"config_dir":       p.ConfigDir,
				"bin_dir":          p.BinDir,
				"kernels_dir":      p.KernelsDir,
				"firecracker_dir":  p.FirecrackerDir,
				"kernel_build_dir": p.KernelBuildDir,
				"keys_dir":         p.KeysDir,
			}
			if outputJSON {
				return cmdutil.WriteJSON(cmd, map[string]any{"version": version, "mode": mode, "cwd": cwd, "paths": paths})
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "version: %s\nmode: %s\ncwd: %s\n", version, mode, cwd)
			for _, k := range []string{"data_dir", "cache_dir", "config_dir", "bin_dir", "kernels_dir", "firecracker_dir", "kernel_build_dir", "keys_dir"} {
				fmt.Fprintf(out, "%s: %s\n", k, paths[k])
			}
			return nil
		},
	}
	cmdutil.JSONFlag(cmd, &outputJSON)
	return cmd
}
