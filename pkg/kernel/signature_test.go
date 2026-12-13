// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSignedContent(t *testing.T) {
	if _, err := exec.LookPath("gpg"); err != nil {
		t.Skip("gpg not installed")
	}
	// gpg-agent sockets need a short path
	home, err := os.MkdirTemp("", "gpg")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = exec.Command("gpgconf", "--homedir", home, "--kill", "all").Run()
		_ = os.RemoveAll(home)
	})
	t.Setenv("GNUPGHOME", home)

	gpg := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("gpg", append([]string{"--batch", "--pinentry-mode", "loopback", "--passphrase", ""}, args...)...).Output()
		if err != nil {
			t.Fatalf("gpg %v: %v", args, err)
		}
		return string(out)
	}
	gpg("--quick-generate-key", "test@example.invalid", "ed25519", "sign", "never")

	var fingerprint string
	for _, line := range strings.Split(gpg("--with-colons", "--list-keys"), "\n") {
		if fields := strings.Split(line, ":"); fields[0] == "fpr" && len(fields) > 9 {
			fingerprint = fields[9]
			break
		}
	}

	plain := filepath.Join(home, "sums")
	signed := plain + ".asc"
	if err := os.WriteFile(plain, []byte("abc  linux-1.2.3.tar.xz\n"), 0600); err != nil {
		t.Fatal(err)
	}
	gpg("--output", signed, "--clearsign", plain)
	data, err := os.ReadFile(signed)
	if err != nil {
		t.Fatal(err)
	}
	// Text outside the signed block must not be returned
	if err := os.WriteFile(signed, append([]byte("bad  linux-1.2.3.tar.xz\n"), data...), 0600); err != nil {
		t.Fatal(err)
	}

	content, err := signedContent(signed, fingerprint)
	if err == nil && strings.Contains(string(content), "bad") {
		t.Errorf("unsigned text returned: %q", content)
	}
	if err != nil {
		t.Logf("file with unsigned text rejected: %v", err)
	}

	if err := os.WriteFile(signed, data, 0600); err != nil {
		t.Fatal(err)
	}
	content, err = signedContent(signed, fingerprint)
	if err != nil || string(content) != "abc  linux-1.2.3.tar.xz\n" {
		t.Errorf("got %q, %v", content, err)
	}
	if _, err := signedContent(signed, strings.Repeat("0", 40)); err == nil {
		t.Error("expected a signature by another key to be rejected")
	}
}
