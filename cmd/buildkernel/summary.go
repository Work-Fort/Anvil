// SPDX-License-Identifier: Apache-2.0
package buildkernel

import (
	"strings"
	"time"

	"github.com/Work-Fort/Anvil/pkg/kernel"
)

// buildSummary is the JSON form of one finished build.
type buildSummary struct {
	KernelVersion    string    `json:"kernel_version"`
	Arch             string    `json:"arch"`
	Path             string    `json:"path"`
	CompressedPath   string    `json:"compressed_path"`
	SHA256           string    `json:"sha256"`
	CompressedSHA256 string    `json:"compressed_sha256"`
	Size             int64     `json:"size_bytes"`
	CompressedSize   int64     `json:"compressed_size_bytes"`
	DurationSeconds  float64   `json:"duration_seconds"`
	BuiltAt          time.Time `json:"built_at"`
}

func summarize(s kernel.BuildStats) buildSummary {
	return buildSummary{
		KernelVersion: s.KernelVersion,
		// Artifacts are named <image>-<version>-<arch>
		Arch:             s.OutputPath[strings.LastIndex(s.OutputPath, "-")+1:],
		Path:             s.OutputPath,
		CompressedPath:   s.CompressedPath,
		SHA256:           s.UncompressedHash,
		CompressedSHA256: s.CompressedHash,
		Size:             s.UncompressedSize,
		CompressedSize:   s.CompressedSize,
		DurationSeconds:  s.TotalDuration.Seconds(),
		BuiltAt:          s.BuildTimestamp,
	}
}
