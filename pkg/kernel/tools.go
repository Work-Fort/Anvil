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

// crossPrefix returns the toolchain prefix needed to build for target on host,
// or "" when the native toolchain does.
func crossPrefix(target, host string) string {
	if target == host {
		return ""
	}
	return target + "-linux-gnu-"
}

// crossCompiler returns the cross compiler needed to build for target on host,
// or "" when the native gcc does.
func crossCompiler(target, host string) string {
	if prefix := crossPrefix(target, host); prefix != "" {
		return prefix + "gcc"
	}
	return ""
}

// makeArchArgs returns the make variables that select the target architecture
// and toolchain for a kernel build on host.
func makeArchArgs(target, host string) []string {
	var args []string
	if target == "aarch64" {
		args = append(args, "ARCH=arm64")
	} else if target != host {
		args = append(args, "ARCH="+target)
	}
	if prefix := crossPrefix(target, host); prefix != "" {
		args = append(args, "CROSS_COMPILE="+prefix)
	}
	return args
}

// CheckTools reports which programs needed to build a kernel for arch are
// present and which are missing.
func CheckTools(arch string) (found, missing []string) {
	tools := []string{"make", "gcc", "flex", "bison", "bc", "perl", "xz"}
	if cc := crossCompiler(arch, HostArch()); cc != "" {
		tools = append(tools, cc)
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
