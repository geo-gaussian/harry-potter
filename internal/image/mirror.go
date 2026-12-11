package image

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// Error classes reported by mirror resolution.
var (
	// ErrInvalidMirror reports a base URL, release or path that cannot be used.
	ErrInvalidMirror = errors.New("invalid mirror")
	// ErrUnsupportedArchitecture reports a CPU architecture without a release path.
	ErrUnsupportedArchitecture = errors.New("unsupported architecture")
)

var releasePathPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ArchiveURL returns the base.txz URL for a release and architecture on the
// configured mirror. The mirror must be HTTPS.
func ArchiveURL(base, release, arch string) (string, error) {
	return releaseURL(base, release, arch, "base.txz")
}

// ManifestURL returns the release MANIFEST URL, the published checksum source.
func ManifestURL(base, release, arch string) (string, error) {
	return releaseURL(base, release, arch, "MANIFEST")
}

func releaseURL(base, release, arch, file string) (string, error) {
	parsed, err := url.Parse(base)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return "", fmt.Errorf("%w: %q is not an HTTPS URL", ErrInvalidMirror, base)
	}
	if !releasePathPattern.MatchString(release) {
		return "", fmt.Errorf("%w: release %q is not a safe path component", ErrInvalidMirror, release)
	}

	machine, ok := machineFor(arch)
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedArchitecture, arch)
	}

	return strings.TrimRight(base, "/") + "/" + arch + "/" + machine + "/" + release + "/" + file, nil
}

func machineFor(arch string) (string, bool) {
	switch arch {
	case "amd64":
		return "amd64", true
	case "arm64":
		return "aarch64", true
	default:
		return "", false
	}
}
