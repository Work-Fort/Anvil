// SPDX-License-Identifier: Apache-2.0
package rootfs

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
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

	"github.com/ProtonMail/gopenpgp/v3/crypto"
)

// Signature variants served by fakeAlpine.
const (
	sigValid    = iota // signed by the pinned key
	sigMissing         // no .asc file
	sigBad             // signed by the pinned key, but over other data
	sigWrongKey        // signed by a key other than the pinned one
)

// testKey generates an OpenPGP key for signing test tarballs.
func testKey(t *testing.T, name string) *crypto.Key {
	t.Helper()
	key, err := crypto.PGP().KeyGeneration().AddUserId(name, name+"@example.com").New().GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// detachedSignature returns an armored detached signature of data by key.
func detachedSignature(t *testing.T, key *crypto.Key, data []byte) []byte {
	t.Helper()
	signer, err := crypto.PGP().Sign().SigningKey(key).Detached().New()
	if err != nil {
		t.Fatal(err)
	}
	sig, err := signer.Sign(data, crypto.Armor)
	if err != nil {
		t.Fatal(err)
	}
	return sig
}

// fakeAlpine serves a minimal minirootfs with its checksum and signature
// files, and pins a test key in place of the Alpine release key.
func fakeAlpine(t *testing.T, corruptSum bool, sigMode int) {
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

	pinned := testKey(t, "pinned")
	var sig []byte
	switch sigMode {
	case sigValid:
		sig = detachedSignature(t, pinned, buf.Bytes())
	case sigBad:
		sig = detachedSignature(t, pinned, []byte("some other tarball"))
	case sigWrongKey:
		sig = detachedSignature(t, testKey(t, "attacker"), buf.Bytes())
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ".sha256"):
			fmt.Fprintf(w, "%s  minirootfs.tar.gz\n", sum)
		case strings.HasSuffix(r.URL.Path, ".asc"):
			if sig == nil {
				http.NotFound(w, r)
				return
			}
			w.Write(sig)
		default:
			w.Write(buf.Bytes())
		}
	}))

	public, err := pinned.GetArmoredPublicKey()
	if err != nil {
		t.Fatal(err)
	}
	oldURL, oldKey := alpineBaseURL, alpineSigningKey
	alpineBaseURL, alpineSigningKey = srv.URL, public
	t.Cleanup(func() {
		alpineBaseURL, alpineSigningKey = oldURL, oldKey
		srv.Close()
	})
}

// signatureCases are the outcomes of verifying the tarball's signature.
var signatureCases = map[string]struct {
	sigMode int
	wantErr string
}{
	"valid signature":     {sigMode: sigValid},
	"missing signature":   {sigMode: sigMissing, wantErr: "failed to download signature: HTTP 404"},
	"bad signature":       {sigMode: sigBad, wantErr: "signature does not match the tarball"},
	"wrong key signature": {sigMode: sigWrongKey, wantErr: "not signed by the Alpine release key"},
}

func TestDownloadVerified(t *testing.T) {
	for name, tc := range signatureCases {
		t.Run(name, func(t *testing.T) {
			fakeAlpine(t, false, tc.sigMode)
			path := filepath.Join(t.TempDir(), "minirootfs.tar.gz")

			err := downloadVerified(context.Background(), alpineBaseURL+"/minirootfs.tar.gz", path)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got error %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestAlpineSigningKeyFingerprint(t *testing.T) {
	key, err := crypto.NewKeyFromArmored(alpineSigningKey)
	if err != nil {
		t.Fatal(err)
	}
	if got := key.GetFingerprint(); got != alpineSigningKeyFingerprint {
		t.Errorf("embedded key fingerprint %s, want %s", got, alpineSigningKeyFingerprint)
	}
	if key.IsPrivate() {
		t.Error("embedded key must be a public key")
	}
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
	fakeAlpine(t, false, sigValid)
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
	type rejectCase struct {
		corruptSum bool
		sigMode    int
		dest       string
		wantErr    string
	}
	cases := map[string]rejectCase{
		"checksum mismatch":      {corruptSum: true, wantErr: "checksum mismatch"},
		"escape through symlink": {dest: "/var/run/agent", wantErr: "outside rootfs"},
		"relative destination":   {dest: "usr/bin/agent", wantErr: "absolute"},
	}
	for name, sc := range signatureCases {
		if sc.wantErr != "" {
			cases[name] = rejectCase{sigMode: sc.sigMode, wantErr: sc.wantErr}
		}
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			fakeAlpine(t, tc.corruptSum, tc.sigMode)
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
