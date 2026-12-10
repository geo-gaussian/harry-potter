// Package encode derives a reversible, collision-free ZFS dataset component
// from a canonical image identity.
//
// The encoding is a byte-wise whitelist over UTF-8: A-Z, a-z, 0-9, "." and "-"
// pass through, "_" becomes "_5F", and every other byte becomes "_" followed by
// two uppercase hexadecimal digits. The whole identity is one component, so "/",
// "@" and "#" cannot introduce hierarchy, snapshot or bookmark semantics.
package encode

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	// Version is the database-name encoding version this binary writes.
	Version = 1
	// MaxComponentLength is the safety budget for one encoded component. It
	// stays below the 255-byte ZFS limit.
	MaxComponentLength = 200
)

// Error classes reported by the codec.
var (
	// ErrInvalidIdentity reports an identity that cannot be encoded or a
	// component that is not a valid encoding.
	ErrInvalidIdentity = errors.New("invalid image identity")
	// ErrBudgetExceeded reports an encoded component longer than the budget.
	ErrBudgetExceeded = errors.New("encoded image identity exceeds the dataset-name budget")
)

// Encode derives the single ZFS dataset component for identity.
func Encode(identity string) (string, error) {
	if identity == "" {
		return "", fmt.Errorf("%w: identity is empty", ErrInvalidIdentity)
	}
	if !utf8.ValidString(identity) {
		return "", fmt.Errorf("%w: %q is not valid UTF-8", ErrInvalidIdentity, identity)
	}

	var builder strings.Builder
	builder.Grow(len(identity) * 3)
	for i := 0; i < len(identity); i++ {
		writeByte(&builder, identity[i])
	}

	encoded := builder.String()
	if encoded == "." || encoded == ".." {
		return "", fmt.Errorf("%w: %q encodes to %q", ErrInvalidIdentity, identity, encoded)
	}
	if len(encoded) > MaxComponentLength {
		return "", fmt.Errorf("%w: encoded length %d exceeds %d for %q",
			ErrBudgetExceeded, len(encoded), MaxComponentLength, identity)
	}
	return encoded, nil
}

// Decode reverses Encode. A malformed escape, a truncated pair, lowercase hex
// or a result that is not valid UTF-8 is rejected.
func Decode(component string) (string, error) {
	if component == "" {
		return "", fmt.Errorf("%w: component is empty", ErrInvalidIdentity)
	}

	decoded := make([]byte, 0, len(component))
	for i := 0; i < len(component); i++ {
		current := component[i]
		if isWhitelisted(current) {
			decoded = append(decoded, current)
			continue
		}
		if current != '_' {
			return "", fmt.Errorf("%w: %q contains byte 0x%02X", ErrInvalidIdentity, component, current)
		}
		if i+2 >= len(component) {
			return "", fmt.Errorf("%w: %q ends with a truncated escape", ErrInvalidIdentity, component)
		}
		high, ok := hexValue(component[i+1])
		if !ok {
			return "", fmt.Errorf("%w: %q has a malformed escape", ErrInvalidIdentity, component)
		}
		low, ok := hexValue(component[i+2])
		if !ok {
			return "", fmt.Errorf("%w: %q has a malformed escape", ErrInvalidIdentity, component)
		}
		decoded = append(decoded, high<<4|low)
		i += 2
	}

	identity := string(decoded)
	if !utf8.ValidString(identity) {
		return "", fmt.Errorf("%w: %q decodes to invalid UTF-8", ErrInvalidIdentity, component)
	}
	if identity == "." || identity == ".." {
		return "", fmt.Errorf("%w: %q decodes to %q", ErrInvalidIdentity, component, identity)
	}
	return identity, nil
}

func writeByte(builder *strings.Builder, value byte) {
	switch {
	case value >= 'A' && value <= 'Z',
		value >= 'a' && value <= 'z',
		value >= '0' && value <= '9',
		value == '.', value == '-':
		builder.WriteByte(value)
	default:
		const hexadecimal = "0123456789ABCDEF"
		builder.WriteByte('_')
		builder.WriteByte(hexadecimal[value>>4])
		builder.WriteByte(hexadecimal[value&0x0F])
	}
}

func isWhitelisted(value byte) bool {
	switch {
	case value >= 'A' && value <= 'Z',
		value >= 'a' && value <= 'z',
		value >= '0' && value <= '9',
		value == '.', value == '-':
		return true
	default:
		return false
	}
}

func hexValue(value byte) (byte, bool) {
	switch {
	case value >= '0' && value <= '9':
		return value - '0', true
	case value >= 'A' && value <= 'F':
		return value - 'A' + 10, true
	default:
		return 0, false
	}
}
