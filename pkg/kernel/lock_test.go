// SPDX-License-Identifier: Apache-2.0
package kernel

import "testing"

func TestLockBuildDir(t *testing.T) {
	dir := t.TempDir()

	unlock, err := lockBuildDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lockBuildDir(dir); err == nil {
		t.Fatal("expected a second build to be refused")
	}
	unlock()

	unlock, err = lockBuildDir(dir)
	if err != nil {
		t.Fatalf("lock not released: %v", err)
	}
	unlock()
}
