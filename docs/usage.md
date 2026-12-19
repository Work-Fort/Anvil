# CLI Reference

## Global Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-l, --log-level` | `debug` | Log level: `disabled`, `debug`, `info`, `warn`, `error` |
| `--use-tui` | `true` | Enable terminal UI mode |
| `--repo` | | Run in this repository (a directory with `anvil.yaml`) |

Read commands accept `--json`. `anvil skills list` prints guides for scripting.

---

## anvil kernel build

Build a microVM kernel from source. Downloads kernel source from kernel.org, verifies integrity, and builds with Firecracker-optimized configuration.

**Alias:** `anvil build-kernel`

```
anvil kernel build [version] [flags]
```

| Flag | Default | Description |
|------|---------|-------------|
| `-a, --arch` | host arch | Target architecture: `x86_64`, `aarch64`, or `all` |
| `-c, --config` | | Custom kernel config file |
| `-f, --force-rebuild` | `false` | Force rebuild even if cached build exists |
| `-q, --verification-level` | `high` | Verification level: `high`, `medium`, `disabled` |
| `-v, --version` | latest | `X.Y.Z` release, a series such as `6.18`, or `latest` |
| `-p, --profile` | | Guest profile: `firecracker` or `kata` |
| `--log-file` | `<kernel build dir>/build-<arch>.log` | Also write build output here |
| `--json` | `false` | Print a summary on stdout; build output goes to stderr |

An `X.Y.Z` version builds that release, including older point releases. A
series such as `6.18` builds its newest release.

`high` verification fails if the kernel.org signing key cannot be imported or
the signature does not come from it. `medium` checks SHA-256 only.

### Profiles

A profile adds the options its guest needs to a base config: `--config`, else
the repository's config, else the embedded Firecracker config. The build fails
if `make olddefconfig` drops any of them.

| Profile | Adds |
|---------|------|
| `firecracker` | virtio over MMIO, vsock, ext4, EROFS |
| `kata` | the above, plus virtio over PCI, virtiofs, NVDIMM DAX, btrfs, overlayfs and, on x86_64, PVH boot |

Each profile keeps its own build cache. Pass the same `--profile` to
`kernel install` and `archive add`. An archived profile build is listed as
`<version>-<profile>`, such as `6.18.62-kata`.

**Examples:**

```bash
# Build the kernel a Kata cluster is pinned to
anvil kernel build --version 6.18.62 --profile kata

# Build latest stable kernel
anvil kernel build

# Build a specific version
anvil kernel build --version 6.12.0

# Build for aarch64 (experimental)
anvil kernel build --arch aarch64 --version 6.12.0

# Build with a custom config
anvil kernel build --config ./my-kernel.config
```

---

## anvil kernel

Manage locally installed Firecracker kernel binaries.

### anvil kernel get

Download a kernel from GitHub releases, or build from source if unavailable.

**Alias:** `download`

```
anvil kernel get [version]
```

```bash
anvil kernel get          # Get latest
anvil kernel get 6.12.0   # Get specific version
```

### anvil kernel versions

Show available kernel versions from GitHub releases.

```
anvil kernel versions
```

### anvil kernel list

List locally installed kernel versions.

```
anvil kernel list
```

### anvil kernel set

Set a kernel version as the default.

**Alias:** `default`

```
anvil kernel set [version]
```

### anvil kernel remove

Remove a locally installed kernel version.

```
anvil kernel remove [version]
```

---

## anvil firecracker

Manage Firecracker binaries and run VMs.

### anvil firecracker get

Download a Firecracker binary from GitHub releases.

**Alias:** `download`

```
anvil firecracker get [version]
```

### anvil firecracker versions

Show available Firecracker versions.

```
anvil firecracker versions
```

### anvil firecracker list

List locally installed Firecracker versions.

```
anvil firecracker list
```

### anvil firecracker set

Set a Firecracker version as the default.

```
anvil firecracker set [version]
```

### anvil firecracker remove

Remove a locally installed Firecracker version.

```
anvil firecracker remove [version]
```

### anvil firecracker create-rootfs

Create an Alpine Linux-based ext4 rootfs image for Firecracker VMs.

**Alias:** `mkrootfs`

```
anvil firecracker create-rootfs [flags]
```

| Flag | Default | Description |
|------|---------|-------------|
| `--alpine-version` | `3.23` | Alpine Linux version (major.minor) |
| `--alpine-patch` | `3` | Alpine Linux patch version |
| `--binary-path` | current binary | Path to binary to inject |
| `--binary-dest` | `/usr/bin/vsock-server` | Destination path in rootfs |
| `--inject-binary` | `false` | Inject binary into rootfs |
| `-f, --force` | `false` | Overwrite existing file |
| `-o, --output` | `~/.local/share/anvil/alpine-rootfs.ext4` | Output file path |
| `-s, --size` | `512` | Size in MB |

