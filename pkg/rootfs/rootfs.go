// SPDX-License-Identifier: Apache-2.0
package rootfs

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/ProtonMail/gopenpgp/v3/constants"
	"github.com/ProtonMail/gopenpgp/v3/crypto"

	"github.com/Work-Fort/Anvil/pkg/firecracker/embedded"
)

// CreatePhase represents a phase in the rootfs creation process
type CreatePhase int

const (
	PhaseDownload CreatePhase = iota
	PhaseCreate
	PhaseFormat
	PhasePopulate
	PhaseInjectBinary
	PhaseComplete
)

// CreateOptions contains options for creating a rootfs
type CreateOptions struct {
	OutputPath     string
	SizeMB         int
	AlpineVersion  string            // e.g., "3.25"
	AlpinePatch    string            // e.g., "1"
	Writer         io.Writer         // Optional: custom writer for output (for TUI streaming)
	PhaseCallback  func(CreatePhase) // Optional: callback for phase transitions
	StatsCallback  func(CreateStats) // Optional: callback for final statistics
	Context        context.Context   // Optional: context for cancellation
	ForceOverwrite bool              // Overwrite existing file
	InjectBinary   bool              // Whether to inject binary into rootfs
	BinaryPath     string            // Path to binary to inject (default: current executable)
	BinaryDestPath string            // Destination path in rootfs (default: /usr/bin/vsock-server)
}

// CreateStats contains statistics about a completed rootfs creation
type CreateStats struct {
	TotalDuration  time.Duration
	OutputPath     string
	SizeMB         int
	CreateTime     time.Time
	AlpineVersion  string
	BinaryInjected bool
}

// rootfsLogger wraps a writer to emit structured log messages for TUI
type rootfsLogger struct {
	writer io.Writer
}

func (rl *rootfsLogger) Info(msg string) {
	rl.writer.Write([]byte(fmt.Sprintf("[INFO] %s\n", msg)))
}

func (rl *rootfsLogger) Warn(msg string) {
	rl.writer.Write([]byte(fmt.Sprintf("[WARN] %s\n", msg)))
}

func (rl *rootfsLogger) Error(msg string) {
	rl.writer.Write([]byte(fmt.Sprintf("[ERROR] %s\n", msg)))
}

func (rl *rootfsLogger) Debug(msg string) {
	rl.writer.Write([]byte(fmt.Sprintf("[DEBUG] %s\n", msg)))
}

// initScriptTemplate is the template for the init script
// It will be formatted with the binary path
const initScriptTemplate = `#!/bin/sh
# Init script for Firecracker VM

# Mount essential filesystems
mount -t proc none /proc
mount -t sysfs none /sys
mount -t devtmpfs none /dev

# Setup networking (loopback)
ip link set lo up

# Print boot info
echo "=========================================="
echo "Anvil Firecracker VM"
echo "Kernel version: $(uname -r)"
echo "Architecture: $(uname -m)"
echo "=========================================="

# Start vsock server if binary exists
if [ -x %s ]; then
    echo "Starting vsock server..."
    %s &
    AGENT_PID=$!
    echo "Server started with PID ${AGENT_PID}"
else
    echo "WARNING: Vsock server binary not found at %s"
fi

# Keep VM running (block forever)
echo "VM ready - vsock server running on port 8000"
while true; do
    sleep 1000
done
`

// inittabContent is written to /etc/inittab in the rootfs.
const inittabContent = `::sysinit:/init
::respawn:/sbin/getty 38400 ttyS0
::ctrlaltdel:/sbin/reboot
::shutdown:/bin/umount -a -r
`

// alpineBaseURL is the Alpine mirror root. Tests point it at a local server.
var alpineBaseURL = "https://dl-cdn.alpinelinux.org/alpine"

// alpineSigningKey is the Alpine release signing key (Natanael Copa
// <ncopa@alpinelinux.org>), pinned so that a compromised mirror cannot serve
// a tarball, checksum and signature of its own making.
//
// Source: https://alpinelinux.org/keys/ncopa.asc, linked from
// https://alpinelinux.org/downloads/, which lists the fingerprint
// 0482 D840 22F5 2DF1 C4E7 CD43 293A CD09 07D9 495A. The file was fetched on
// 2026-12-21 and its fingerprint checked against that page. The key has no
// expiry date. TestAlpineSigningKeyFingerprint guards the pin.
//
// Tests replace it with a test key.
//
//go:embed alpine-ncopa.asc
var alpineSigningKey string

