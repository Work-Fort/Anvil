// SPDX-License-Identifier: Apache-2.0

// Package configs holds the kernel configurations shipped with anvil.
package configs

import _ "embed"

// MicroVMX86_64 is the Firecracker base configuration for x86_64.
//
//go:embed microvm-kernel-x86_64.config
var MicroVMX86_64 []byte

// MicroVMAarch64 is the Firecracker base configuration for aarch64.
//
//go:embed microvm-kernel-aarch64.config
var MicroVMAarch64 []byte
