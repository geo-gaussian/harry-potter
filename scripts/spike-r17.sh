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
  echo "RESULT kldload: failing (exit $?)"
fi

echo
echo "--- pfctl -e ---"
if pfctl -e; then
  echo "RESULT pfctl -e: working"
else
  echo "RESULT pfctl -e: failing (exit $?)"
fi

echo
echo "--- mdconfig ---"
if truncate -s 1g "$probe_image" && probe_md=$(mdconfig -a -t vnode -f "$probe_image"); then
  echo "RESULT mdconfig: working ($probe_md)"
else
  echo "RESULT mdconfig: failing (exit $?)"
fi

echo
echo "--- zpool and zfs ---"
if [ -n "$probe_md" ] && zpool create -f "$probe_pool" "/dev/$probe_md"; then
  echo "RESULT zpool create: working"
  if zfs create "$probe_pool/probe"; then
    echo "RESULT zfs create: working"
  else
    echo "RESULT zfs create: failing (exit $?)"
  fi
  zpool list "$probe_pool" || true
else
  echo "RESULT zpool create: failing (exit $?)"
fi

echo
echo "--- jail and jexec ---"
if jail -c name="$probe_jail" path=/ ip4.addr=127.0.1.1 persistent; then
  echo "RESULT jail -c: working"
  jls || true
  if jexec "$probe_jail" /bin/sh -c 'echo jail-ok'; then
    echo "RESULT jexec: working"
  else
    echo "RESULT jexec: failing (exit $?)"
  fi
else
  echo "RESULT jail -c: failing (exit $?)"
fi

echo
echo "--- pf anchor ---"
if printf 'pass in quick on lo0 all\n' | pfctl -a "$probe_anchor" -f -; then
  echo "RESULT pfctl anchor load: working"
  pfctl -a "$probe_anchor" -sr || true
  pfctl -a "$probe_anchor" -F rules || true
else
  echo "RESULT pfctl anchor load: failing (exit $?)"
fi

echo
echo "--- teardown ---"
cleanup
echo "teardown: complete"

echo
echo "=== R-17 E2E environment probe finished ==="
