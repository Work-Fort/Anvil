// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"embed"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Work-Fort/Anvil/configs"
	"github.com/Work-Fort/Anvil/pkg/config"
)

//go:embed profiles/*.config
var profileFS embed.FS

// Kernel profiles.
const (
	ProfileFirecracker = "firecracker"
	ProfileKata        = "kata"
)

// ValidateProfile rejects unknown profile names. No profile is valid.
func ValidateProfile(profile string) error {
	switch profile {
	case "", ProfileFirecracker, ProfileKata:
		return nil
	}
	return fmt.Errorf("unknown profile %q (supported: %s, %s)", profile, ProfileFirecracker, ProfileKata)
}

// ArtifactsDir returns where the build of a profile leaves its artifacts.
func ArtifactsDir(paths *config.Paths, profile string) string {
	return filepath.Join(paths.KernelBuildDir, "artifacts", profile)
}

func baseConfig(arch string) []byte {
	if arch == "aarch64" {
		return configs.MicroVMAarch64
	}
	return configs.MicroVMX86_64
}

// profileOptions returns the options a profile requires for arch and version.
func profileOptions(profile, arch, version string) ([]string, error) {
	names := []string{"common", "common-" + arch}
	if profile == ProfileKata {
		names = append(names, ProfileKata, ProfileKata+"-"+arch)
	}

	var options []string
	for _, name := range names {
		data, err := profileFS.ReadFile("profiles/" + name + ".config")
		if err != nil {
			// Not every profile has options for every architecture
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			if !strings.HasPrefix(line, "CONFIG_") {
				continue
			}
			// Kernel 6.14 replaced the option that onlines hotplugged memory
			if line == "CONFIG_MHP_DEFAULT_ONLINE_TYPE_ONLINE_AUTO=y" && olderThan(version, 6, 14) {
				line = "CONFIG_MEMORY_HOTPLUG_DEFAULT_ONLINE=y"
			}
			options = append(options, line)
		}
	}
	if len(options) == 0 {
		return nil, fmt.Errorf("no options for profile %s", profile)
	}
	return options, nil
}

func olderThan(version string, major, minor int) bool {
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return false
	}
	gotMajor, errMajor := strconv.Atoi(parts[0])
	gotMinor, errMinor := strconv.Atoi(parts[1])
	if errMajor != nil || errMinor != nil {
		return false
	}
	return gotMajor < major || (gotMajor == major && gotMinor < minor)
}

func optionName(line string) string {
	if rest, ok := strings.CutPrefix(line, "# "); ok {
		name, _ := strings.CutSuffix(rest, " is not set")
		return name
	}
	name, _, _ := strings.Cut(line, "=")
	return name
}

// mergeConfig returns base with each of options replacing any earlier setting.
func mergeConfig(base []byte, options []string) []byte {
	replaced := make(map[string]bool, len(options))
	for _, option := range options {
		replaced[optionName(option)] = true
	}
	var lines []string
	for _, line := range strings.Split(strings.TrimRight(string(base), "\n"), "\n") {
		if !replaced[optionName(line)] {
			lines = append(lines, line)
		}
	}
	lines = append(lines, options...)
	return []byte(strings.Join(lines, "\n") + "\n")
}

// missingOptions returns the options that are not set in kernelConfig.
func missingOptions(kernelConfig []byte, options []string) []string {
	set := make(map[string]bool)
	for _, line := range strings.Split(string(kernelConfig), "\n") {
		set[line] = true
	}
	var missing []string
	for _, option := range options {
		if !set[option] {
			missing = append(missing, optionName(option))
		}
	}
	return missing
}
