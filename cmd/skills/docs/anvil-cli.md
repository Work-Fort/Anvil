---
name: anvil-cli
description: Run anvil from a shell - modes, JSON output, and the command map.
---

# Anvil CLI

`anvil` builds, installs, tests and signs microVM kernels. Every task is a
command; `anvil <command> --help` lists its flags.

## Scripting

- Add `--json` to read commands for machine-readable output.
- Exit status is 0 on success and non-zero on failure; errors go to stderr.
- Without a terminal no TUI is started. Pass `--use-tui=false` to force this.

## Modes

Repo mode applies when the working directory has an `anvil.yaml`; otherwise
anvil uses user mode. Run from a repo, or pass `--repo <dir>` (relative paths
in other arguments then resolve from `<dir>`, as with `git -C`).

```sh
anvil context --json          # mode and resolved directories
anvil doctor --json           # missing host tools
anvil config list
anvil config set <key> <value>
```

Never change configuration or keys in a production repo to try something out.
Use a temporary directory and `anvil init` there.

## Commands

| Task | Command |
|------|---------|
| Installed kernels | `anvil kernel list --json`, `anvil kernel info <installed-version> --json` |
| Check a version on kernel.org | `anvil kernel version-check [v] --json` |
| Download, default, remove | `anvil kernel get|set|remove <v>` |
| Build and install | `anvil kernel build`, `anvil kernel install <v>` |
| Kernel .config files | `anvil kernel config get|set|list|diff` |
| Archive | `anvil archive add|list|get` |
| Firecracker | `anvil firecracker versions|get|set|list|remove|create-rootfs|test` |
| Signing | `anvil signing ...` |
| Free space | `anvil clean build|rootfs|kernel|firecracker` |
