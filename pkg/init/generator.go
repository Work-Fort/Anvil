// SPDX-License-Identifier: Apache-2.0
package init

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/Work-Fort/Anvil/configs"
)

// GenerateRepoFiles creates all repository files atomically.
// It returns a list of created files on success, or rolls back all changes on error.
func GenerateRepoFiles(settings InitSettings) ([]string, error) {
	var createdItems []string // Track files and directories for rollback

	// Helper function to track created items
	trackCreated := func(path string) {
		createdItems = append(createdItems, path)
	}

	// Rollback function to clean up on error
	rollback := func() {
		// Delete in reverse order
		for i := len(createdItems) - 1; i >= 0; i-- {
			os.RemoveAll(createdItems[i])
		}
	}

	// Create directories
	dirs := []string{
		"configs",
		"keys",
		"keys/history",
	}

	for _, dir := range dirs {
		// Only track directories created here, so a rollback never
		// removes a directory (and the files in it) that already existed.
		_, statErr := os.Stat(dir)
		if err := os.MkdirAll(dir, 0755); err != nil {
			rollback()
			return nil, fmt.Errorf("failed to create directory %s (rolled back): %w", dir, err)
		}
		if os.IsNotExist(statErr) {
			trackCreated(dir)
		}
	}

	// Generate anvil.yaml from template
	tmpl, err := template.New("repo").Parse(RepoConfigTemplate)
	if err != nil {
		rollback()
		return nil, fmt.Errorf("failed to parse repo config template (rolled back): %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, settings); err != nil {
		rollback()
		return nil, fmt.Errorf("failed to execute repo config template (rolled back): %w", err)
	}

	// Write anvil.yaml
	repoConfigPath := "anvil.yaml"
	if err := os.WriteFile(repoConfigPath, buf.Bytes(), 0644); err != nil {
		rollback()
		return nil, fmt.Errorf("failed to write %s (rolled back): %w", repoConfigPath, err)
	}
	trackCreated(repoConfigPath)

	// Write .gitignore (templated so archive location is included)
	gitignorePath := ".gitignore"
	gitignoreTmpl, err := template.New("gitignore").Parse(GitignoreTemplate)
	if err != nil {
		rollback()
		return nil, fmt.Errorf("failed to parse gitignore template (rolled back): %w", err)
	}
	buf.Reset()
	if err := gitignoreTmpl.Execute(&buf, settings); err != nil {
		rollback()
		return nil, fmt.Errorf("failed to execute gitignore template (rolled back): %w", err)
	}
	if err := os.WriteFile(gitignorePath, buf.Bytes(), 0644); err != nil {
		rollback()
		return nil, fmt.Errorf("failed to write %s (rolled back): %w", gitignorePath, err)
	}
	trackCreated(gitignorePath)

	files := []string{repoConfigPath, gitignorePath}

	// Write the kernel configs anvil itself builds with. They boot in
	// Firecracker as is. Existing files are kept so a user's own
	// configuration is never overwritten.
	kernelConfigs := []struct {
		path    string
		content []byte
	}{
		{filepath.Join("configs", "kernel-x86_64.config"), configs.MicroVMX86_64},
		{filepath.Join("configs", "kernel-aarch64.config"), configs.MicroVMAarch64},
	}

	for _, kc := range kernelConfigs {
		created, err := writeFileIfAbsent(kc.path, kc.content)
		if err != nil {
			rollback()
			return nil, fmt.Errorf("failed to write %s (rolled back): %w", kc.path, err)
		}
		if created {
			trackCreated(kc.path)
			files = append(files, kc.path)
		}
	}

	// Return only the files (not directories) that were created
	return files, nil
}

// writeFileIfAbsent writes content to path unless path already exists.
// It reports whether the file was created.
func writeFileIfAbsent(path string, content []byte) (bool, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if os.IsExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := f.Write(content); err != nil {
		f.Close()
		os.Remove(path)
		return false, err
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return false, err
	}
	return true, nil
}
