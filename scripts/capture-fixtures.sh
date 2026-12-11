#!/bin/sh

# Capture golden fixtures from a real FreeBSD host into a staging directory.
#
# Usage: scripts/capture-fixtures.sh
#
# The output (testdata-capture/ by default) is reviewed and committed by hand;
# go test never generates fixtures. Run on the isolated guest with the test
# anchor loaded, for example after:
#
#   HP_TEST_MANAGE_PF=1 scripts/test-env.sh setup
#
# Override the destination with HP_FIXTURE_OUT.

set -eu

if [ "$(uname -s)" != "FreeBSD" ]; then
	printf 'capture-fixtures.sh must run on FreeBSD\n' >&2
	exit 1
fi
if [ "$(id -u)" -ne 0 ]; then
	printf 'capture-fixtures.sh must run as root\n' >&2
	exit 1
fi
if ! pfctl -sA >/dev/null 2>&1; then
	printf 'capture-fixtures.sh requires pf to be enabled\n' >&2
	exit 1
fi

output=${HP_FIXTURE_OUT:-testdata-capture}
version=$(freebsd-version -k)
arch=$(uname -m)
captured=$(date -u '+%Y-%m-%dT%H:%M:%SZ')

host_dir=$output/host/$version
network_dir=$output/network/$version
zfs_dir=$output/zfs/$version
mkdir -p "$host_dir" "$network_dir" "$zfs_dir"

freebsd-version -k >"$host_dir/freebsd-version-k.txt"
freebsd-version -r >"$host_dir/freebsd-version-r.txt"
freebsd-version -u >"$host_dir/freebsd-version-u.txt"
uname -m >"$host_dir/uname-m.txt"
uname -K >"$host_dir/uname-K.txt"
uname -U >"$host_dir/uname-U.txt"

pfctl -sA >"$network_dir/pfctl-sa.txt"

zfs list -H -p -o name >"$zfs_dir/zfs-list.txt"
if ! zfs list harry-potter-capture-missing >/dev/null 2>"$zfs_dir/zfs-error-not-found.txt"; then
	:
fi

write_provenance() {
	directory=$1
	title=$2
	shift 2
	{
		printf '# %s\n\n' "$title"
		printf '**Release:** %s\n' "$version"
		printf '**Architecture:** %s\n' "$arch"
		printf '**Captured:** %s\n' "$captured"
		printf '**Source:** vmactions FreeBSD guest\n\n'
		printf '## 📄 Files\n\n'
		printf '| File | Records |\n'
		printf '| :--- | :--- |\n'
		for row in "$@"; do
			printf '| %s |\n' "$row"
		done
	} >"$directory/PROVENANCE.md"
}

write_provenance "$host_dir" "🧾 Host Version Fixtures" \
	'`freebsd-version-k.txt` | `freebsd-version -k`' \
	'`freebsd-version-r.txt` | `freebsd-version -r`' \
	'`freebsd-version-u.txt` | `freebsd-version -u`' \
	'`uname-m.txt` | `uname -m`' \
	'`uname-K.txt` | `uname -K`' \
	'`uname-U.txt` | `uname -U`'

write_provenance "$network_dir" "🧾 Network Fixtures" \
	'`pfctl-sa.txt` | `pfctl -sA` with the test anchor loaded'

write_provenance "$zfs_dir" "🧾 ZFS Fixtures" \
	'`zfs-list.txt` | `zfs list -H -p -o name`' \
	'`zfs-error-not-found.txt` | `zfs list harry-potter-capture-missing` stderr'

printf 'Captured fixtures under %s\n' "$output"
