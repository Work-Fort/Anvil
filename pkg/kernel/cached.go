// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"fmt"
	"path/filepath"

	"github.com/Work-Fort/Anvil/pkg/config"
)

// CachedBuild returns the statistics of the cached build of version for arch.
func CachedBuild(version, arch string, paths *config.Paths) (BuildStats, error) {
	stats, err := ReadBuildStats(filepath.Join(paths.KernelBuildDir, "artifacts", BuildStatsFile(arch)))
	if err != nil {
		return BuildStats{}, fmt.Errorf("no build stats found, build kernel %s for %s first: %w", version, arch, err)
	}
	if stats.KernelVersion != version {
		return BuildStats{}, fmt.Errorf("cached build is for %s, not %s", stats.KernelVersion, version)
	}
	return stats, nil
}
