#!/bin/bash
# Package an existing, verified release without rebuilding the executables.
set -euo pipefail
version=${1:?usage: scripts/package-release.sh vX.Y.Z}
cd "$(dirname "$0")/../releases/$version"
sha256sum -c checksums.sha256
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
install -m 644 ../../LICENSE "$stage/LICENSE"
install -m 644 "../RELEASE_NOTES_$version.md" "$stage/RELEASE_NOTES.md"
archives=()
while read -r hash binary; do
    case "$binary" in
        ts-ssh-"$version"-windows-*.exe)
            archive="${binary%.exe}.zip"
            install -m 755 "$binary" "$stage/ts-ssh.exe"
            (cd "$stage" && 7z a -tzip -mtc=off -mtm=off "$archive" ts-ssh.exe LICENSE RELEASE_NOTES.md >/dev/null)
            ;;
        ts-ssh-"$version"-*)
            archive="$binary.tar.gz"
            install -m 755 "$binary" "$stage/ts-ssh"
            tar --owner=0 --group=0 --mtime=@0 -C "$stage" -czf "$stage/$archive" ts-ssh LICENSE RELEASE_NOTES.md
            ;;
        *) echo "Unexpected binary name: $binary" >&2; exit 1 ;;
    esac
    archives+=("$archive")
done < checksums.sha256
(cd "$stage" && sha256sum "${archives[@]}" > archives.sha256)
for archive in "${archives[@]}" archives.sha256; do
    mv "$stage/$archive" .
done
sha256sum -c archives.sha256
