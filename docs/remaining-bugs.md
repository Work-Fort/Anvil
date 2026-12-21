# Remaining Bugs

## Bug #14: `anvil init` kernel config templates are empty stubs

**Status:** Fixed: `anvil init` writes the embedded `configs/microvm-kernel-*.config` files

`anvil init` created `configs/kernel-x86_64.config` and `configs/kernel-aarch64.config` with only comments and no CONFIG_* options. A kernel built from them by `make olddefconfig` lacked CONFIG_VIRTIO_MMIO, CONFIG_VIRTIO_BLK and CONFIG_EXT4_FS and could not boot in Firecracker. Init now writes the same configs Anvil builds with (embedded in `configs/embed.go`) under the same file names, which the generated `anvil.yaml` points the kernel build at. Existing files are kept, not overwritten.

## Bug #15: CLI build fails on Ubuntu 26.04 runners (libguestfs 1.58 header vs vendored 1.52 bindings)

**Superseded:** libguestfs and its vendored bindings have since been removed.

**Status:** Fixed — bindings re-vendored at 1.58.1 and all workflows pinned to `ubuntu-26.04` / `ubuntu-26.04-arm`

GitHub's `ubuntu-latest` label moved to Ubuntu 26.04 (Oct 2026), which ships `libguestfs-dev` 1.58.1. The vendored Go bindings in `third_party/libguestfs.org/guestfs` were generated from libguestfs 1.52.0. In upstream libguestfs (1.54+), the `guestfs_application2` struct field `app2_spare1` was renamed to `app2_class`, so cgo fails:

```
third_party/libguestfs.org/guestfs/guestfs.go:301:35: c.app2_spare1 undefined (type *_Ctype_struct_guestfs_application2 has no field or method app2_spare1)
```

First seen in the scheduled "Check Signing Key Expiration" run 40198016923 (2026-10-25). The struct layout is unchanged (same `char *` slot), so this is a compile-time break only, not an ABI break.

**Fix:** Re-vendored `guestfs.go` from Ubuntu 26.04's `golang-guestfs-dev` 1.58.1 package (the test files and `go.mod` are unchanged upstream between 1.52.0 and 1.58.1) and bumped the default vendor version to 1.58.1. Workflows now pin `ubuntu-26.04` / `ubuntu-26.04-arm` instead of floating on `ubuntu-latest`.

**Compatibility note:** Building from source now requires libguestfs >= 1.54 headers (e.g. Ubuntu 26.04, current Arch). Release binaries are unaffected: a binary built on 26.04 needs only GLIBC_2.34 and is lazily bound, so it runs against libguestfs 1.52 on Ubuntu 24.04 (verified with `anvil version`). It references 8 symbols absent from 1.52 (`guestfs_command_out`, `guestfs_sh_out`, etc.) that Anvil never calls.

## Bug #16: rootfs creation is x86_64-only

**Status:** Fixed on the libguestfs-removal branch: the Alpine architecture follows the host and the host glibc loader is no longer copied. Verified on an aarch64 runner (below).

**Verification:** The `aarch64 Host Check` workflow (`.github/workflows/aarch64-check.yml`, job `rootfs`) creates a rootfs on an aarch64 runner and checks that `/bin/busybox` and `/usr/bin/vsock-server` are aarch64 ELF. Passed on 2026-12-21: https://github.com/Work-Fort/Anvil/actions/runs/50910947029/job/157155183620

`pkg/rootfs/rootfs.go` hardcodes the x86_64 Alpine minirootfs URL and uploads the host's `/lib64/ld-linux-x86-64.so.2`. On an aarch64 host the embedded `vsock-server` is arm64 while the userland is x86_64, so the image cannot work. A failed loader upload is only a warning.

## Bug #17: Alpine tarball is unverified and uses a fixed temp path

**Status:** Fixed: private temp directory, SHA-256 check and OpenPGP signature check. The tarball must carry a detached signature (`.asc`) made by the Alpine release key (Natanael Copa, fingerprint `0482 D840 22F5 2DF1 C4E7 CD43 293A CD09 07D9 495A`), which is embedded in the binary. A compromised mirror is now detected: it cannot produce a valid signature, and a missing, bad or wrongly-keyed signature fails `create-rootfs`.

`rootfs.Create` downloads to `$TMPDIR/alpine-minirootfs.tar.gz` with no checksum or signature check. The predictable path lets concurrent runs overwrite each other, and `os.Create` follows a pre-planted symlink.

## Bug #18: x86_64 kernel builds do not cross-compile from aarch64 hosts

**Status:** Fixed: `ARCH` and `CROSS_COMPILE` follow the host and target (unit tested, and verified on an aarch64 runner below)