// alpineSigningKeyFingerprint is the fingerprint of alpineSigningKey.
const alpineSigningKeyFingerprint = "0482d84022f52df1c4e7cd43293acd0907d9495a"

// buildScript unpacks the minirootfs, adds Anvil's files and writes the ext4
// image. It runs as a single process tree so that, for non-root users, one
// fakeroot session records file ownership from unpacking through to mke2fs.
// Arguments are passed positionally and are never interpolated into the script.
const buildScript = `set -eu
umask 022
tarball=$1 work=$2 image=$3 size=$4 mke2fs=$5 dest=$6 binary=$7
mkdir "$work/root"
root=$(realpath "$work/root")
tar -xzpf "$tarball" --numeric-owner -C "$root"

place() {
	target=$(realpath -m -- "$root$2")
	case $target in
	"$root"/*) ;;
	*) echo "refusing to write outside rootfs: $2" >&2; exit 1 ;;
	esac
	install -D -m "$3" -- "$1" "$target"
}
place "$work/init" /init 0755
place "$work/inittab" /etc/inittab 0644
if [ -n "$binary" ]; then
	place "$binary" "$dest" 0755
fi

"$mke2fs" -q -F -t ext4 -d "$root" "$image" "$size"
`

// Tools holds the host programs needed to create a rootfs.
type Tools struct {
	Mke2fs   string
	Fakeroot string // empty when running as root
}

// findTool looks a program up in PATH and the sbin directories, which are often
// missing from an unprivileged user's PATH.
func findTool(name string) (string, error) {
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	for _, dir := range []string{"/usr/sbin", "/sbin"} {
		if path, err := exec.LookPath(filepath.Join(dir, name)); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("%s not found", name)
}

// CheckDependencies locates the host programs needed to create a rootfs and
// reports every missing one.
func CheckDependencies() (Tools, error) {
	var tools Tools
	var missing []error

	find := func(name, pkg string) string {
		path, err := findTool(name)
		if err != nil {
			missing = append(missing, fmt.Errorf("%w (install %s)", err, pkg))
		}
		return path
	}

	tools.Mke2fs = find("mke2fs", "e2fsprogs")
	find("sh", "a POSIX shell")
	find("tar", "tar")
	find("install", "coreutils")
	find("realpath", "coreutils")
	if os.Geteuid() != 0 {
		tools.Fakeroot = find("fakeroot", "fakeroot")
	}

	return tools, errors.Join(missing...)
}

// Clean removes all rootfs images (*.ext4 files) from the given data directory.
// Returns the list of removed filenames.
func Clean(dataDir string) ([]string, error) {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read data directory: %w", err)
	}

	var removed []string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".ext4" {
			continue
		}

		path := filepath.Join(dataDir, entry.Name())
		if err := os.Remove(path); err != nil {
			return nil, fmt.Errorf("failed to remove %s: %w", path, err)
		}
		removed = append(removed, entry.Name())
	}

	if removed == nil {
		removed = []string{}
	}

	return removed, nil
}

