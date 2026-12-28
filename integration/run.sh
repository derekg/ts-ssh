#!/bin/sh
set -eu
suite=$(mktemp -d)
trap 'rm -rf "$suite"' EXIT
export CGO_ENABLED=0 GOOS=linux
go build -trimpath -o "$suite/client" .
go test -trimpath -ldflags='-s -w' -tags integration -c -o "$suite/check" ./integration
cp integration/fixture.sh "$suite/"
if [ "${RUNNER:-docker}" = bwrap ]; then
    unshare -Urn sh integration/bwrap.sh "$suite"
    exit
fi
chmod 755 "$suite" "$suite/client" "$suite/check"
chmod 644 "$suite/fixture.sh"
# tsnet considers loopback-only containers offline.
network=$(docker network create --internal "ts-ssh-$(basename "$suite")")
trap 'docker network rm "$network" >/dev/null; rm -rf "$suite"' EXIT
test_image() {
    image=$(docker build -q --build-arg DEBIAN="$1" - < integration/Dockerfile)
    docker run --rm --network "$network" --read-only --cap-drop ALL --security-opt no-new-privileges \
        --tmpfs /tmp:mode=1777 --mount "type=bind,source=$suite,target=/suite,readonly" "$image" "$2"
}
test_image trixie mlkem768x25519-sha256
test_image bookworm curve25519-sha256
