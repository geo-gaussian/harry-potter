#!/bin/sh

# R-2 probe: which mechanism keeps the lo1 gateway alias across a boot.
# Run only inside the isolated FreeBSD guest.

set -eu

prefix=10.0.0.1/24

usage() {
  printf 'usage: %s prepare <candidate> | reboot | verify\n' "$0" >&2
  exit 2
}

[ "$#" -ge 1 ] || usage

case "$1" in
  prepare)
    [ "$#" -eq 2 ] || usage
    candidate=$2
    ;;
  reboot)
    [ "$#" -eq 1 ] || usage
    ;;
  verify)
    [ "$#" -eq 1 ] || usage
    ;;
  *)
    usage
    ;;
esac

if [ "$1" = prepare ]; then
  printf '=== R-2 prepare: %s ===\n' "$candidate"
  uname -a
  freebsd-version

  printf '\n--- rc.conf.d before ---\n'
  mkdir -p /etc/rc.conf.d
  ls -l /etc/rc.conf.d/

  case "$candidate" in
    rc-conf-d-harry-potter)
      target=/etc/rc.conf.d/harry-potter
      ;;
    rc-conf-d-netif)
      target=/etc/rc.conf.d/netif
      ;;
    sysrc)
      target=/etc/rc.conf
      sysrc cloned_interfaces+=" lo1"
      sysrc ifconfig_lo1_alias0="inet $prefix"
      ;;
    *)
      printf 'unknown candidate: %s\n' "$candidate" >&2
      exit 2
      ;;
  esac

  if [ "$candidate" != sysrc ]; then
    cat > "$target" <<'EOF'
cloned_interfaces="lo1"
ifconfig_lo1_alias0="inet 10.0.0.1/24"
EOF
    chmod 0644 "$target"
  fi

  printf '\n--- %s ---\n' "$target"
  ls -l "$target"
  cat "$target"

  printf '\n--- live apply, twice ---\n'
  ifconfig lo1 >/dev/null 2>&1 || ifconfig lo1 create
  ifconfig lo1 inet "$prefix" alias
  ifconfig lo1 inet "$prefix" alias
  ifconfig lo1

  count=$(ifconfig lo1 | grep -c 'inet 10\.0\.0\.1 ' || true)
  printf 'RESULT live alias count: %s\n' "$count"
  [ "$count" -eq 1 ] || exit 1

  exit 0
fi

if [ "$1" = reboot ]; then
  printf '=== R-2 reboot ===\n'
  sync
  shutdown -r now
  exit 0
fi

printf '=== R-2 verify after boot ===\n'
freebsd-version

printf '\n--- boot identity ---\n'
date
sysctl kern.boottime
uptime

printf '\n--- rc files after boot ---\n'
ls -l /etc/rc.conf.d/
for file in /etc/rc.conf.d/harry-potter /etc/rc.conf.d/netif; do
  if [ -f "$file" ]; then
    printf '\n### %s\n' "$file"
    cat "$file"
  fi
done
grep -n 'cloned_interfaces\|ifconfig_lo1_alias0' /etc/rc.conf || true

printf '\n--- interface after boot ---\n'
ifconfig lo1 || true
if ifconfig lo1 | grep 'inet 10\.0\.0\.1 '; then
  printf 'RESULT alias after boot: working\n'
else
  printf 'RESULT alias after boot: failing\n'
  exit 1
fi

printf '\n--- jail reachability ---\n'
# A jail address must exist on the host stack; the loopback-alias network mode
# puts it on lo1, so the probe mirrors that before starting the jail.
ifconfig lo1 inet 10.0.0.2/24 alias
ifconfig lo1 | grep 'inet '
jail -c name=probe path=/ ip4.addr=10.0.0.2 allow.raw_sockets persist
jls
jexec probe netstat -rn | head -8
jexec probe ping -c 1 10.0.0.1
jail -r probe || true

printf '\n--- teardown ---\n'
ifconfig lo1 inet 10.0.0.2 -alias || true
rm -f /etc/rc.conf.d/harry-potter
rm -f /etc/rc.conf.d/netif
ifconfig lo1 destroy || true
printf 'teardown: complete\n'

printf '\n=== R-2 probe finished ===\n'
