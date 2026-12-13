// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Work-Fort/Anvil/pkg/config"
)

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

func TestRefusedBuildLeavesLogAlone(t *testing.T) {
	paths := &config.Paths{KernelBuildDir: t.TempDir()}
	logFile := filepath.Join(paths.KernelBuildDir, "build.log")
	if err := os.WriteFile(logFile, []byte("running build output"), 0644); err != nil {
		t.Fatal(err)
	}
	unlock, err := lockBuildDir(paths.KernelBuildDir)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()

	if err := Build(BuildOptions{Version: "6.18.1", Arch: "x86_64", LogFile: logFile}, paths); err == nil {
		t.Fatal("expected the build to be refused")
	}
	got, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "running build output" {
		t.Errorf("log was overwritten: %q", got)
	}
}
