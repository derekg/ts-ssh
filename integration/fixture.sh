#!/bin/sh
set -eu
export HOME=/tmp/home TS_SSH_FIXTURE=1
umask 077
mkdir -p "$HOME/.ssh"
ssh-keygen -q -t ed25519 -N '' -f /tmp/id
ssh-keygen -q -t ed25519 -N '' -f /tmp/host
cp /tmp/id.pub "$HOME/.ssh/authorized_keys"
# Simulate a remote SCP process dying after sending a partial file.
cat >/tmp/dispatch <<'SCRIPT'
case "$SSH_ORIGINAL_COMMAND" in
    *' -f "/tmp/interrupted"')
        dd bs=1 count=1 of=/dev/null 2>/dev/null
        printf 'C0600 100 interrupted\n'
        dd bs=1 count=1 of=/dev/null 2>/dev/null
        printf 'partial'
        touch /tmp/dropped
        exit 1 ;;
    *) exec /bin/sh -c "$SSH_ORIGINAL_COMMAND" ;;
esac
SCRIPT
ssh -V
/usr/sbin/sshd -f /dev/null -h /tmp/host -p 2222 -E /tmp/log \
    -o "ForceCommand=/bin/sh /tmp/dispatch" -o PidFile=/tmp/sshd.pid -o ListenAddress=127.0.0.1 \
    -o PasswordAuthentication=no -o KbdInteractiveAuthentication=no \
    -o KexAlgorithms="$1" -o LogLevel=DEBUG1 || { cat /tmp/log; exit 1; }
/suite/check -test.v -test.timeout=120s || { tail -35 /tmp/log; exit 1; }
grep -F "kex: algorithm: $1" /tmp/log | head -1
grep -qF "kex: algorithm: $1" /tmp/log
