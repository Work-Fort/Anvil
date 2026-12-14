---
name: anvil-signing
description: Manage the release signing key and sign or verify artifacts without prompts.
---

# Signing

The key password comes from `ANVIL_SIGNING_PASSWORD`. If it is already set, do
not add it to commands. Never put a password or passphrase in an argument, a
log or a file in the repo.

```sh
anvil signing list --json
anvil signing check-expiry --days 60 --json
anvil signing sign <dir>
anvil signing verify <dir>
anvil signing generate --name "<name>" --email "<email>"
anvil signing rotate --name "<name>" --email "<email>"
```

Without a terminal, `export` and `import` read the backup passphrase from
standard input. `export` also needs `ANVIL_SIGNING_PASSWORD` set, so that the
passphrase is the only thing read from the pipe.

`rotate` and `remove` change the live key. Ask before running them on a
production repo.
