// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"slices"
	"testing"
)

func TestMakeArchArgs(t *testing.T) {
	tests := []struct {
		target, host string
		want         []string
	}{
		{"x86_64", "x86_64", nil},
		{"aarch64", "x86_64", []string{"ARCH=arm64", "CROSS_COMPILE=aarch64-linux-gnu-"}},
		{"aarch64", "aarch64", []string{"ARCH=arm64"}},
		{"x86_64", "aarch64", []string{"ARCH=x86_64", "CROSS_COMPILE=x86_64-linux-gnu-"}},
	}
	for _, tt := range tests {
		if got := makeArchArgs(tt.target, tt.host); !slices.Equal(got, tt.want) {
			t.Errorf("makeArchArgs(%q, %q) = %q, want %q", tt.target, tt.host, got, tt.want)
		}
	}
}

func TestCrossCompiler(t *testing.T) {
	tests := []struct{ target, host, want string }{
		{"x86_64", "x86_64", ""},
		{"aarch64", "aarch64", ""},
		{"aarch64", "x86_64", "aarch64-linux-gnu-gcc"},
		{"x86_64", "aarch64", "x86_64-linux-gnu-gcc"},
	}
	for _, tt := range tests {
		if got := crossCompiler(tt.target, tt.host); got != tt.want {
			t.Errorf("crossCompiler(%q, %q) = %q, want %q", tt.target, tt.host, got, tt.want)
		}
	}
}
