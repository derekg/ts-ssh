# ts-ssh v0.9.1

**SCP users should upgrade.** Earlier versions could replace an existing local file with an empty or incomplete file when a download failed. The client now discards incomplete downloads and reports failures to close or rename the downloaded file.

## Testing

- Added an isolated Tailnet with a real OpenSSH server. Tests run the CLI over IPv4 and IPv6, verify changed and revoked host keys are rejected, exercise SOCKS5 forwarding, and compare binary SCP transfers byte for byte.
- Added regression tests for missing remote files, interrupted downloads, and failed replacements.
- Added pull request and nightly checks covering the race detector, module verification, vet, vulnerability scanning, and OpenSSH with hybrid and classical key exchange.

## Downloads

Choose the executable for your operating system and architecture. Verify its SHA-256 digest using the matching .sha256 file or checksums.sha256. The ZIP and tar.gz archives contain source code.
