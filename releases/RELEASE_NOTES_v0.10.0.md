# ts-ssh v0.10.0

Use `-ephemeral` for one-off SSH and SCP sessions. Existing commands continue to reuse your saved Tailscale login.

```bash
ts-ssh -ephemeral user@hostname
ts-ssh -ephemeral -scp file.txt user@hostname:/tmp/
```

## How temporary sessions work

Each invocation registers a fresh Tailscale node with an in-memory identity. The client ignores `-tsnet-dir`, disables Tailscale diagnostic uploads for that process, and keeps supporting files in a private temporary directory. It attempts logout on exit and removes that directory. A crash or forced termination can leave temporary files behind. If logout fails, the control server determines when the inactive node expires.

For automation, supply an ephemeral Tailscale auth key through `TS_AUTHKEY` from a secret store. SSH keys, known_hosts, transferred files, and optional audit logs remain separate. Use a trusted computer even for temporary sessions.

## Upgrade notes

- A new host key requires confirmation from a terminal. Provision verified known_hosts entries for unattended jobs. The client refuses to append to a symlinked known_hosts file.
- On Unix, restrict private key permissions to the owner, for example with `chmod 600 ~/.ssh/id_ed25519`.
- SCP rejects remote paths containing dollar signs, backticks, control characters, or a leading hyphen.
- An empty SOCKS5 bind address now uses loopback. An explicit non-loopback bind displays a warning. The proxy only accepts clients offering the supported no-authentication method.
- Verbose output omits remote command arguments. Treat connection logs as sensitive.

## Downloads

Choose a compressed archive for your platform. Each includes the executable, MIT license, and these notes.

| Platform | Intel / AMD 64-bit | ARM64 |
|---|---|---|
| Linux | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.10.0/ts-ssh-v0.10.0-linux-amd64.tar.gz) | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.10.0/ts-ssh-v0.10.0-linux-arm64.tar.gz) |
| macOS | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.10.0/ts-ssh-v0.10.0-darwin-amd64.tar.gz) | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.10.0/ts-ssh-v0.10.0-darwin-arm64.tar.gz) |
| Windows | [zip](https://github.com/derekg/ts-ssh/releases/download/v0.10.0/ts-ssh-v0.10.0-windows-amd64.zip) | [zip](https://github.com/derekg/ts-ssh/releases/download/v0.10.0/ts-ssh-v0.10.0-windows-arm64.zip) |
| FreeBSD | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.10.0/ts-ssh-v0.10.0-freebsd-amd64.tar.gz) | — |
| OpenBSD | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.10.0/ts-ssh-v0.10.0-openbsd-amd64.tar.gz) | — |

Compare the downloaded archive’s SHA-256 digest with [archives.sha256](https://github.com/derekg/ts-ssh/releases/download/v0.10.0/archives.sha256). The standalone executables use [checksums.sha256](https://github.com/derekg/ts-ssh/releases/download/v0.10.0/checksums.sha256). GitHub’s **Source code** links contain the tagged source.

[Changes since v0.9.1](https://github.com/derekg/ts-ssh/compare/v0.9.1...v0.10.0)
