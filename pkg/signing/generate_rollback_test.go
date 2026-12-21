// SPDX-License-Identifier: Apache-2.0
package signing

import (
	"os"
	"path/filepath"
	"testing"
)

// TestGenerateKey_NoHalfWrittenKeyOnFailure verifies that when GenerateKey
// fails after writing the private key, the private key is removed again.
func TestGenerateKey_NoHalfWrittenKeyOnFailure(t *testing.T) {
	dir := t.TempDir()
	// A directory where the public key goes makes saving it fail, after the
	// private key has been written.
	pub := filepath.Join(dir, "signing-key.asc")
	if err := os.Mkdir(pub, 0755); err != nil {
		t.Fatal(err)
	}

	_, err := GenerateKey(GenerateKeyOptions{
		Name: "Test", Email: "test@example.invalid", Expiry: "0",
		SkipBackup: true, OutputDir: dir,
	})
	if err == nil {
		t.Fatal("expected GenerateKey to fail")
	}

	priv := filepath.Join(dir, "signing-key-private.asc")
	if _, err := os.Stat(priv); !os.IsNotExist(err) {
		t.Errorf("private key left behind after failure, stat err = %v", err)
	}
	if info, err := os.Stat(pub); err != nil || !info.IsDir() {
		t.Errorf("pre-existing %s must be left alone, stat err = %v", pub, err)
	}
}
