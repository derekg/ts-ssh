# ts-ssh v0.9.1

**SCP users should upgrade.** An unsuccessful download could replace an existing local file with empty or partial data. The client now discards incomplete downloads and reports errors when closing or renaming a file.

## Downloads

Each binary archive includes the executable, MIT license, and these notes. No Go or Node.js installation is required to run the binary.

| Platform | Intel / AMD 64-bit | ARM64 |
|---|---|---|
| Linux | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.9.1/ts-ssh-v0.9.1-linux-amd64.tar.gz) | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.9.1/ts-ssh-v0.9.1-linux-arm64.tar.gz) |
| macOS | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.9.1/ts-ssh-v0.9.1-darwin-amd64.tar.gz) | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.9.1/ts-ssh-v0.9.1-darwin-arm64.tar.gz) |
| Windows | [zip](https://github.com/derekg/ts-ssh/releases/download/v0.9.1/ts-ssh-v0.9.1-windows-amd64.zip) | [zip](https://github.com/derekg/ts-ssh/releases/download/v0.9.1/ts-ssh-v0.9.1-windows-arm64.zip) |
| FreeBSD | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.9.1/ts-ssh-v0.9.1-freebsd-amd64.tar.gz) | — |
| OpenBSD | [tar.gz](https://github.com/derekg/ts-ssh/releases/download/v0.9.1/ts-ssh-v0.9.1-openbsd-amd64.tar.gz) | — |

Compare the downloaded archive’s SHA-256 digest with [archives.sha256](https://github.com/derekg/ts-ssh/releases/download/v0.9.1/archives.sha256). The standalone executables retain their original [checksums.sha256](https://github.com/derekg/ts-ssh/releases/download/v0.9.1/checksums.sha256). GitHub’s **Source code** links contain the tagged source.

## Verification

- Tested the CLI on an isolated Tailnet with OpenSSH 10.0 using hybrid ML-KEM/X25519 and OpenSSH 9.2 using Curve25519. Host authentication still uses classical signatures.
- Verified IPv4 and IPv6 commands, SOCKS5 forwarding, changed and revoked host keys, binary SCP transfers, and interrupted downloads.
- Added pull request and nightly checks for race detection, module verification, Go vet, vulnerability scanning, and OpenSSH integration.

[CI results](https://github.com/derekg/ts-ssh/actions/runs/52214401031) · [Changes since v0.9.0](https://github.com/derekg/ts-ssh/compare/v0.9.0...v0.9.1)