**Verification:** The `aarch64 Host Check` workflow (`.github/workflows/aarch64-check.yml`, job `cross-kernel`) builds an x86_64 kernel on an aarch64 runner and checks that `vmlinux` is an x86-64 ELF. Passed on 2026-12-21: https://github.com/Work-Fort/Anvil/actions/runs/50910947029/job/157155184083

`pkg/kernel/build.go` passes `ARCH`/`CROSS_COMPILE` only for aarch64 targets. An x86_64 target on an aarch64 host runs plain `make`, which builds for the host architecture. The aarch64 path also hardcodes `CROSS_COMPILE=aarch64-linux-gnu-`, even on native aarch64 hosts that may not have that prefixed toolchain.

## Bug #19: AGENTS.md and README describe a Taskfile layout that no longer exists

**Status:** Fixed on the bash-first CLI branch

Both document `task ...` commands and `tasks/` namespaces. The repo uses `mise` tasks in `.mise/tasks/`. CLAUDE.md tells agents to read AGENTS.md, so they are given wrong build commands.

## Bug #20: `create-rootfs --inject-binary` installs vsock-server as `/usr/bin/anvil`

**Status:** Fixed: `--binary-dest` defaults to `/usr/bin/vsock-server`

The CLI's `--binary-dest` default is `/usr/bin/anvil`, but the binary injected by default is the embedded `vsock-server`, and `rootfs.Create` defaults to `/usr/bin/vsock-server`. CLI-made images therefore differ from the ones `firecracker test` and MCP create.

## Bug #21: `signing remove <key-id>` ignores the key ID

**Status:** Fixed: the ID (or fingerprint) must match the current key, otherwise nothing is removed

`cmd/signing/remove.go` requires a key ID, prints it, then calls `signing.RemoveKey()` with no argument, which removes the current key whatever ID was given.

## Bug #22: `config get|list` print `github-token` in clear text

**Status:** Fixed: secret keys are shown as `<redacted>` unless `--show-secrets` is passed

Scripts and agents that dump the configuration (plain or `--json`) expose the token in their logs. The removed MCP tools did the same.

## Bug #23: repo config error example omits a required key

**Status:** Fixed

The "Example minimal config" printed for missing repo keys (`pkg/config/viper.go`) lists only `kernels.config.*`, but `kernels.archive.location` is also required.

## Bug #24: only the newest release of each kernel series can be built by default

**Status:** Fixed: an `X.Y.Z` release is used as given; only a series or `latest` consults `releases.json`

`ValidateVersion` checks `releases.json`, which lists only the latest release of each series. On 2026-12-13 it has 6.18.67, so 6.18.62 (the guest kernel the Kata cluster runs) is rejected, although its tarball is still published. Pinned, reproducible builds need a check that accepts older point releases.

## Bug #25: `master` does not build from a clean checkout (`cmd/archive` missing)

**Status:** Fixed

