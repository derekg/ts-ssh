# ts-ssh v0.9.0

SSH now prefers the hybrid ML-KEM-768 and X25519 key exchange when the server supports it. Classical key exchange remains available for older servers. Host authentication still uses classical signatures. Thanks to @liuyi-academic for #39 and #40.

## Fixes

- SSH and SCP continue checking valid known_hosts entries when other lines use an unsupported key type. Changed and revoked keys remain blocked.
- An unreadable known_hosts file or one containing only invalid entries now stops the connection. Check the file and verify affected host keys with your administrator before retrying.
- SCP adds the SSH port only once when connecting through Tailscale (#38).
- Corrected the internal classification of Ed25519 and RSA signatures (#37).

## Installation

Source builds require Go 1.27.4 or later. This release updates Tailscale to v1.106.8 and golang.org/x/crypto to v0.62.0.

Download the binary for your platform and its matching .sha256 file. On Linux, for example, run `sha256sum -c ts-ssh-v0.9.0-linux-amd64.sha256` from the download directory.
