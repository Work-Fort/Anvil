// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"fmt"
	"path/filepath"

	"github.com/Work-Fort/Anvil/pkg/config"
)

// CachedBuild returns the statistics of the cached build of version for arch
// and profile.
func CachedBuild(version, arch, profile string, paths *config.Paths) (BuildStats, error) {
	if err := ValidateProfile(profile); err != nil {
		return BuildStats{}, err
	}
	stats, err := ReadBuildStats(filepath.Join(ArtifactsDir(paths, profile), BuildStatsFile(arch)))
	if err != nil {
		return BuildStats{}, fmt.Errorf("no build stats found, build kernel %s for %s first: %w", version, arch, err)
	}
	if stats.KernelVersion != version {
		return BuildStats{}, fmt.Errorf("cached build is for %s, not %s", stats.KernelVersion, version)
	}
	return stats, nil
}
