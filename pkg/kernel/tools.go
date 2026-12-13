// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"os/exec"
	"runtime"
)

// HostArch returns the kernel architecture name of the running host.
func HostArch() string {
	if runtime.GOARCH == "arm64" {
		return "aarch64"
	}
	return "x86_64"
}

// CheckTools reports which programs needed to build a kernel for arch are
// present and which are missing.
func CheckTools(arch string) (found, missing []string) {
	tools := []string{"make", "gcc", "flex", "bison", "bc", "perl", "xz"}
	if arch != HostArch() {
		tools = append(tools, arch+"-linux-gnu-gcc")
	}
	for _, tool := range tools {
		if _, err := exec.LookPath(tool); err != nil {
			missing = append(missing, tool)
		} else {
			found = append(found, tool)
		}
	}
	return found, missing
}
