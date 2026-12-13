// SPDX-License-Identifier: Apache-2.0
package firecracker

import (
	"fmt"

	"github.com/Work-Fort/Anvil/cmd/cmdutil"
	"github.com/Work-Fort/Anvil/pkg/config"
	"github.com/Work-Fort/Anvil/pkg/firecracker"
	"github.com/Work-Fort/Anvil/pkg/github"
	"github.com/spf13/cobra"
)

func newVersionsCmd() *cobra.Command {
	var outputJSON bool

	cmd := &cobra.Command{
		Use:   "versions",
		Short: "Show available Firecracker versions",
		Long:  `Show the latest available Firecracker versions from GitHub releases.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// If terminal is interactive, show TUI selector
			if !outputJSON && cmdutil.IsInteractive() {
				return cmdutil.ShowVersionSelector("firecracker")
			}

			client := github.NewClient(config.GetGitHubToken(), config.GitHubAPI)
			versions, err := firecracker.ShowVersions(client, config.GlobalPaths)
			if err != nil {
				return err
			}
			if outputJSON {
				return cmdutil.WriteJSON(cmd, map[string]any{"count": len(versions), "versions": cmdutil.List(versions)})
			}

			theme := config.CurrentTheme
			titleStyle := theme.InfoStyle().Bold(true)
			defaultMarkerStyle := theme.SuccessStyle()
			installedMarkerStyle := theme.InfoStyle()
			versionStyle := theme.InfoStyle()
			subtleStyle := theme.SubtleStyle()

			fmt.Println()
			fmt.Printf("%s %s\n", titleStyle.Render("Available Firecracker versions"), subtleStyle.Render("(latest 10)"))
			fmt.Println()

			if len(versions) == 0 {
				fmt.Println(subtleStyle.Render("  No Firecracker releases found"))
				fmt.Println()
				fmt.Println(subtleStyle.Render("This is unexpected - check your network connection or GitHub API access."))
				return nil
			}

			for _, v := range versions {
				if v.IsDefault {
					fmt.Printf("  %s %s\n",
						defaultMarkerStyle.Render("·"),
						versionStyle.Render(v.Version))
				} else if v.IsInstalled {
					fmt.Printf("  %s %s\n",
						installedMarkerStyle.Render("-"),
						versionStyle.Render(v.Version))
				} else {
					fmt.Printf("    %s\n", versionStyle.Render(v.Version))
				}
			}

			fmt.Println()
			fmt.Println(subtleStyle.Render("Legend: · default  - installed"))
			fmt.Println()
			fmt.Println(subtleStyle.Render("Download with:"))
			fmt.Println(subtleStyle.Render("  anvil download firecracker <version>"))

			return nil
		},
	}
	cmdutil.JSONFlag(cmd, &outputJSON)
	return cmd
}
