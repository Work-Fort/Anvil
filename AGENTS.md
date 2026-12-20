# Agent Guidelines

`anvil` is a Go CLI (Cobra, with a Bubble Tea TUI for interactive use) that
builds, installs, tests and signs microVM kernels. Agents drive it from a shell.
There is no MCP server. Run `anvil skills list` for usage guides.

## Layout

| Path | Contents |
|------|----------|
| `cmd/` | CLI commands: flags, output, prompts |
| `pkg/` | Logic: kernel builds, rootfs, Firecracker, signing, config |
| `cmd/skills/docs/` | Guides embedded in the binary |
| `configs/` | Kernel configurations |
| `.mise/tasks/` | Build, test and docs tasks |

## Build and test

Use `mise` tasks. Do not call `go build` or `go test` directly.

```sh
mise ci                                      # lint, unused code, tests
mise run build && mise run install:local     # build and install
mise tasks                                   # list all tasks
```

Binaries are built with `CGO_ENABLED=0`. Tests use the race detector, so they
need `gcc`. Rootfs tests need `mke2fs` (and `fakeroot` when not root).

## Conventions

- Logic goes in `pkg/`; `cmd/` stays thin. Shell scripts only for build tasks.
- Every command must work without a terminal. Never require a TUI prompt.
- Read commands take `--json` (`cmdutil.JSONFlag`, `cmdutil.WriteJSON`), and
  stdout then holds only the JSON.
- Secrets come from the environment or stdin, never from arguments.
- When you add or change a command, update the matching skill and
  `docs/usage.md`.
- Do not write Combine issue or bug numbers as `#N` in commit messages. The
  release notes turn them into links to GitHub issues that do not exist.
