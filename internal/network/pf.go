package network

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/geo-gaussian/harry-potter/internal/runner"
)

// DefaultPFCTLBinary is the fixed path to pfctl(8).
const DefaultPFCTLBinary = "/sbin/pfctl"

// Error classes reported by the pf adapter.
var (
	// ErrPFDisabled reports that pf is not loaded or enabled.
	ErrPFDisabled = errors.New("pf is not enabled")
	// ErrAnchorMissing reports that the anchor is not part of the active ruleset.
	ErrAnchorMissing = errors.New("pf anchor is not included")
)

// PFAdapter verifies the harry-potter pf anchor.
type PFAdapter struct {
	runner runner.CommandRunner
	binary string
}

var _ AnchorVerifier = (*PFAdapter)(nil)

// NewPF returns an adapter that runs the fixed pfctl binary through r.
func NewPF(r runner.CommandRunner) *PFAdapter {
	return &PFAdapter{runner: r, binary: DefaultPFCTLBinary}
}

// VerifyAnchor checks that anchor, or one of its children, is listed by
// pfctl -sA. The error names the exact /etc/pf.conf line to add.
func (a *PFAdapter) VerifyAnchor(ctx context.Context, anchor string) error {
	result, err := a.runner.Run(ctx, a.binary, "-sA")
	if err != nil {
		return fmt.Errorf("running pfctl -sA: %w", err)
	}
	if result.ExitCode != 0 {
		stderr := strings.TrimSpace(string(result.Stderr))
		if pfUnavailable(stderr) {
			return fmt.Errorf("%w: %s", ErrPFDisabled, stderr)
		}
		return fmt.Errorf("pfctl -sA: %s", stderr)
	}

	for _, line := range strings.Split(string(result.Stdout), "\n") {
		name := strings.TrimSpace(line)
		if name == "" {
			continue
		}
		if name == anchor || strings.HasPrefix(name, anchor+"/") {
			return nil
		}
	}

	return fmt.Errorf("%w: add these lines to /etc/pf.conf, reload pf and retry:\n\nanchor %q",
		ErrAnchorMissing, anchor+"/*")
}

func pfUnavailable(stderr string) bool {
	lowered := strings.ToLower(stderr)
	return strings.Contains(lowered, "pf not enabled") ||
		strings.Contains(lowered, "/dev/pf") ||
		strings.Contains(lowered, "no such file or directory")
}
