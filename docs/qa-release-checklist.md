# Anvil Release QA Checklist

> Reusable end-to-end QA process for major releases. Run through each section in order — later sections depend on earlier ones.

## Prerequisites

- [ ] `ANVIL_SIGNING_PASSWORD` is set in the environment (inherited by the CLI)
- [ ] `mise ci` passes (lint, vet, staticcheck, tests)
- [ ] Binary rebuilt and installed (`mise run build && mise run install:local`)
- [ ] `anvil version` matches the commit under test
- [ ] `anvil doctor` reports nothing missing
- [ ] Clean working tree (`git status` shows no unexpected changes)

---

## 1. Configuration System

Test in a temp repo so you never modify production config:

```bash
export CONFIGDIR=$(mktemp -d)
cd "$CONFIGDIR"
anvil init \
  --key-name "QA Config Test" --key-email "qa@test.com" --use-tui=false
```

### CLI (run from $CONFIGDIR)

- [ ] `anvil config list` — shows all config values with sources
- [ ] `anvil config get signing.key.name` — returns correct value and source
- [ ] `anvil config set log-level info` — sets value, verify with `config get`
- [ ] `anvil config set log-level debug` — restore default
- [ ] `anvil config unset log-level` — removes override, falls back to default
- [ ] `anvil config schema` — outputs valid JSON Schema

### JSON and `--repo`

- [ ] `anvil context --repo "$CONFIGDIR" --json` — mode=repo, paths listed
- [ ] `anvil config list --repo "$CONFIGDIR" --json` — array of key, value, source
- [ ] `anvil config get signing.key.name --json` — matches the plain output

Clean up:

```bash
rm -rf "$CONFIGDIR"
```

---

## 2. Kernel Version Discovery

### CLI

- [ ] `anvil kernel versions` — lists available versions from kernel.org
- [ ] `anvil kernel version-check <latest>` — exits 0, reports buildable
- [ ] `anvil kernel version-check 1.0.0` — exits 1, reports not buildable
- [ ] `anvil kernel list` — lists installed kernels (may be empty)

### JSON

- [ ] `anvil kernel version-check <latest> --json` — buildable=true
- [ ] `anvil kernel list --json` — matches the plain output
- [ ] `anvil doctor --json` — kernel_build.ready=true

---

## 3. Kernel Build

Pick a recent stable version (e.g. the latest from step 2).

Run from the anvil source repo (or pass `--repo`) so the Firecracker-compatible
configs in `configs/` are used.

### x86_64 Build

- [ ] `anvil kernel build --version <version> --arch x86_64 --config configs/microvm-kernel-x86_64.config --json` — exits 0, prints stats and log_file
- [ ] The log file holds the build output
- [ ] A second build started while one is running is refused

### aarch64 Build (cross-compile)

- [ ] `anvil doctor --arch aarch64` — kernel build ready
- [ ] `anvil kernel build --version <version> --arch aarch64 --config configs/microvm-kernel-aarch64.config --json` — exits 0

### Install

- [ ] `anvil kernel install <version> --arch x86_64` — installs from cache
- [ ] `anvil kernel info <installed_version> --json` — shows files, is_default=true
- [ ] `anvil kernel install <version> --arch aarch64` — installs aarch64 from cache
- [ ] `anvil kernel list` — shows the version

### Kernel Config Tools

- [ ] `anvil kernel config list configs/microvm-kernel-x86_64.config` — lists options
- [ ] `anvil kernel config get configs/microvm-kernel-x86_64.config CONFIG_VIRTIO` — prints the value
- [ ] `anvil kernel config list configs/microvm-kernel-x86_64.config --filter VIRTIO` — filtered results
- [ ] `anvil kernel config diff configs/microvm-kernel-x86_64.config configs/microvm-kernel-aarch64.config` — lists differences

---

## 4. Signing

Test in an isolated temp repo so you never touch production keys:

```bash
export TESTDIR=$(mktemp -d)
cd "$TESTDIR"
anvil init \
  --key-name "QA Test" --key-email "qa@test.com" --use-tui=false
```

### CLI (run from $TESTDIR)

- [ ] `anvil signing list` — shows key(s)
- [ ] `anvil signing check-expiry` — reports all_valid or warns
- [ ] `anvil signing check-expiry --days 365` — broader check window

### JSON

- [ ] `anvil signing list --json` — key_id, fingerprint, name, email
- [ ] `anvil signing check-expiry --json` — all_valid=true

### Sign & Verify

Create test artifacts to sign:

```bash
mkdir -p "$TESTDIR/artifacts"
echo "hello" > "$TESTDIR/artifacts/test.bin"
sha256sum "$TESTDIR/artifacts/test.bin" > "$TESTDIR/artifacts/SHA256SUMS"
```

