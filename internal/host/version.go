// Package host inspects and prepares the FreeBSD host.
package host

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/geo-gaussian/harry-potter/internal/runner"
)

// Fixed binary paths. The probes never rely on PATH.
const (
	envBinary            = "/usr/bin/env"
	freebsdVersionBinary = "/bin/freebsd-version"
	unameBinary          = "/bin/uname"
)

// Version is the host version evidence gathered by the prober.
type Version struct {
	InstalledKernel   string
	RunningKernel     string
	InstalledUserland string
	Machine           string
	Warnings          []string
}

// Prober reports the host version.
type Prober interface {
	Probe(ctx context.Context) (Version, error)
}

type prober struct {
	runner runner.CommandRunner
}

var _ Prober = prober{}

// NewProber returns a prober that runs the host probes through r.
func NewProber(r runner.CommandRunner) Prober {
	return prober{runner: r}
}

// Probe reads freebsd-version -k, -r and -u, then uname -m, -K and -U.
// Only freebsd-version is authoritative; uname honours ROOT and UNAME_*, so
// every probe runs through env -i and the uname values are advisories.
func (p prober) Probe(ctx context.Context) (Version, error) {
	installedKernel, err := p.probe(ctx, freebsdVersionBinary, "-k")
	if err != nil {
		return Version{}, err
	}
	runningKernel, err := p.probe(ctx, freebsdVersionBinary, "-r")
	if err != nil {
		return Version{}, err
	}
	installedUserland, err := p.probe(ctx, freebsdVersionBinary, "-u")
	if err != nil {
		return Version{}, err
	}
	machine, err := p.probe(ctx, unameBinary, "-m")
	if err != nil {
		return Version{}, err
	}
	advisoryKernel, err := p.probe(ctx, unameBinary, "-K")
	if err != nil {
		return Version{}, err
	}
	advisoryUserland, err := p.probe(ctx, unameBinary, "-U")
	if err != nil {
		return Version{}, err
	}

	version := Version{
		InstalledKernel:   installedKernel,
		RunningKernel:     runningKernel,
		InstalledUserland: installedUserland,
		Machine:           machine,
	}
	version.Warnings = crossCheck(version, advisoryKernel, advisoryUserland)
	return version, nil
}

func (p prober) probe(ctx context.Context, binary string, args ...string) (string, error) {
	argv := append([]string{"-i", binary}, args...)
	result, err := p.runner.Run(ctx, envBinary, argv...)
	if err != nil {
		return "", fmt.Errorf("running %s: %w", binary, err)
	}
	if result.ExitCode != 0 {
		return "", fmt.Errorf("%s exited with status %d: %s",
			binary, result.ExitCode, strings.TrimSpace(string(result.Stderr)))
	}
	return strings.TrimSpace(string(result.Stdout)), nil
}

// crossCheck compares the advisory uname values with the authoritative
// freebsd-version values and returns a warning for every disagreement.
func crossCheck(version Version, advisoryKernel, advisoryUserland string) []string {
	var warnings []string
	warnings = appendWarning(warnings, "uname -K", advisoryKernel, version.InstalledKernel)
	warnings = appendWarning(warnings, "uname -U", advisoryUserland, version.InstalledUserland)
	return warnings
}

func appendWarning(warnings []string, advisoryName, advisory, authoritative string) []string {
	if advisory == "" {
		return append(warnings, fmt.Sprintf("%s returned no value", advisoryName))
	}
	expected, ok := versionNumber(authoritative)
	if !ok {
		return append(warnings,
			fmt.Sprintf("cannot cross-check %s: %q is not parseable", advisoryName, authoritative))
	}
	if advisory != strconv.Itoa(expected) {
		return append(warnings, fmt.Sprintf("%s reports %q but freebsd-version reports %q",
			advisoryName, advisory, authoritative))
	}
	return warnings
}

// versionNumber converts a release such as 14.5-RELEASE-p5 into the numeric
// form uname reports, 1405000. The patch level does not change the number.
func versionNumber(release string) (int, bool) {
	base := release
	if index := strings.IndexByte(base, '-'); index >= 0 {
		base = base[:index]
	}
	majorText, minorText, found := strings.Cut(base, ".")
	if !found {
		return 0, false
	}
	major, err := strconv.Atoi(majorText)
	if err != nil {
		return 0, false
	}
	minor, err := strconv.Atoi(minorText)
	if err != nil {
		return 0, false
	}
	return major*100000 + minor*1000, true
}
