#!/bin/sh

# cspell:ignore ncpu
# Timeboxed probes for R-1 (jail -f semantics) and R-9 (base.txz extraction).
#
# Throwaway: preserved in the spike/HP-058 and spike/HP-059 tags. The guest is
# disposable; every probe is cleaned up. Harness problems exit 2 so the run stops
# instead of producing a misleading verdict; probe results are recorded in
# spike/out/ and analysed from there.

set -u

out=spike/out
mkdir -p "$out"
r1=$out/r1.log
r9=$out/r9.log
: >"$r1"
: >"$r9"

log1() { printf '%s\n' "$*" >>"$r1"; }
log9() { printf '%s\n' "$*" >>"$r9"; }

run1() {
	log1 "\$ $*"
	"$@" >>"$r1" 2>&1
	code=$?
	log1 "exit=$code"
	return "$code"
}

harness_fail() {
	log1 "HARNESS FAIL: $*"
	log9 "HARNESS FAIL: $*"
	printf 'HARNESS FAIL: %s\n' "$*" >&2
	exit 2
}

uname -s | grep -qx FreeBSD || harness_fail "not a FreeBSD guest"
for tool in jail jls ifconfig fetch tar xz; do
	command -v "$tool" >/dev/null 2>&1 || harness_fail "$tool is missing"
done
[ -x spike/hp-extract ] || harness_fail "spike/hp-extract is missing for FreeBSD/amd64"

loopback=lo1
address=10.0.0.2
created_lo1=0

cleanup() {
	jail -f /tmp/hp-probe.conf -r >/dev/null 2>&1 || true
	jail -f /tmp/hp-probe.conf -r hp-probe >/dev/null 2>&1 || true
	jail -r hp-probe >/dev/null 2>&1 || true
	if [ "$created_lo1" -eq 1 ]; then
		ifconfig "$loopback" destroy >/dev/null 2>&1 || true
	fi
	rm -f /tmp/hp-probe.conf /tmp/hp-bad.conf /tmp/hp-before /tmp/hp-after
}
trap cleanup EXIT INT TERM

log1 "=== R-1 jail -f probe ==="
log1 "uname: $(uname -a)"

if ifconfig "$loopback" >/dev/null 2>&1; then
	log1 "$loopback already exists"
else
	run1 ifconfig "$loopback" create || true
	created_lo1=1
fi
ifconfig "$loopback" >/dev/null 2>&1 || harness_fail "cannot create $loopback"
run1 ifconfig "$loopback" inet "$address/24" alias

cat >/tmp/hp-probe.conf <<EOF
hp-probe {
  path = "/";
  host.hostname = "hp-probe";
  ip4.addr = "$address";
  devfs_ruleset = 4;
  exec.start = "/bin/sleep 300";
  exec.stop = "/bin/true";
  persist;
}
EOF
chmod 0600 /tmp/hp-probe.conf
log1 "config mode: $(ls -l /tmp/hp-probe.conf 2>&1)"

jail -f /tmp/hp-probe.conf -c >>"$r1" 2>&1
start=$?
log1 "start=$start"
jls >>"$r1" 2>&1
if jls | awk '{print $3}' | grep -qx hp-probe; then
	seen=yes
else
	seen=no
fi
log1 "jail_seen_after_start=$seen"

jail_running() {
	if jls | awk '{print $3}' | grep -qx hp-probe; then
		printf 'yes'
	else
		printf 'no'
	fi
}

jail -f /tmp/hp-probe.conf -r >>"$r1" 2>&1
stop_file=$?
log1 "stop_file_no_name=$stop_file"
jls >>"$r1" 2>&1
running1=$(jail_running)
log1 "running_after_file_no_name=$running1"

stop_file_name=skipped
running2=no
if [ "$running1" = yes ]; then
	jail -f /tmp/hp-probe.conf -r hp-probe >>"$r1" 2>&1
	stop_file_name=$?
	log1 "stop_file_and_name=$stop_file_name"
	jls >>"$r1" 2>&1
	running2=$(jail_running)
	log1 "running_after_file_and_name=$running2"
fi

stop_name=skipped
running3=no
if [ "$running2" = yes ]; then
	jail -r hp-probe >>"$r1" 2>&1
	stop_name=$?
	log1 "stop_name_only=$stop_name"
	jls >>"$r1" 2>&1
	running3=$(jail_running)
	log1 "running_after_name_only=$running3"