The unanchored `archive/` rule in `.gitignore`, meant for the signed release archive at the repository root, also matched `cmd/archive/`. The package added with the bash-first CLI (anvil#3) was therefore never committed, while `cmd/root.go` imports it. CI passed only in the working tree that still held the files.

**Fix:** Anchored the rule to `/archive/` and restored `cmd/archive/archive.go`. Before merging a change that adds a directory, run `mise run build && mise ci` in a fresh clone.

## Bug #26: `firecracker test` cannot run inside the stock Kata guest

**Status:** Open (environment limitation, reported in #workfort#2886)

The stock Kata 3.27.0-era guest kernel (`vmlinux-6.18.62-211`) is built without `CONFIG_KVM` / `CONFIG_KVM_AMD`, so there is no `/dev/kvm` in the agent container even though the host has nested virtualisation and the guest CPU exposes `svm`. The boot check owed before a release tag needs either an allowlisted KVM execution path or a guest kernel with KVM enabled (a candidate for the Phase 3 `kata` profile; Intel hosts would also need `CONFIG_KVM_INTEL`).

## Bug #27: `mise ci` fails in a fresh clone until `mise run build` has run

**Status:** Fixed: `lint`, `lint:unused`, `test` and `build` depend on a `build:embed` task

`pkg/firecracker/embedded` embeds `vsock-server-standalone`, a generated file that only `mise run build` copies into place. The `lint`, `lint:unused` and `test` tasks do not depend on it, so `mise ci` alone fails with `pattern vsock-server-standalone: no matching files found`.

## Bug #28: `high` verification can pass without a PGP check

**Status:** Fixed

If the autosigner key could not be imported, the build logged a warning and went on with SHA-256 only. A good signature from any key in the keyring was accepted, and checksums were read from the whole file, including text outside the signed block.

## Bug #29: aarch64 kernel configuration is resolved with the host compiler

**Status:** Fixed

`make olddefconfig ARCH=arm64` ran without `CROSS_COMPILE`, so on an x86_64 host compiler-dependent options were decided by the x86_64 compiler.

## Bug #30: first import of the autosigner key always reports a fingerprint mismatch

**Status:** Fixed

The import searched `gpg --fingerprint` output, which spaces the digits, for the unspaced fingerprint. `high` builds on a fresh keyring therefore skipped PGP with a warning (before #28) or failed (after it). The key is now requested by full fingerprint and the signature check names the signer.

## Bug #31: `install:local` fails while `anvil` is running

**Status:** Fixed

`cp` cannot overwrite a running binary (`Text file busy`). The task now uses `install`, which replaces the file.

## Bug #32: an unpublished kernel fails the release workflow instead of skipping

**Status:** Fixed

`build-kernel.yml` captured `version-check --json` with `2>&1`, so the CLI's `Error:` line followed the JSON, `jq` could not parse it, and the run took the infrastructure-error branch. Only stdout is captured now. The same line is in the upstream workflow from before the refactor.

## Bug #33: CLI release notes link issue numbers that do not exist on GitHub

**Status:** Fixed by convention: AGENTS.md forbids these references. Notes already published are unchanged

Commit messages reference Combine issue numbers (`closes #16`, `#21-23`). The release-notes generator turns them into GitHub issue links, so the `cli-v0.1.0` notes contain dead links. No GitHub issues were closed, because none exist under those numbers. Commits bound for upstream should not reference Combine issue numbers.

## Bug #34: `config get|list` report user-config values as `(default)`

**Status:** Fixed: the source is looked up per key in each config file

A value set with `anvil config set --global log-level debug` is written to `~/.config/anvil/config.yaml`, but `anvil config get log-level` prints `log-level = debug (default)` rather than naming the user config file. The same happens for `github-token`. Found while testing Bug #22.

## Bug #35: `--json` output escapes `<` and `>`

**Status:** Fixed: HTML escaping is off in `WriteJSON`, and `doctor` uses it too

`cmdutil.WriteJSON` uses Go's default HTML escaping, so the redacted value prints as `"\u003credacted\u003e"`. It is valid JSON, but hard to read and grep. Turning escaping off (`SetEscapeHTML(false)`) would fix it.

## Bug #36: environment variables for nested config keys are ignored

**Status:** Fixed: `.` is replaced with `_` too

With `ANVIL_SIGNING_KEY_NAME=FromEnv`, `anvil config list` prints `signing.key.name = ACME Kernels (from ENV: ANVIL_SIGNING_KEY_NAME)`: the source names the variable, but the value is still the default. `InitViper` replaces only `-` with `_` in variable names, so viper looks for `ANVIL_SIGNING.KEY.NAME`. Top-level keys such as `ANVIL_USE_TUI` work. Found while fixing Bug #34.

## Bug #37: `anvil init` overwrote existing kernel configs and rollback deleted existing directories

**Status:** Fixed: kernel configs are written only if absent; rollback removes only directories init created

Only `anvil.yaml` was checked before init. An existing `configs/kernel-*.config` was overwritten. If init failed later, the rollback ran `os.RemoveAll` on `configs/`, `keys/` and `keys/history/` even when they existed before, deleting the user's files in them. Found while fixing Bug #14.

## Bug #38: `anvil init` overwrites an existing `.gitignore`

**Status:** Fixed: an existing `.gitignore` is kept and only missing entries are appended; rollback restores its original content

`GenerateRepoFiles` writes `.gitignore` with `os.WriteFile`, replacing a `.gitignore` already in the repo instead of adding to it. If init then fails, the rollback deletes the file, so the original content is lost either way. Found while fixing Bug #14.

## Bug #39: `anvil init` leaves its files behind when key generation fails

**Status:** Fixed: a failed key generation rolls back the repo files (`GenerateRepoFilesWithUndo`), so init can be rerun; `GenerateKey` also removes the key files it wrote when it fails part way. The TUI generates the key before the repo files, so it never had this gap.

In non-interactive mode `cmd/init/init.go` calls `GenerateRepoFiles` and then `signing.GenerateKey`. If key generation fails (for example `keys/` is not writable), the error is returned without any rollback: `anvil.yaml`, the kernel configs and the `.gitignore` changes stay, and running `anvil init` again fails with "already initialized: anvil.yaml already exists". The rollback in `GenerateRepoFiles` only covers failures inside that function. Found while fixing Bug #38.

## Bug #40: a file named `anvil` in the current directory is read as the repo config

**Status:** Fixed: config files are read by explicit path (`./anvil.yaml`, `~/.config/anvil/config.yaml`); `version`, `help` and `skills` skip config loading

`LoadConfig` found the repo config with viper's name search (`SetConfigName("anvil")` + `AddConfigPath(".")`). With a config type set, viper also matches a file with no extension, so `./anvil` (for example the binary itself) was read as config. Every command then failed: a binary gave "failed to read local config file", an empty file gave "repo config file not found: anvil.yaml". The user config had the same issue with a file named `config`. Reported when installing `anvil` on the shared tools.