- [ ] `cd "$TESTDIR" && anvil signing sign artifacts/` — exits 0
- [ ] `cd "$TESTDIR" && anvil signing verify artifacts/` — exits 0

Clean up:

```bash
rm -rf "$TESTDIR"
```

---

## 5. Firecracker

### Version Management

- [ ] `anvil firecracker versions --json` — lists available versions
- [ ] `anvil firecracker get` — downloads latest (or specify version)
- [ ] `anvil firecracker set <version>` — sets default
- [ ] `anvil firecracker list --json` — installed, is_default=true

### Rootfs Creation

- [ ] `anvil firecracker create-rootfs --inject-binary` — creates the Alpine rootfs
- [ ] Verify the file exists at the reported path

### End-to-End VM Test

- [ ] `anvil firecracker test --json` — success=true
- [ ] Check: boot_time_ms and ping_round_trip_ms are reasonable
- [ ] Check: VM cleaned up (no leftover processes)

---

## 6. Archive & Sign Release

Test in an isolated temp repo:

```bash
export ARCHIVEDIR=$(mktemp -d)
cd "$ARCHIVEDIR"
anvil init \
  --key-name "QA Archive Test" --key-email "qa-archive@test.com" --use-tui=false
```

### Archive

- [ ] `anvil archive add <version> --arch x86_64` — archives x86_64 kernel
- [ ] `anvil archive add <version> --arch aarch64` — archives aarch64 kernel
- [ ] `anvil archive list --json` — shows both
- [ ] `anvil archive get <version> --arch x86_64` — returns details
- [ ] `anvil archive get <version> --arch aarch64` — returns details

### Sign & Verify archived kernels

- [ ] `cd "$ARCHIVEDIR" && anvil signing sign archive/x86_64/<version>` — exits 0
- [ ] `cd "$ARCHIVEDIR" && anvil signing verify archive/x86_64/<version>` — exits 0
- [ ] `cd "$ARCHIVEDIR" && anvil signing sign archive/aarch64/<version>` — exits 0
- [ ] `cd "$ARCHIVEDIR" && anvil signing verify archive/aarch64/<version>` — exits 0

Clean up:

```bash
rm -rf "$ARCHIVEDIR"
```

---

## 7. Clean Operations

> Run these last — they remove data created in earlier steps.

### Non-default cleanup

- [ ] `anvil clean build` — cleans build cache
- [ ] `anvil clean rootfs` — removes rootfs images

### Default protection

If multiple kernel/firecracker versions are installed:

- [ ] `anvil clean kernel --help` / `anvil clean firecracker --help` — note the flag that removes inactive versions, then run it
- [ ] `anvil kernel list` — default kernel still present
- [ ] `anvil firecracker list` — default still present

---

## 8. Init Command (fresh repo test)

Test in a temporary directory:

```bash
INITDIR=$(mktemp -d)
cd "$INITDIR"
anvil init \
  --key-name "Test" --key-email "test@test.com" --use-tui=false
```

- [ ] Creates `anvil.yaml`
- [ ] Creates `configs/kernel-x86_64.config`
- [ ] Creates `configs/kernel-aarch64.config`
- [ ] Both kernel configs contain `CONFIG_VIRTIO_MMIO=y`, `CONFIG_VIRTIO_BLK=y` and `CONFIG_EXT4_FS=y`
- [ ] Creates `.gitignore`
- [ ] Generates signing key

Clean up temp directory after.

---

## 9. Context Switching

```bash
export CTXDIR=$(mktemp -d)
cd "$CTXDIR"
anvil init \
  --key-name "QA Context Test" --key-email "qa-ctx@test.com" --use-tui=false
```

- [ ] `anvil context` — mode=repo
- [ ] `cd /tmp && anvil context` — mode=user
- [ ] `cd /tmp && anvil context --repo "$CTXDIR"` — mode=repo

Clean up:

```bash
rm -rf "$CTXDIR"
```

---

## 10. Skills and Backwards Compatibility

- [ ] `anvil skills list` — lists the embedded guides
- [ ] `anvil skills show anvil-cli` — prints the guide
- [ ] `anvil build-kernel --help` — works (hidden alias)
- [ ] `anvil clean build-kernel --help` — works (alias for `clean build`)

---

## Sign-Off

| Area | Passed | Notes |
|------|--------|-------|
| Configuration | | |
| Kernel Discovery | | |
| Kernel Build | | |
| Signing | | |
| Firecracker | | |
| Archive | | |
| Clean Operations | | |
| Init | | |
| Context | | |
| Skills / Compat | | |

**Tested by:** _______________
**Date:** _______________
**Version/Commit:** _______________
