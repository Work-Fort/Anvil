// SPDX-License-Identifier: Apache-2.0
package buildkernel

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Work-Fort/Anvil/pkg/kernel"
)

func TestSummarize(t *testing.T) {
	got, err := json.Marshal(summarize(kernel.BuildStats{
		KernelVersion:    "6.18.67",
		OutputPath:       "/a/vmlinux-6.18.67-x86_64",
		CompressedPath:   "/a/vmlinux-6.18.67-x86_64.xz",
		UncompressedHash: "aa",
		CompressedHash:   "bb",
		UncompressedSize: 2,
		CompressedSize:   1,
		TotalDuration:    1500 * time.Millisecond,
		BuildTimestamp:   time.Date(2026, 12, 13, 4, 21, 47, 0, time.UTC),
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"kernel_version":"6.18.67","arch":"x86_64","path":"/a/vmlinux-6.18.67-x86_64",` +
		`"compressed_path":"/a/vmlinux-6.18.67-x86_64.xz","sha256":"aa","compressed_sha256":"bb",` +
		`"size_bytes":2,"compressed_size_bytes":1,"duration_seconds":1.5,"built_at":"2026-12-13T04:21:47Z"}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
