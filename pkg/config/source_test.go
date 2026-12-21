// SPDX-License-Identifier: Apache-2.0
package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

const testRepoConfig = `log-level: warn
signing:
  key:
    name: Repo
kernels:
  archive:
    location: archive
  config:
    x86_64: x86_64.config
    aarch64: aarch64.config
`

// loadTestConfig loads the given user and repo config files (skipped when
// empty) from a temporary directory into the global viper instance.
func loadTestConfig(t *testing.T, user, repo string) {
	t.Helper()
	oldPaths := GlobalPaths
	t.Cleanup(func() {
		GlobalPaths = oldPaths
		viper.Reset()
	})
	viper.Reset()

	dir := t.TempDir()
	GlobalPaths = &Paths{ConfigDir: filepath.Join(dir, "user"), KeysDir: filepath.Join(dir, "keys")}
	repoDir := filepath.Join(dir, "repo")
	files := map[string]string{
		filepath.Join(GlobalPaths.ConfigDir, "config.yaml"): user,
		filepath.Join(repoDir, "anvil.yaml"):                repo,
	}
	if repo != "" {
		files[filepath.Join(repoDir, "x86_64.config")] = "CONFIG_64BIT=y\n"
		files[filepath.Join(repoDir, "aarch64.config")] = "CONFIG_64BIT=y\n"
	}
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if content == "" {
			continue
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(repoDir)
	for _, key := range []string{"use-tui", "log-level", "github-token", "signing.key.name", "signing.key.expiry"} {
		t.Setenv(keyToEnvVar(key), "")
	}

	InitViper()
	if err := LoadConfig(); err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
}

func TestConfigSource(t *testing.T) {
	const (
		fromUser = "from ~/.config/anvil/config.yaml"
		fromRepo = "from ./anvil.yaml"
	)
	user := "log-level: info\nuse-tui: false\n"
	tests := []struct {
		name       string
		user, repo string
		env        map[string]string
		want       map[string]string
	}{
		{"no files", "", "", nil, map[string]string{"log-level": "default", "signing.key.name": "default"}},
		{"user only", user, "", nil, map[string]string{"log-level": fromUser, "use-tui": fromUser, "signing.key.name": "default"}},
		{"repo only", "", testRepoConfig, nil, map[string]string{"log-level": fromRepo, "signing.key.name": fromRepo, "use-tui": "default"}},
		{"both", user, testRepoConfig, nil, map[string]string{
			"log-level": fromRepo, "use-tui": fromUser, "signing.key.name": fromRepo, "signing.key.expiry": "default",
		}},
		{"env wins", user, testRepoConfig, map[string]string{"ANVIL_LOG_LEVEL": "error"}, map[string]string{
			"log-level": "from ENV: ANVIL_LOG_LEVEL", "use-tui": fromUser,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loadTestConfig(t, tt.user, tt.repo)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			listed, err := ListConfigValues()
			if err != nil {
				t.Fatal(err)
			}
			sources := map[string]string{}
			for _, cv := range listed {
				sources[cv.Key] = cv.Source
			}
			for key, want := range tt.want {
				cv, err := GetConfigValue(key)
				if err != nil {
					t.Fatal(err)
				}
				if cv.Source != want {
					t.Errorf("GetConfigValue(%q).Source = %q, want %q", key, cv.Source, want)
				}
				if sources[key] != want {
					t.Errorf("ListConfigValues %q source = %q, want %q", key, sources[key], want)
				}
			}
		})
	}
}

func TestNestedKeyFromEnv(t *testing.T) {
	loadTestConfig(t, "", testRepoConfig)
	t.Setenv("ANVIL_SIGNING_KEY_NAME", "FromEnv")
	cv, err := GetConfigValue("signing.key.name")
	if err != nil {
		t.Fatal(err)
	}
	if cv.Value != "FromEnv" || cv.Source != "from ENV: ANVIL_SIGNING_KEY_NAME" {
		t.Errorf("got %v (%s), want FromEnv from ANVIL_SIGNING_KEY_NAME", cv.Value, cv.Source)
	}
	if got := GetSigningKeyName(); got != "FromEnv" {
		t.Errorf("GetSigningKeyName() = %q, want FromEnv", got)
	}
}

// A file named after the config without its extension (such as the anvil
// binary itself in ./anvil) must never be read as config.
func TestLoadConfigIgnoresExtensionlessFiles(t *testing.T) {
	for _, content := range []string{"", "\x7fELF\x02\x01\x01\x00: not yaml: [\n"} {
		oldPaths := GlobalPaths
		t.Cleanup(func() {
			GlobalPaths = oldPaths
			viper.Reset()
		})
		viper.Reset()

		dir := t.TempDir()
		GlobalPaths = &Paths{ConfigDir: filepath.Join(dir, "user"), KeysDir: filepath.Join(dir, "keys")}
		repoDir := filepath.Join(dir, "repo")
		for _, path := range []string{
			filepath.Join(repoDir, LocalConfigFile),
			filepath.Join(GlobalPaths.ConfigDir, ConfigFileName),
		} {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		t.Chdir(repoDir)

		InitViper()
		if err := LoadConfig(); err != nil {
			t.Fatalf("LoadConfig with extensionless files (content %q): %v", content, err)
		}
		if used := viper.ConfigFileUsed(); used != "" {
			t.Errorf("ConfigFileUsed = %q, want none", used)
		}
	}
}