fi

printf 'hp-bad { path = "/"; ip4.addr = not-an-address; }\n' >/tmp/hp-bad.conf
jls >/tmp/hp-before
jail -f /tmp/hp-bad.conf -c >>"$r1" 2>&1
bad=$?
log1 "bad_start=$bad"
jls >/tmp/hp-after
if diff /tmp/hp-before /tmp/hp-after >>"$r1" 2>&1; then
	same=yes
else
	same=no
fi
log1 "jls_identical_after_bad=$same"

if [ "$start" -eq 0 ] && [ "$seen" = yes ] && [ "$bad" -ne 0 ] && [ "$same" = yes ]; then
	if [ "$running1" = no ]; then
		log1 "R1_VERDICT=jail-f-has-required-semantics"
	elif [ "$running2" = no ] || [ "$running3" = no ]; then
		log1 "R1_VERDICT=jail-f-start-works-stop-requires-name"
	else
		log1 "R1_VERDICT=needs-review"
	fi
else
	log1 "R1_VERDICT=needs-review"
fi

log9 "=== R-9 extraction probe ==="
log9 "uname: $(uname -a)"
log9 "cpu_count=$(sysctl -n hw.ncpu)"
url=https://download.freebsd.org/releases/amd64/amd64/14.5-RELEASE/base.txz
archive=/tmp/base.txz
if ! fetch -o "$archive" "$url" >>"$r9" 2>&1; then
	harness_fail "cannot fetch $url"
fi
ls -lh "$archive" >>"$r9" 2>&1

rm -rf /tmp/base-tar /tmp/base-go /tmp/base-evil
mkdir -p /tmp/base-tar /tmp/base-go /tmp/base-evil

# base.txz is xz-compressed; the system tar detects it, archive/tar does not.
start=$(date +%s)
tar -xpf "$archive" -C /tmp/base-tar >>"$r9" 2>&1
tar_code=$?
end=$(date +%s)
log9 "tar_seconds=$((end - start))"
log9 "tar_exit=$tar_code"

start=$(date +%s)
xz -dc "$archive" >/tmp/base.tar
xz_code=$?
end=$(date +%s)
log9 "xz_seconds=$((end - start))"
log9 "xz_exit=$xz_code"
ls -lh /tmp/base.tar >>"$r9" 2>&1

start=$(date +%s)
./spike/hp-extract extract /tmp/base.tar /tmp/base-go >>"$r9" 2>&1
go_code=$?
end=$(date +%s)
log9 "go_seconds=$((end - start))"
log9 "go_exit=$go_code"

/tmp/base-go/bin/sh -c 'echo extract-ok' >>"$r9" 2>&1
log9 "sh_exit=$?"
ls -l /tmp/base-go/bin/sh >>"$r9" 2>&1
stat -f '%Sp %Su %Sg %N' /tmp/base-tar/bin/sh /tmp/base-go/bin/sh >>"$r9" 2>&1
log9 "dev entries:"
find /tmp/base-go/dev -mindepth 1 -maxdepth 1 2>/dev/null | head >>"$r9" 2>&1
log9 "symlinks:"
find /tmp/base-go -type l 2>/dev/null | head >>"$r9" 2>&1
log9 "hard links:"
find /tmp/base-go -type f -links +1 2>/dev/null | head >>"$r9" 2>&1

./spike/hp-extract evil /tmp/evil.tar >>"$r9" 2>&1
./spike/hp-extract extract /tmp/evil.tar /tmp/base-evil >>"$r9" 2>&1
evil=$?
log9 "evil_exit=$evil"
if [ -e /tmp/hp-evil-escaped ]; then
	escaped=yes
else
	escaped=no
fi
log9 "escaped_file_present=$escaped"
find /tmp/base-evil -mindepth 1 >>"$r9" 2>&1

if [ "$go_code" -eq 0 ] && [ "$evil" -ne 0 ] && [ "$escaped" = no ]; then
	log9 "R9_VERDICT=in-process-extraction-viable"
else
	log9 "R9_VERDICT=needs-review"
fi

rm -rf /tmp/base-tar /tmp/base-go /tmp/base-evil /tmp/base.tar /tmp/base.txz /tmp/evil.tar
printf 'probes complete; logs in %s\n' "$out"
