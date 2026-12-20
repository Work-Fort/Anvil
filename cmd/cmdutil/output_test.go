// SPDX-License-Identifier: Apache-2.0
package cmdutil

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
)

func TestWriteJSONKeepsHTMLCharacters(t *testing.T) {
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	if err := WriteJSON(cmd, map[string]string{"value": "<redacted> & more"}); err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"value\": \"<redacted> & more\"\n}\n"
	if out.String() != want {
		t.Errorf("WriteJSON wrote %q, want %q", out.String(), want)
	}
}
