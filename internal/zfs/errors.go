package zfs

import (
	"fmt"
	"strings"
)

// classifications maps the error text zfs(8) prints to the typed classes that
// callers act on. Longer, more specific phrases come first.
var classifications = []struct {
	fragment string
	sentinel error
}{
	{fragment: "dataset does not exist", sentinel: ErrNotFound},
	{fragment: "no such dataset", sentinel: ErrNotFound},
	{fragment: "dataset is busy", sentinel: ErrBusy},
	{fragment: "already exists", sentinel: ErrExists},
	{fragment: "permission denied", sentinel: ErrPermission},
}

// classify converts non-zero zfs stderr into a typed error. Text that matches
// no class is reported verbatim so the operator sees the host message.
func classify(stderr []byte) error {
	text := strings.TrimSpace(string(stderr))
	if text == "" {
		return fmt.Errorf("zfs command failed")
	}
	lowered := strings.ToLower(text)
	for _, classification := range classifications {
		if strings.Contains(lowered, classification.fragment) {
			return fmt.Errorf("%w: %s", classification.sentinel, text)
		}
	}
	return fmt.Errorf("zfs: %s", text)
}
