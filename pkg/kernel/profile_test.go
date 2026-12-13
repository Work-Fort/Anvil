// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"slices"
	"testing"
)

func TestProfileOptions(t *testing.T) {
	tests := []struct {
		profile, arch, version string
		want, unwanted         string
	}{
		{ProfileFirecracker, "x86_64", "6.18.62", "CONFIG_X86_MPPARSE=y", "CONFIG_VIRTIO_FS=y"},
		{ProfileFirecracker, "aarch64", "6.18.62", "CONFIG_EROFS_FS=y", "CONFIG_X86_MPPARSE=y"},
		{ProfileKata, "x86_64", "6.18.62", "CONFIG_PVH=y", "CONFIG_PCI_HOST_GENERIC=y"},
		{ProfileKata, "aarch64", "6.18.62", "CONFIG_VIRTIO_FS=y", "CONFIG_PVH=y"},
		{ProfileKata, "x86_64", "6.1.102", "CONFIG_MEMORY_HOTPLUG_DEFAULT_ONLINE=y", "CONFIG_MHP_DEFAULT_ONLINE_TYPE_ONLINE_AUTO=y"},
	}
	for _, tt := range tests {
		options, err := profileOptions(tt.profile, tt.arch, tt.version)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(options, tt.want) || slices.Contains(options, tt.unwanted) {
			t.Errorf("%s %s %s: want %s and not %s, got %v", tt.profile, tt.arch, tt.version, tt.want, tt.unwanted, options)
		}
	}
}

func TestMergeConfigAndMissingOptions(t *testing.T) {
	base := []byte("CONFIG_A=m\n# CONFIG_B is not set\nCONFIG_AB=y\n")
	options := []string{"CONFIG_A=y", "CONFIG_B=y"}

	merged := mergeConfig(base, options)
	if want := "CONFIG_AB=y\nCONFIG_A=y\nCONFIG_B=y\n"; string(merged) != want {
		t.Errorf("merged = %q, want %q", merged, want)
	}
	if missing := missingOptions(merged, options); len(missing) != 0 {
		t.Errorf("missing = %v, want none", missing)
	}
	if missing := missingOptions(base, options); !slices.Equal(missing, []string{"CONFIG_A", "CONFIG_B"}) {
		t.Errorf("missing = %v", missing)
	}
}

func TestValidateProfile(t *testing.T) {
	for _, profile := range []string{"", ProfileFirecracker, ProfileKata} {
		if err := ValidateProfile(profile); err != nil {
			t.Errorf("%q: %v", profile, err)
		}
	}
	if ValidateProfile("../kata") == nil {
		t.Error("expected an unknown profile to be rejected")
	}
}
