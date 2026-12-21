# Contributing to Anvil

`anvil` is a Go CLI (Cobra, with a Bubble Tea TUI for interactive use) that
builds, installs, tests and signs microVM kernels. It is meant to be driven from
a shell or a script as well as by hand. Run `anvil skills list` for usage guides.

## Layout

| Path | Contents |
|------|----------|
| `cmd/` | CLI commands: flags, output, prompts |
| `pkg/` | Logic: kernel builds, rootfs, Firecracker, signing, config |
| `cmd/skills/docs/` | Guides embedded in the binary |
| `configs/` | Kernel configurations |
| `.mise/tasks/` | Build, test and docs tasks |

## Build and test

Use the `mise` tasks rather than `go build` or `go test`, so builds get the same
flags, version stamp and checks as CI.

```sh
mise ci                                      # lint, unused code, tests
mise run build && mise run install:local     # build and install
mise tasks                                   # list all tasks
```

Binaries are built with `CGO_ENABLED=0`. Tests use the race detector, so they
need `gcc`. Rootfs tests need `mke2fs` (and `fakeroot` when not root).

When you try out a change by hand, test the binary you just built and installed
(`anvil version` shows its commit), and point it at a temporary directory for
config and keys so your real `anvil.yaml` and signing keys are left alone.

## Conventions

- Logic goes in `pkg/`; `cmd/` stays thin. Shell scripts only for build tasks.
- Every command must work without a terminal. Never require a TUI prompt.
- Read commands take `--json` (`cmdutil.JSONFlag`, `cmdutil.WriteJSON`), and
  stdout then holds only the JSON.
- Secrets come from the environment or stdin, never from arguments.
- When you add or change a command, update the matching skill and
  `docs/usage.md`.
- Known bugs are tracked in `docs/remaining-bugs.md`.
- Do not write issue or bug numbers from other trackers as `#N` in commit
  messages. The release notes turn them into links to GitHub issues that do not
  exist.
- Upstream stays on 0.x: no `type!:` or `BREAKING CHANGE` commits without the
  maintainer's agreement, since they make the release tooling cut a major
  version.