// Create creates an Alpine-based rootfs for Firecracker with optional anvil binary injection
func Create(opts CreateOptions) error {
	startTime := time.Now()

	// Validate required fields
	if opts.OutputPath == "" {
		return fmt.Errorf("output path is required")
	}
	// Set defaults
	if opts.SizeMB == 0 {
		opts.SizeMB = 512 // 512MB like frontier
	}
	if opts.AlpineVersion == "" {
		opts.AlpineVersion = "3.25"
	}
	if opts.AlpinePatch == "" {
		opts.AlpinePatch = "1"
	}
	if opts.Writer == nil {
		opts.Writer = os.Stdout
	}
	if opts.Context == nil {
		opts.Context = context.Background()
	}
	// Always set a default binary dest path for the init script template,
	// even when not injecting. An empty path produces invalid shell syntax.
	if opts.BinaryDestPath == "" {
		opts.BinaryDestPath = "/usr/bin/vsock-server"
	}
	if !filepath.IsAbs(opts.BinaryDestPath) {
		return fmt.Errorf("binary destination must be an absolute path: %s", opts.BinaryDestPath)
	}

	alpineArch, err := alpineArchitecture(runtime.GOARCH)
	if err != nil {
		return err
	}
	tools, err := CheckDependencies()
	if err != nil {
		return fmt.Errorf("missing rootfs tools: %w", err)
	}

	logger := &rootfsLogger{writer: opts.Writer}
	phase := func(p CreatePhase) {
		if opts.PhaseCallback != nil {
			opts.PhaseCallback(p)
		}
	}

	// Check if output file already exists
	if !opts.ForceOverwrite {
		if _, err := os.Stat(opts.OutputPath); err == nil {
			return fmt.Errorf("rootfs already exists: %s (use --force to overwrite)", opts.OutputPath)
		}
	}

	// Create output directory
	outputDir := filepath.Dir(opts.OutputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	workDir, err := os.MkdirTemp("", "anvil-rootfs-*")
	if err != nil {
		return fmt.Errorf("failed to create work directory: %w", err)
	}
	defer os.RemoveAll(workDir)

	binaryPath := ""
	if opts.InjectBinary {
		binaryPath = opts.BinaryPath
		if binaryPath == "" {
			// Extract the embedded static vsock-server binary
			vsockPath, cleanup, err := embedded.ExtractVsockServer()
			if err != nil {
				return fmt.Errorf("failed to extract embedded vsock-server: %w", err)
			}
			defer cleanup()
			binaryPath = vsockPath
		}
		if binaryPath, err = filepath.Abs(binaryPath); err != nil {
			return fmt.Errorf("failed to get absolute binary path: %w", err)
		}
	}

	// Phase 1: Download and verify the Alpine tarball
	phase(PhaseDownload)
	url := fmt.Sprintf("%s/v%s/releases/%s/alpine-minirootfs-%s.%s-%s.tar.gz",
		alpineBaseURL, opts.AlpineVersion, alpineArch, opts.AlpineVersion, opts.AlpinePatch, alpineArch)

	logger.Info(fmt.Sprintf("Downloading Alpine Linux %s.%s (%s)...", opts.AlpineVersion, opts.AlpinePatch, alpineArch))
	tarball := filepath.Join(workDir, "alpine-minirootfs.tar.gz")
	if err := downloadVerified(opts.Context, url, tarball); err != nil {
		return fmt.Errorf("failed to download Alpine tarball: %w", err)
	}

	// Phase 2: Stage Anvil's files
	phase(PhaseCreate)
	initScript := fmt.Sprintf(initScriptTemplate, opts.BinaryDestPath, opts.BinaryDestPath, opts.BinaryDestPath)
	for name, content := range map[string]string{"init": initScript, "inittab": inittabContent} {
		if err := os.WriteFile(filepath.Join(workDir, name), []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", name, err)
		}
	}

	// Build into a temporary file so a failure never leaves a partial image
	image, err := os.CreateTemp(outputDir, filepath.Base(opts.OutputPath)+".*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create image file: %w", err)
	}
	defer os.Remove(image.Name())
	if err := image.Close(); err != nil {
		return fmt.Errorf("failed to create image file: %w", err)
	}
	imagePath, err := filepath.Abs(image.Name())
	if err != nil {
		return fmt.Errorf("failed to get absolute image path: %w", err)
	}

	// Phase 3: Unpack, populate and format
	phase(PhaseFormat)
	logger.Info(fmt.Sprintf("Creating %dMB ext4 rootfs...", opts.SizeMB))
	phase(PhasePopulate)
	if opts.InjectBinary {
		phase(PhaseInjectBinary)
		logger.Info(fmt.Sprintf("Injecting binary to %s...", opts.BinaryDestPath))
	}

	args := []string{"sh", "-c", buildScript, "anvil-rootfs",
		tarball, workDir, imagePath, fmt.Sprintf("%dM", opts.SizeMB), tools.Mke2fs, opts.BinaryDestPath, binaryPath}
	if tools.Fakeroot != "" {
		args = append([]string{tools.Fakeroot, "--"}, args...)
	}
	if err := runInProcessGroup(opts.Context, opts.Writer, args); err != nil {
		return fmt.Errorf("failed to build rootfs image: %w", err)
	}

	if err := os.Chmod(imagePath, 0644); err != nil {
		return fmt.Errorf("failed to set image permissions: %w", err)
	}
	if err := os.Rename(imagePath, opts.OutputPath); err != nil {
		return fmt.Errorf("failed to move image into place: %w", err)
	}

	phase(PhaseComplete)

	// Call stats callback if provided
	if opts.StatsCallback != nil {
		opts.StatsCallback(CreateStats{
			TotalDuration:  time.Since(startTime),
			OutputPath:     opts.OutputPath,
			SizeMB:         opts.SizeMB,
			CreateTime:     time.Now(),
			AlpineVersion:  fmt.Sprintf("%s.%s", opts.AlpineVersion, opts.AlpinePatch),
			BinaryInjected: opts.InjectBinary,
		})
	}

	logger.Info(fmt.Sprintf("Alpine rootfs created successfully: %s", opts.OutputPath))
	return nil
}

