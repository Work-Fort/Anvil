// SPDX-License-Identifier: Apache-2.0
package doctor

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Work-Fort/Anvil/pkg/kernel"
	"github.com/Work-Fort/Anvil/pkg/rootfs"
	"github.com/spf13/cobra"
)

type check struct {
	Ready   bool     `json:"ready"`
	Missing []string `json:"missing"`
}

type report struct {
	Arch   string `json:"arch"`
	Kernel check  `json:"kernel_build"`
	Rootfs check  `json:"rootfs"`
}

// NewDoctorCmd creates the doctor command.
func NewDoctorCmd() *cobra.Command {
	var (
		arch       string
		outputJSON bool
	)

	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check that the host has the tools anvil needs",
		Long: `Check for the programs needed to build kernels and create root filesystems.

Exits non-zero if anything is missing.`,
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if arch == "" {
				arch = kernel.HostArch()
			}
			if arch != "x86_64" && arch != "aarch64" {
				return fmt.Errorf("unsupported architecture: %s (supported: x86_64, aarch64)", arch)
			}

			_, missingKernel := kernel.CheckTools(arch)
			r := report{
				Arch:   arch,
				Kernel: check{Ready: len(missingKernel) == 0, Missing: append([]string{}, missingKernel...)},
				Rootfs: check{Ready: true, Missing: []string{}},
			}
			if _, err := rootfs.CheckDependencies(); err != nil {
				r.Rootfs = check{Missing: strings.Split(err.Error(), "\n")}
			}

			out := cmd.OutOrStdout()
			if outputJSON {
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				if err := enc.Encode(r); err != nil {
					return err
				}
			} else {
				for _, c := range []struct {
					name string
					check
				}{{"kernel build (" + arch + ")", r.Kernel}, {"rootfs creation", r.Rootfs}} {
					if c.Ready {
						fmt.Fprintf(out, "ok       %s\n", c.name)
					} else {
						fmt.Fprintf(out, "missing  %s: %s\n", c.name, strings.Join(c.Missing, ", "))
					}
				}
			}

			if !r.Kernel.Ready || !r.Rootfs.Ready {
				return fmt.Errorf("required tools are missing")
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&arch, "arch", "a", "", "Kernel target architecture: x86_64 or aarch64 (default: host)")
	cmd.Flags().BoolVar(&outputJSON, "json", false, "Output result as JSON")
	return cmd
}
