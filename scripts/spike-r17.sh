#!/bin/sh

# R-17 probe for the HP-056 spike. Run it inside the FreeBSD guest, never on a
# developer host: every step below is privileged.

set -u

probe_image=/tmp/hpprobe.img
probe_md=
probe_jail=probe
probe_pool=hpprobe
probe_anchor=harry-potter/probe
cleaned=0
failures=0

fail() {
  failures=$((failures + 1))
  echo "RESULT $1: failing (exit $2)"
}

cleanup() {
  if [ "$cleaned" -eq 1 ]; then
    return
  fi
  cleaned=1
  jail -r "$probe_jail" 2>/dev/null || true
  zpool destroy -f "$probe_pool" 2>/dev/null || true
  if [ -n "$probe_md" ]; then
    mdconfig -d -u "$probe_md" 2>/dev/null || true
  fi
  rm -f "$probe_image"
}

trap cleanup EXIT INT TERM

echo "=== R-17 E2E environment probe ==="
uname -a
freebsd-version
id

echo
echo "--- kldload pf ---"
if kldload pf; then
  echo "RESULT kldload: working"
else
  fail kldload $?
fi

echo
echo "--- pfctl -e ---"
if pfctl -e; then
  echo "RESULT pfctl -e: working"
else
  fail "pfctl -e" $?
fi

echo
echo "--- mdconfig ---"
if truncate -s 1g "$probe_image" && probe_md=$(mdconfig -a -t vnode -f "$probe_image"); then
  echo "RESULT mdconfig: working ($probe_md)"
else
  fail mdconfig $?
fi

echo
echo "--- zpool and zfs ---"
if [ -n "$probe_md" ] && zpool create -f "$probe_pool" "/dev/$probe_md"; then
  echo "RESULT zpool create: working"
  if zfs create "$probe_pool/probe"; then
    echo "RESULT zfs create: working"
  else
    fail "zfs create" $?
  fi
  zpool list "$probe_pool" || true
else
  fail "zpool create" $?
fi

echo
echo "--- jail and jexec ---"
if jail -c name="$probe_jail" path=/ ip4.addr=127.0.1.1 persistent=1; then
  echo "RESULT jail -c: working"
  jls || true
  if jexec "$probe_jail" /bin/sh -c 'echo jail-ok'; then
    echo "RESULT jexec: working"
  else
    fail jexec $?
  fi
else
  fail "jail -c" $?
fi

echo
echo "--- pf anchor ---"
if printf 'pass in quick on lo0 all\n' | pfctl -a "$probe_anchor" -f -; then
  echo "RESULT pfctl anchor load: working"
  pfctl -a "$probe_anchor" -sr || true
  pfctl -a "$probe_anchor" -F rules || true
else
  fail "pfctl anchor load" $?
fi

echo
echo "--- teardown ---"
cleanup
echo "teardown: complete"

echo
if [ "$failures" -ne 0 ]; then
  echo "=== R-17 E2E environment probe finished: $failures layer(s) failing ==="
  exit 1
fi
echo "=== R-17 E2E environment probe finished: all layers working ==="
