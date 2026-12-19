// SPDX-License-Identifier: Apache-2.0
package signing

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestRemoveKeyByID(t *testing.T) {
	dir := t.TempDir()
	viper.Set("signing.key.location", dir)
	t.Cleanup(func() { viper.Set("signing.key.location", nil) })

	if err := RemoveKeyByID("DEADBEEF"); err == nil {
		t.Fatal("expected an error when no key exists")
	}

	info, err := GenerateKey(GenerateKeyOptions{
		Name: "Test", Email: "test@example.invalid", Expiry: "0",
		SkipBackup: true, OutputDir: dir,
	})
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	pub := filepath.Join(dir, "signing-key.asc")

	if err := RemoveKeyByID(""); err == nil {
		t.Fatal("expected an error for an empty key ID")
	}
	if err := RemoveKeyByID("DEADBEEFDEADBEEF"); err == nil {
		t.Fatal("expected an error for a non-matching key ID")
	}
	if _, err := os.Stat(pub); err != nil {
		t.Fatalf("key must survive a non-matching ID: %v", err)
	}

	if err := RemoveKeyByID("0x" + info.Fingerprint); err != nil {
		t.Fatalf("RemoveKeyByID(fingerprint): %v", err)
	}
	if _, err := os.Stat(pub); !os.IsNotExist(err) {
		t.Fatalf("key should be removed, stat err = %v", err)
	}
}
