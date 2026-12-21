// SPDX-License-Identifier: Apache-2.0
package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Work-Fort/Anvil/pkg/config"
)

// runCLI executes the root command with isolated XDG directories.
func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// Never touch the developer's real anvil directories
	root := t.TempDir()
	for _, name := range []string{"XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_CONFIG_HOME"} {
		t.Setenv(name, filepath.Join(root, name))
	}
	previous := config.GlobalPaths
	if err := config.InitPaths(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		config.GlobalPaths = previous
		if err := os.Chdir(wd); err != nil {
			t.Fatal(err)
		}
	})

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs(args)
	err = rootCmd.Execute()
	return out.String(), err
}

func decode(t *testing.T, out string) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("output is not a JSON object: %v\n%s", err, out)
	}
	return v
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestKernelConfigCommands(t *testing.T) {
	a := filepath.Join(t.TempDir(), "a.config")
	b := filepath.Join(t.TempDir(), "b.config")
	writeFile(t, a, "CONFIG_EXT4_FS=y\n# CONFIG_TUN is not set\n")
	writeFile(t, b, "CONFIG_EXT4_FS=y\n# CONFIG_TUN is not set\n")

	if _, err := runCLI(t, "kernel", "config", "set", b, "CONFIG_TUN", "y"); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, "kernel", "config", "get", b, "TUN", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if got := decode(t, out); got["value"] != "y" || got["found"] != true {
		t.Errorf("get after set = %v", got)
	}
	out, err = runCLI(t, "kernel", "config", "list", b, "--filter", "ext4", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if got := decode(t, out); got["count"] != float64(1) {
		t.Errorf("filtered list = %v", got)
	}
	out, err = runCLI(t, "kernel", "config", "diff", a, b, "--json")
	if err != nil {
		t.Fatal(err)
	}
	if got := decode(t, out); got["count"] != float64(1) {
		t.Errorf("diff = %v", got)
	}
}

func TestEmptyListsAreJSONArrays(t *testing.T) {
	repo := newTestRepo(t)
	for key, args := range map[string][]string{
		"kernels":  {"kernel", "list", "--json"},
		"versions": {"firecracker", "list", "--json"},
		"archives": {"archive", "list", "--repo", repo, "--json"},
	} {
		out, err := runCLI(t, args...)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := decode(t, out)[key].([]any); !ok || len(got) != 0 {
			t.Errorf("%v: %s = %v, want an empty array", args, key, decode(t, out)[key])
		}
	}
}

// newTestRepo creates a minimal repo and resets --repo after the test.
func newTestRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	t.Cleanup(func() {
		if err := rootCmd.PersistentFlags().Set("repo", ""); err != nil {
			t.Error(err)
		}
	})
	writeFile(t, filepath.Join(repo, "x86.config"), "")
	writeFile(t, filepath.Join(repo, "arm.config"), "")
	writeFile(t, filepath.Join(repo, "anvil.yaml"), "kernels:\n  config:\n    x86_64: x86.config\n    aarch64: arm.config\n  archive:\n    location: archive\n")
	return repo
}

func TestRepoFlag(t *testing.T) {
	repo := newTestRepo(t)

	out, err := runCLI(t, "context", "--repo", repo, "--json")
	if err != nil {
		t.Fatal(err)
	}
	got := decode(t, out)
	if got["mode"] != "repo" || filepath.Base(got["cwd"].(string)) != filepath.Base(repo) {
		t.Errorf("context = %v", got)
	}

	if _, err := runCLI(t, "context", "--repo", t.TempDir()); err == nil || !strings.Contains(err.Error(), "anvil.yaml") {
		t.Errorf("expected a missing anvil.yaml error, got %v", err)
	}
}

func TestSkills(t *testing.T) {
	list, err := runCLI(t, "skills", "list")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"anvil-cli", "anvil-kernel-build", "anvil-signing"} {
		if !strings.Contains(list, name) {
			t.Errorf("skills list is missing %s: %q", name, list)
		}
		shown, err := runCLI(t, "skills", "show", name)
		if err != nil {
			t.Fatal(err)
		}
		short, err := runCLI(t, "skills", name)
		if err != nil {
			t.Fatal(err)
		}
		if shown != short || !strings.HasPrefix(shown, "---\nname: "+name) {
			t.Errorf("unexpected content for %s", name)
		}
	}
	if _, err := runCLI(t, "skills", "show", "nope"); err == nil {
		t.Error("expected an error for an unknown skill")
	}
}

// version, help and skills must work whatever the config in the current
// directory holds, including a file named anvil (the binary itself).
func TestCommandsWithoutConfig(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "anvil"), "\x7fELF\x02\x01\x01\x00: not yaml: [\n")
	t.Chdir(dir)

	// Without anvil.yaml, ./anvil is ignored by every command.
	for _, args := range [][]string{{"version"}, {"context", "--json"}} {
		if _, err := runCLI(t, args...); err != nil {
			t.Errorf("anvil %s with ./anvil present: %v", strings.Join(args, " "), err)
		}
	}

	// A broken anvil.yaml only fails commands that need config.
	writeFile(t, filepath.Join(dir, "anvil.yaml"), "kernels: [broken\n")

	for _, args := range [][]string{{"version"}, {"help"}, {"skills", "list"}} {
		if _, err := runCLI(t, args...); err != nil {
			t.Errorf("anvil %s: %v", strings.Join(args, " "), err)
		}
	}
	if _, err := runCLI(t, "context"); err == nil {
		t.Error("expected context to report the broken anvil.yaml")
	}
}
