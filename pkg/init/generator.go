// SPDX-License-Identifier: Apache-2.0
package init

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/Work-Fort/Anvil/configs"
)

// GenerateRepoFiles creates all repository files atomically.
// It returns a list of created files on success, or rolls back all changes on error.
func GenerateRepoFiles(settings InitSettings) ([]string, error) {
	files, _, err := GenerateRepoFilesWithUndo(settings)
	return files, err
}

// GenerateRepoFilesWithUndo is GenerateRepoFiles that also returns an undo
// function. Calling undo after a later step fails puts the repository back
// as it was: files and directories created here are removed and an appended
// .gitignore gets its original content back. On error the changes are
// already rolled back and undo is nil.
func GenerateRepoFilesWithUndo(settings InitSettings) (files []string, undo func(), err error) {
	var steps []func() // Steps that reverse each change, for rollback

	// trackCreated records a file or directory created here, removed on rollback.
	trackCreated := func(path string) {
		steps = append(steps, func() { os.RemoveAll(path) })
	}

	// trackRestore records an existing file that was changed here; rollback
	// writes its original content back.
	trackRestore := func(path string, original []byte) {
		steps = append(steps, func() { os.WriteFile(path, original, 0644) })
	}

	// Rollback function to clean up on error
	rollback := func() {
		// Undo in reverse order
		for i := len(steps) - 1; i >= 0; i-- {
			steps[i]()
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
			return nil, nil, fmt.Errorf("failed to create directory %s (rolled back): %w", dir, err)
		}
		if os.IsNotExist(statErr) {
			trackCreated(dir)
		}
	}

	// Generate anvil.yaml from template
	tmpl, err := template.New("repo").Parse(RepoConfigTemplate)
	if err != nil {
		rollback()
		return nil, nil, fmt.Errorf("failed to parse repo config template (rolled back): %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, settings); err != nil {
		rollback()
		return nil, nil, fmt.Errorf("failed to execute repo config template (rolled back): %w", err)
	}

	// Write anvil.yaml
	repoConfigPath := "anvil.yaml"
	if err := os.WriteFile(repoConfigPath, buf.Bytes(), 0644); err != nil {
		rollback()
		return nil, nil, fmt.Errorf("failed to write %s (rolled back): %w", repoConfigPath, err)
	}
	trackCreated(repoConfigPath)

	// Write .gitignore (templated so archive location is included). An
	// existing .gitignore is kept and only the missing entries are added.
	gitignorePath := ".gitignore"
	gitignoreTmpl, err := template.New("gitignore").Parse(GitignoreTemplate)
	if err != nil {
		rollback()
		return nil, nil, fmt.Errorf("failed to parse gitignore template (rolled back): %w", err)
	}
	buf.Reset()
	if err := gitignoreTmpl.Execute(&buf, settings); err != nil {
		rollback()
		return nil, nil, fmt.Errorf("failed to execute gitignore template (rolled back): %w", err)
	}
	gitignoreCreated, original, err := writeGitignore(gitignorePath, buf.Bytes())
	if err != nil {
		rollback()
		return nil, nil, fmt.Errorf("failed to write %s (rolled back): %w", gitignorePath, err)
	}

	files = []string{repoConfigPath}
	switch {
	case gitignoreCreated:
		trackCreated(gitignorePath)
		files = append(files, gitignorePath)
	case original != nil:
		// Appended to an existing .gitignore: restore it on rollback.
		trackRestore(gitignorePath, original)
	}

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
		created, err := writeKernelConfig(kc.path, kc.content)
		if err != nil {
			rollback()
			return nil, nil, fmt.Errorf("failed to write %s (rolled back): %w", kc.path, err)
		}
		if created {
			trackCreated(kc.path)
			files = append(files, kc.path)
		}
	}

	// Return only the files (not directories) that were created
	return files, rollback, nil
}

// writeKernelConfig writes a kernel config. Tests replace it to make init
// fail after the other files have been written.
var writeKernelConfig = writeFileIfAbsent

// writeGitignore creates path with content, or, if path exists, appends the
// entries of content (lines that are not blank or comments) missing from it.
// It reports whether the file was created and, if an existing file was
// changed, its original content. An existing file that already has every
// entry is left untouched, and both return values are false and nil.
func writeGitignore(path string, content []byte) (created bool, original []byte, err error) {
	existing, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		created, err := writeFileIfAbsent(path, content)
		if err == nil && !created {
			return false, nil, fmt.Errorf("%s appeared while writing it", path)
		}
		return created, nil, err
	}
	if err != nil {
		return false, nil, err
	}

	have := make(map[string]bool)
	for _, line := range strings.Split(string(existing), "\n") {
		have[strings.TrimSpace(line)] = true
	}
	var missing []string
	for _, line := range strings.Split(string(content), "\n") {
		entry := strings.TrimSpace(line)
		if entry == "" || strings.HasPrefix(entry, "#") || have[entry] {
			continue
		}
		have[entry] = true
		missing = append(missing, entry)
	}
	if len(missing) == 0 {
		return false, nil, nil
	}

	var add strings.Builder
	if len(existing) > 0 && !bytes.HasSuffix(existing, []byte("\n")) {
		add.WriteString("\n")
	}
	for _, entry := range missing {
		add.WriteString(entry + "\n")
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return false, nil, err
	}
	_, werr := f.WriteString(add.String())
	cerr := f.Close()
	if werr != nil || cerr != nil {
		// Put the original back rather than leave a partial append.
		_ = os.WriteFile(path, existing, 0644)
		if werr != nil {
			return false, nil, werr
		}
		return false, nil, cerr
	}
	return false, existing, nil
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
