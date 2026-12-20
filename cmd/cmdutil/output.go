// SPDX-License-Identifier: Apache-2.0
package cmdutil

import (
	"encoding/json"

	"github.com/spf13/cobra"
)

// JSONFlag adds the --json flag to cmd.
func JSONFlag(cmd *cobra.Command, target *bool) {
	cmd.Flags().BoolVar(target, "json", false, "Output result as JSON")
}

// WriteJSON writes v to the command's output as indented JSON. The characters
// <, > and & are kept readable instead of being escaped for HTML.
func WriteJSON(cmd *cobra.Command, v any) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// List returns items, or an empty slice, so that JSON shows [] rather than null.
func List[T any](items []T) []T {
	return append([]T{}, items...)
}
