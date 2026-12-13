// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// lockBuildDir takes an exclusive lock on the build directory, which all
// architectures share. The kernel releases it if the process dies.
func lockBuildDir(dir string) (unlock func(), err error) {
	f, err := os.OpenFile(filepath.Join(dir, ".lock"), os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open build lock: %w", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("another kernel build is already using %s", dir)
		}
		return nil, fmt.Errorf("failed to lock build directory: %w", err)
	}
	return func() { f.Close() }, nil
}
