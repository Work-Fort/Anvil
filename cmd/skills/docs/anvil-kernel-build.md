---
name: anvil-kernel-build
description: Build, monitor, install and test a kernel from a shell.
---

# Building a kernel

Builds run in the foreground and take a long time. Run them in the background
with your shell and read the log file while they run.

```sh
anvil doctor --arch x86_64
anvil kernel version-check <version> --json
anvil kernel build --version <version> --arch x86_64 \
  --config configs/microvm-kernel-x86_64.config \
  --json > build.json 2> build.err
```

With `--json`, build output goes to stderr and to the log file
(`<kernel_build_dir>/build-<arch>.log`, or `--log-file`), and a JSON summary is
printed to stdout on success. `anvil context --json` shows `kernel_build_dir`.

- `--profile firecracker` or `--profile kata` adds the options that guest needs
  and fails if any is dropped. It needs no `--config`. Pass the same
  `--profile` to `kernel install` and `archive add`.
- `--version` takes `X.Y.Z` (older releases too) or a series such as `6.18`.
- In a repo with `kernels.config` set in `anvil.yaml`, `--config` is optional.
- Outside repo mode `--config` or `--profile` is required.
- Only one build can run per build directory; a second one is refused.
- To cancel, interrupt the `anvil kernel build` process.
- A cached build is not rebuilt without `--force-rebuild`.

## After the build

```sh
anvil kernel install <version> --arch x86_64 --json       # prints installed_version
anvil firecracker test --kernel-version <installed_version> --json   # needs /dev/kvm
anvil archive add <version> --arch x86_64                  # repo mode
```

An install gets its own timestamped name (`<version>-<timestamp>`). `kernel
info`, `kernel set`, `kernel remove` and `firecracker test` take that name;
`kernel list --json` shows it.