// alpineArchitecture maps a Go architecture to Alpine's name for it.
func alpineArchitecture(goarch string) (string, error) {
	switch goarch {
	case "amd64":
		return "x86_64", nil
	case "arm64":
		return "aarch64", nil
	}
	return "", fmt.Errorf("unsupported architecture: %s", goarch)
}

// runInProcessGroup runs a command, killing all of its children if ctx ends.
// Command output goes to w and the last line of it is included in errors.
func runInProcessGroup(ctx context.Context, w io.Writer, args []string) error {
	var output strings.Builder
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdout = io.MultiWriter(w, &output)
	cmd.Stderr = cmd.Stdout
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }

	if err := cmd.Run(); err != nil {
		lines := strings.Split(strings.TrimSpace(output.String()), "\n")
		return fmt.Errorf("%w: %s", err, lines[len(lines)-1])
	}
	return nil
}

// httpGet returns the body of a successful GET request.
func httpGet(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("HTTP %s: %s", resp.Status, url)
	}
	return resp.Body, nil
}

// downloadVerified downloads url to path and checks it against the detached
// OpenPGP signature (url.asc), which must be made by alpineSigningKey, and
// the SHA-256 file (url.sha256) Alpine publishes next to each release.
func downloadVerified(ctx context.Context, url, path string) error {
	key, err := crypto.NewKeyFromArmored(alpineSigningKey)
	if err != nil {
		return fmt.Errorf("failed to load the Alpine signing key: %w", err)
	}
	verifier, err := crypto.PGP().Verify().VerificationKey(key).New()
	if err != nil {
		return fmt.Errorf("failed to load the Alpine signing key: %w", err)
	}

	sigBody, err := httpGet(ctx, url+".asc")
	if err != nil {
		return fmt.Errorf("failed to download signature: %w", err)
	}
	defer sigBody.Close()
	signature, err := io.ReadAll(io.LimitReader(sigBody, 64*1024))
	if err != nil {
		return fmt.Errorf("failed to download signature: %w", err)
	}

	sumBody, err := httpGet(ctx, url+".sha256")
	if err != nil {
		return err
	}
	defer sumBody.Close()
	sumFile, err := io.ReadAll(io.LimitReader(sumBody, 4096))
	if err != nil {
		return err
	}
	fields := strings.Fields(string(sumFile))
	if len(fields) == 0 {
		return fmt.Errorf("empty checksum file: %s.sha256", url)
	}

	body, err := httpGet(ctx, url)
	if err != nil {
		return err
	}
	defer body.Close()

	verifying, err := verifier.VerifyingReader(body, bytes.NewReader(signature), crypto.Auto)
	if err != nil {
		return fmt.Errorf("invalid signature file %s.asc: %w", url, err)
	}

	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()

	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(out, hash), verifying); err != nil {
		return err
	}
	result, err := verifying.VerifySignature()
	if err != nil {
		return fmt.Errorf("invalid signature file %s.asc: %w", url, err)
	}
	if err := signatureError(result); err != nil {
		return fmt.Errorf("signature verification failed for %s: %w", url, err)
	}
	if got := hex.EncodeToString(hash.Sum(nil)); got != fields[0] {
		return fmt.Errorf("checksum mismatch for %s: got %s, want %s", url, got, fields[0])
	}
	return out.Close()
}

// signatureError explains why a detached signature did not verify.
func signatureError(result *crypto.VerifyResult) error {
	sigErr := result.SignatureErrorExplicit()
	if sigErr == nil {
		return nil
	}
	switch sigErr.Status {
	case constants.SIGNATURE_NO_VERIFIER:
		return fmt.Errorf("not signed by the Alpine release key %s", alpineSigningKeyFingerprint)
	case constants.SIGNATURE_NOT_SIGNED:
		return errors.New("signature file contains no signature")
	}
	return fmt.Errorf("signature does not match the tarball: %w", *sigErr)
}
