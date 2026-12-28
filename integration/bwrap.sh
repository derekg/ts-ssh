#!/bin/sh
set -eu
# Only configure the new network namespace created by run.sh.
test "$(id -u)" = 0 && test "$(ip -o link show | wc -l)" = 1 || exit 1
ip link set lo up
ip link add test0 type dummy
ip addr add 192.0.2.1/24 dev test0
ip link set test0 up
suite=$1
printf 'tester:x:1000:1000::/tmp/home:/bin/sh\n' > "$suite/passwd"
printf 'tester:x:1000:\n' > "$suite/group"
for kex in mlkem768x25519-sha256 curve25519-sha256; do
    bwrap --unshare-all --share-net --die-with-parent --new-session --clearenv \
        --uid 1000 --gid 1000 --setenv PATH /usr/bin:/bin \
        --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib \
        --symlink usr/lib64 /lib64 --dev /dev --proc /proc --tmpfs /tmp \
        --ro-bind "$suite" /suite --ro-bind "$suite/passwd" /etc/passwd \
        --ro-bind "$suite/group" /etc/group --chdir /tmp \
        /bin/sh /suite/fixture.sh "$kex"
done
