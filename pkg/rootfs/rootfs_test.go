// SPDX-License-Identifier: Apache-2.0
package rootfs

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeAlpine serves a minimal minirootfs and its checksum file.
func fakeAlpine(t *testing.T, corruptSum bool) {
	t.Helper()

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, h := range []tar.Header{
		{Name: "./", Typeflag: tar.TypeDir, Mode: 0755},
		{Name: "./etc/", Typeflag: tar.TypeDir, Mode: 0755},
		{Name: "./etc/shadow", Typeflag: tar.TypeReg, Mode: 0640, Gid: 42},
		{Name: "./var/", Typeflag: tar.TypeDir, Mode: 0755},
		{Name: "./var/run", Typeflag: tar.TypeSymlink, Linkname: "/run"},
	} {
		if err := tw.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}

	sum := fmt.Sprintf("%x", sha256.Sum256(buf.Bytes()))
	if corruptSum {
		sum = strings.Repeat("0", 64)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".sha256") {
			fmt.Fprintf(w, "%s  minirootfs.tar.gz\n", sum)
			return
		}
		w.Write(buf.Bytes())
	}))
	old := alpineBaseURL
	alpineBaseURL = srv.URL
	t.Cleanup(func() {
		alpineBaseURL = old
		srv.Close()
	})
}

func testOptions(t *testing.T) CreateOptions {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("linux only")
	}
	if _, err := CheckDependencies(); err != nil {
		t.Skipf("rootfs tools unavailable: %v", err)
	}

	dir := t.TempDir()
	binary := filepath.Join(dir, "agent")
	if err := os.WriteFile(binary, []byte("agent"), 0600); err != nil {
		t.Fatal(err)
	}
	return CreateOptions{
		OutputPath:   filepath.Join(dir, "out", "rootfs.ext4"),
		SizeMB:       16,
		InjectBinary: true,
		BinaryPath:   binary,
		Writer:       io.Discard,
	}
}

// statInImage returns debugfs's description of a path inside an ext4 image.
func statInImage(t *testing.T, image, path string) string {
	t.Helper()
	debugfs, err := findTool("debugfs")
	if err != nil {
		t.Skip("debugfs unavailable")
	}
	out, err := exec.Command(debugfs, "-R", "stat "+path, image).CombinedOutput()
	if err != nil {
		t.Fatalf("debugfs: %v: %s", err, out)
	}
	return strings.Join(strings.Fields(string(out)), " ")
}

func TestCreate(t *testing.T) {
	fakeAlpine(t, false)
	opts := testOptions(t)
	if err := Create(opts); err != nil {
		t.Fatal(err)
	}

	for path, want := range map[string][]string{
		"/init":                 {"Mode: 0755", "User: 0 Group: 0"},
		"/etc/inittab":          {"Mode: 0644", "User: 0 Group: 0"},
		"/etc/shadow":           {"Mode: 0640", "User: 0 Group: 42"},
		"/usr/bin/vsock-server": {"Mode: 0755", "User: 0 Group: 0"},
	} {
		got := statInImage(t, opts.OutputPath, path)
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: missing %q in %q", path, w, got)
			}
		}
	}

	if err := Create(opts); err == nil {
		t.Error("expected refusal to overwrite an existing image")
	}
}

func TestCreateRejects(t *testing.T) {
	for name, tc := range map[string]struct {
		corruptSum bool
		dest       string
		wantErr    string
	}{
		"checksum mismatch":      {corruptSum: true, wantErr: "checksum mismatch"},
		"escape through symlink": {dest: "/var/run/agent", wantErr: "outside rootfs"},
		"relative destination":   {dest: "usr/bin/agent", wantErr: "absolute"},
	} {
		t.Run(name, func(t *testing.T) {
			fakeAlpine(t, tc.corruptSum)
			opts := testOptions(t)
			opts.BinaryDestPath = tc.dest

			err := Create(opts)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got error %v, want %q", err, tc.wantErr)
			}
			left, _ := filepath.Glob(filepath.Join(filepath.Dir(opts.OutputPath), "*"))
			if len(left) != 0 {
				t.Errorf("failed build left files behind: %v", left)
			}
		})
	}
}
