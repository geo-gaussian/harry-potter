package network

import (
	"errors"
	"net/netip"
	"strings"
)

// ErrOverlap reports an address block that clashes with an existing route.
var ErrOverlap = errors.New("address block overlaps an existing route")

// route is one connected interface route from netstat.
type route struct {
	Prefix    netip.Prefix
	Interface string
}

// parseRoutes reads `netstat -rn -f inet -n` output and keeps the connected
// interface routes: those whose gateway is a link reference and whose
// destination is a parseable address or prefix.
func parseRoutes(output []byte) []route {
	routes := make([]route, 0)
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 || fields[0] == "Destination" {
			continue
		}
		if fields[0] == "default" || !strings.HasPrefix(fields[1], "link#") {
			continue
		}
		prefix, ok := parseDestination(fields[0])
		if !ok {
			continue
		}
		routes = append(routes, route{Prefix: prefix, Interface: fields[3]})
	}
	return routes
}

func parseDestination(value string) (netip.Prefix, bool) {
	if prefix, err := netip.ParsePrefix(value); err == nil {
		return prefix.Masked(), true
	}
	if address, err := netip.ParseAddr(value); err == nil {
		return netip.PrefixFrom(address, address.BitLen()), true
	}
	return netip.Prefix{}, false
}

// prefixesOverlap reports whether one prefix contains the other.
func prefixesOverlap(first, second netip.Prefix) bool {
	return first.Contains(second.Addr()) || second.Contains(first.Addr())
}
