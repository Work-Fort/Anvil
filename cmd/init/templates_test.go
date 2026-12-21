// SPDX-License-Identifier: Apache-2.0
package init

import (
	"strings"
	"testing"

	initpkg "github.com/Work-Fort/Anvil/pkg/init"
)

func TestGitignoreTemplate_NonEmpty(t *testing.T) {
	if initpkg.GitignoreTemplate == "" {
		t.Error("initpkg.GitignoreTemplate should not be empty")
	}
}

func TestGitignoreTemplate_ContainsBuildDir(t *testing.T) {
	if !strings.Contains(initpkg.GitignoreTemplate, "build/") {
		t.Error("initpkg.GitignoreTemplate should contain 'build/'")
	}
}

func TestRepoConfigTemplate_NonEmpty(t *testing.T) {
	if initpkg.RepoConfigTemplate == "" {
		t.Error("initpkg.RepoConfigTemplate should not be empty")
	}
}

func TestRepoConfigTemplate_ContainsTemplatePlaceholders(t *testing.T) {
	if !strings.Contains(initpkg.RepoConfigTemplate, "{{.KeyName}}") {
		t.Error("initpkg.RepoConfigTemplate should contain template placeholder '{{.KeyName}}'")
	}
}
