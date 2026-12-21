// SPDX-License-Identifier: Apache-2.0
package init

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"testing"
)

func gitignoreSettings() InitSettings {
	s := testSettings()
	s.ArchiveLocation = "archive"
	return s
}

const wantGitignore = `# Kernel build artifacts
build/
vmlinux*
Image*
*.tar.xz
*.tar.gz

# Local archives
archive/
`

func TestGenerateRepoFiles_CreatesGitignore(t *testing.T) {
	chdirTemp(t)

	files, err := GenerateRepoFiles(gitignoreSettings())
	if err != nil {
		t.Fatalf("GenerateRepoFiles failed: %v", err)
	}

	got, err := os.ReadFile(".gitignore")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != wantGitignore {
		t.Errorf(".gitignore content:\n%s\nwant:\n%s", got, wantGitignore)
	}
	if !slices.Contains(files, ".gitignore") {
		t.Errorf(".gitignore not reported as created: %v", files)
	}
}

func TestGenerateRepoFiles_AppendsToExistingGitignore(t *testing.T) {
	chdirTemp(t)

	// No trailing newline, to check one is added before the entries.
	original := "node_modules/\n# my notes\n*.log"
	if err := os.WriteFile(".gitignore", []byte(original), 0644); err != nil {
		t.Fatal(err)
	}

	files, err := GenerateRepoFiles(gitignoreSettings())
	if err != nil {
		t.Fatalf("GenerateRepoFiles failed: %v", err)
	}

	got, err := os.ReadFile(".gitignore")
	if err != nil {
		t.Fatal(err)
	}
	want := original + "\nbuild/\nvmlinux*\nImage*\n*.tar.xz\n*.tar.gz\narchive/\n"
	if string(got) != want {
		t.Errorf(".gitignore content:\n%q\nwant:\n%q", got, want)
	}
	if slices.Contains(files, ".gitignore") {
		t.Errorf("existing .gitignore reported as created: %v", files)
	}
}

func TestGenerateRepoFiles_AppendsOnlyMissingGitignoreEntries(t *testing.T) {
	chdirTemp(t)

	original := "build/\n*.tar.gz\n"
	if err := os.WriteFile(".gitignore", []byte(original), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := GenerateRepoFiles(gitignoreSettings()); err != nil {
		t.Fatalf("GenerateRepoFiles failed: %v", err)
	}

	got, err := os.ReadFile(".gitignore")
	if err != nil {
		t.Fatal(err)
	}
	want := original + "vmlinux*\nImage*\n*.tar.xz\narchive/\n"
	if string(got) != want {
		t.Errorf(".gitignore content:\n%q\nwant:\n%q", got, want)
	}
}

func TestGenerateRepoFiles_KeepsCompleteGitignore(t *testing.T) {
	chdirTemp(t)

	// Every entry is present, in a different order and without the
	// template's comments.
	original := []byte("archive/\n*.tar.gz\n*.tar.xz\nImage*\nvmlinux*\nbuild/\nother\n")
	if err := os.WriteFile(".gitignore", original, 0644); err != nil {
		t.Fatal(err)
	}

	files, err := GenerateRepoFiles(gitignoreSettings())
	if err != nil {
		t.Fatalf("GenerateRepoFiles failed: %v", err)
	}

	got, err := os.ReadFile(".gitignore")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, original) {
		t.Errorf(".gitignore changed:\n%q\nwant:\n%q", got, original)
	}
	if slices.Contains(files, ".gitignore") {
		t.Errorf("existing .gitignore reported as created: %v", files)
	}
}

func TestGenerateRepoFiles_RollbackRestoresGitignore(t *testing.T) {
	chdirTemp(t)

	original := []byte("node_modules/\n")
	if err := os.WriteFile(".gitignore", original, 0644); err != nil {
		t.Fatal(err)
	}

	// Fail on the kernel configs, which are written after .gitignore.
	orig := writeKernelConfig
	writeKernelConfig = func(string, []byte) (bool, error) {
		return false, errors.New("simulated failure")
	}
	t.Cleanup(func() { writeKernelConfig = orig })

	if _, err := GenerateRepoFiles(gitignoreSettings()); err == nil {
		t.Fatal("expected GenerateRepoFiles to fail")
	}

	got, err := os.ReadFile(".gitignore")
	if err != nil {
		t.Fatalf("rollback removed pre-existing .gitignore: %v", err)
	}
	if !bytes.Equal(got, original) {
		t.Errorf("rollback did not restore .gitignore:\n%q\nwant:\n%q", got, original)
	}
	if _, err := os.Stat("anvil.yaml"); !os.IsNotExist(err) {
		t.Errorf("anvil.yaml not rolled back: %v", err)
	}
}

func TestGenerateRepoFiles_RollbackRemovesCreatedGitignore(t *testing.T) {
	chdirTemp(t)

	orig := writeKernelConfig
	writeKernelConfig = func(string, []byte) (bool, error) {
		return false, errors.New("simulated failure")
	}
	t.Cleanup(func() { writeKernelConfig = orig })

	if _, err := GenerateRepoFiles(gitignoreSettings()); err == nil {
		t.Fatal("expected GenerateRepoFiles to fail")
	}

	if _, err := os.Stat(".gitignore"); !os.IsNotExist(err) {
		t.Errorf(".gitignore created by init not rolled back: %v", err)
	}
}
