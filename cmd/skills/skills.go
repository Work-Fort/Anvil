// SPDX-License-Identifier: Apache-2.0

// Package skills prints the usage guides embedded in the binary.
package skills

import (
	"embed"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

//go:embed docs/*.md
var docs embed.FS

func read(name string) (string, error) {
	data, err := docs.ReadFile("docs/" + name + ".md")
	if err != nil {
		return "", fmt.Errorf("unknown skill %q (see: anvil skills list)", name)
	}
	return string(data), nil
}

// description returns the description line from a skill's front matter.
func description(content string) string {
	for _, line := range strings.Split(content, "\n") {
		if d, ok := strings.CutPrefix(line, "description: "); ok {
			return d
		}
	}
	return ""
}

func list(cmd *cobra.Command) error {
	entries, err := docs.ReadDir("docs")
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".md")
		content, err := read(name)
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\n", name, description(content))
	}
	return nil
}

func show(cmd *cobra.Command, name string) error {
	content, err := read(name)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(cmd.OutOrStdout(), content)
	return err
}

// NewSkillsCmd creates the skills command.
func NewSkillsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skills [name]",
		Short: "Print the embedded usage guides",
		Long:  `Print guides for using anvil from a shell. Read them at the start of a session.`,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return list(cmd)
			}
			return show(cmd, args[0])
		},
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List available skills",
		Args:  cobra.NoArgs,
		RunE:  func(cmd *cobra.Command, args []string) error { return list(cmd) },
	}, &cobra.Command{
		Use:   "show <name>",
		Short: "Print a skill",
		Args:  cobra.ExactArgs(1),
		RunE:  func(cmd *cobra.Command, args []string) error { return show(cmd, args[0]) },
	})
	return cmd
}
