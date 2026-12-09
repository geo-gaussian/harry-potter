#!/bin/sh

set -eu

echo "=== R-17 Spike: Testing vmactions/freebsd-vm E2E capabilities ==="
uname -a

echo "Testing kldload pf..."
kldload pf; echo "kldload=$?"
echo "Testing pfctl -e..."
pfctl -e; echo "pfctl-e=$?"

echo "Creating file-backed pool..."
truncate -s 1g /tmp/hpprobe.img
MD=$(mdconfig -a -t vnode -f /tmp/hpprobe.img)
echo "mdconfig unit=$MD"

echo "Creating zpool..."
zpool create -f hpprobe /dev/"$MD"
zfs create hpprobe/probe
zpool list hpprobe

echo "Testing jail creation..."
jail -c name=probe path=/ ip4.addr=127.0.1.1 persistent
jls

echo "Testing jail execution..."
jexec probe /bin/sh -c 'echo jail-ok'

echo "Testing pfctl with harry-potter anchor..."
printf 'pass in quick on lo0 all\n' | pfctl -a harry-potter/probe -f -
pfctl -a harry-potter/probe -sr
pfctl -a harry-potter/probe -F rules

echo "Cleaning up..."
jail -r probe
zpool destroy hpprobe
mdconfig -d -u "$MD"
rm -f /tmp/hpprobe.img

echo "=== R-17 Spike completed successfully ==="
