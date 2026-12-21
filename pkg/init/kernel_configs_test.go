// SPDX-License-Identifier: Apache-2.0
package init

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Work-Fort/Anvil/configs"
)

func testSettings() InitSettings {
	return InitSettings{
		KeyName:       "Test Key",
		KeyEmail:      "test@example.com",
		KeyExpiry:     "1y",
		KeyFormat:     "armored",
		HistoryFormat: "armored",
	}
}

// chdirTemp switches to a fresh temp directory for the duration of the test.
func chdirTemp(t *testing.T) {
	t.Helper()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })
}

func TestGenerateRepoFiles_KernelConfigsAreBootable(t *testing.T) {
	chdirTemp(t)

	if _, err := GenerateRepoFiles(testSettings()); err != nil {
		t.Fatalf("GenerateRepoFiles failed: %v", err)
	}

	want := map[string][]byte{
		"configs/kernel-x86_64.config":  configs.MicroVMX86_64,
		"configs/kernel-aarch64.config": configs.MicroVMAarch64,
	}
	required := []string{
		"CONFIG_VIRTIO_MMIO=y",
		"CONFIG_VIRTIO_BLK=y",
		"CONFIG_EXT4_FS=y",
	}

	for path, embedded := range want {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		for _, opt := range required {
			if !slices.ContainsFunc(bytes.Split(got, []byte("\n")), func(l []byte) bool { return string(l) == opt }) {
				t.Errorf("%s: missing line %q", path, opt)
			}
		}
		if !bytes.Equal(got, embedded) {
			t.Errorf("%s does not match the embedded config byte for byte (got %d bytes, want %d)",
				path, len(got), len(embedded))
		}
	}
}

func TestGenerateRepoFiles_KeepsExistingKernelConfigs(t *testing.T) {
	chdirTemp(t)

	if err := os.MkdirAll("configs", 0755); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join("configs", "kernel-x86_64.config")
	custom := []byte("# my own config\nCONFIG_FOO=y\n")
	if err := os.WriteFile(existing, custom, 0644); err != nil {
		t.Fatal(err)
	}

	files, err := GenerateRepoFiles(testSettings())
	if err != nil {
		t.Fatalf("GenerateRepoFiles failed: %v", err)
	}

	got, err := os.ReadFile(existing)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, custom) {
		t.Errorf("existing %s was overwritten:\n%s", existing, got)
	}
	if slices.Contains(files, existing) {
		t.Errorf("existing %s reported as created: %v", existing, files)
	}

	// The missing one is still written.
	other := filepath.Join("configs", "kernel-aarch64.config")
	got, err = os.ReadFile(other)
	if err != nil {
		t.Fatalf("read %s: %v", other, err)
	}
	if !bytes.Equal(got, configs.MicroVMAarch64) {
		t.Errorf("%s does not match the embedded config", other)
	}
	if !slices.Contains(files, other) {
		t.Errorf("%s not reported as created: %v", other, files)
	}
}

func TestGenerateRepoFiles_RollbackKeepsExistingFiles(t *testing.T) {
	chdirTemp(t)

	// A pre-existing configs/ directory holding a user's config.
	if err := os.MkdirAll("configs", 0755); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join("configs", "kernel-x86_64.config")
	custom := []byte("CONFIG_FOO=y\n")
	if err := os.WriteFile(existing, custom, 0644); err != nil {
		t.Fatal(err)
	}
	// Force a failure after configs/ is handled: keys exists as a file.
	if err := os.WriteFile("keys", []byte("conflict"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := GenerateRepoFiles(testSettings()); err == nil {
		t.Fatal("expected GenerateRepoFiles to fail")
	}

	got, err := os.ReadFile(existing)
	if err != nil {
		t.Fatalf("rollback removed pre-existing %s: %v", existing, err)
	}
	if !bytes.Equal(got, custom) {
		t.Errorf("rollback changed pre-existing %s", existing)
	}
	if _, err := os.Stat("keys"); err != nil {
		t.Errorf("rollback removed pre-existing keys file: %v", err)
	}
}