### anvil firecracker test

Run an end-to-end integration test of Firecracker with vsock.

```
anvil firecracker test [flags]
```

| Flag | Default | Description |
|------|---------|-------------|
| `--kernel-version` | default kernel | Kernel version to test |
| `--rootfs` | `~/.local/share/anvil/alpine-rootfs.ext4` | Path to rootfs image |
| `--boot-timeout` | `10s` | Timeout for VM boot |
| `--ping-timeout` | `10s` | Timeout for vsock ping |

---

## anvil config

Manage anvil configuration. Configuration precedence (highest to lowest):

1. Environment variables (`ANVIL_*`)
2. Local config (`./anvil.yaml`)
3. User config (`~/.config/anvil/config.yaml`)
4. Defaults

By default, operates on local config. Use `--global` to operate on user config.

### anvil config list

List all configuration values.

```
anvil config list
```

### anvil config get

Get a configuration value.

```
anvil config get <key>
```

### anvil config set

Set a configuration value.

```
anvil config set <key> <value>
```

### anvil config unset

Remove a configuration value.

```
anvil config unset <key>
```

### anvil config schema

Export the configuration schema.

```
anvil config schema
```

---

## anvil signing

Manage PGP signing keys for artifact signing.

### anvil signing generate

Generate a new PGP signing key.

```
anvil signing generate
```

### anvil signing list

List all signing keys.

```
anvil signing list
```

### anvil signing sign

Sign release artifacts.

```
anvil signing sign
```

### anvil signing verify

Verify release artifact signatures.

```
anvil signing verify
```

### anvil signing export

Export an encrypted backup of the signing key.

```
anvil signing export
```

### anvil signing import

Import a signing key from an encrypted backup.

```
anvil signing import
```

### anvil signing import-key

Import a public key.

```
anvil signing import-key
```

### anvil signing rotate

Rotate the signing key.

```
anvil signing rotate
```

### anvil signing check-expiry

Check if signing keys are expiring soon.

```
anvil signing check-expiry
```

### anvil signing remove

Remove a signing key.

```
anvil signing remove
```

---

## anvil init

Initialize the current directory as a kernel release/signing repository. In interactive mode (default), launches a step-by-step wizard.

```
anvil init [flags]
```

| Flag | Default | Description |
|------|---------|-------------|
| `--key-name` | | Signing key name (required in non-interactive mode) |
| `--key-email` | | Signing key email (required in non-interactive mode) |
| `--key-expiry` | `1y` | Key expiry duration (`0`=never, `1y`, `2y`, `5y`) |
| `--key-format` | `armored` | Private key format: `armored`, `binary` |
| `--history-format` | `armored` | Public key history format: `armored`, `binary` |
| `--archive-location` | `archive` | Local archive directory (relative path inside repo) |

Non-interactive mode reads the key encryption password from `ANVIL_SIGNING_PASSWORD` or stdin.

---

## anvil clean

Clean cached data.

### anvil clean build-kernel

Clean kernel source and build artifacts.

### anvil clean kernel

Clean installed kernel data.

### anvil clean firecracker

Clean Firecracker data.

### anvil clean rootfs

Clean rootfs images.

---

## anvil vsock

Manage vsock communication between host and Firecracker VMs.

### anvil vsock server

Start a vsock JSON-RPC server inside a VM.

```
anvil vsock server
```

### anvil vsock client

Send a ping to a vsock server.

```
anvil vsock client
```

---

## anvil update

Update the anvil binary to the latest version from GitHub releases. Verifies PGP signature and SHA256 checksum before replacing the binary.

```
anvil update
```

---

## anvil version

Display the current version of anvil.

```
anvil version
```

---

## anvil kernel install / info / config

```bash
anvil kernel install <version> --arch x86_64     # from the build cache
anvil kernel info <installed-version> --json   # name printed by install
anvil kernel config get <file> CONFIG_VIRTIO
anvil kernel config set <file> CONFIG_TUN y
anvil kernel config list <file> --filter virtio
anvil kernel config diff <file-a> <file-b>
```

## anvil archive

Needs `kernels.archive.location` in the repository's `anvil.yaml`.

```bash
anvil archive add <version> --arch x86_64
anvil archive list --json
anvil archive get <version> --arch x86_64
```

## anvil context / doctor / skills

```bash
anvil context --json          # mode and resolved directories
anvil doctor --arch aarch64   # missing host tools
anvil skills list
anvil skills show anvil-cli
```
