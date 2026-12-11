package image

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
)

// Error classes reported by checksum handling.
var (
	// ErrChecksumUnavailable reports a missing, duplicate, malformed or
	// unreachable published checksum.
	ErrChecksumUnavailable = errors.New("checksum is unavailable")
	// ErrChecksumMismatch reports that a file does not match its checksum.
	ErrChecksumMismatch = errors.New("checksum mismatch")
)

var checksumPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

const maxManifestSize = 1 << 20

// ParseManifest returns the canonical checksum for filename from a release
// MANIFEST. Lines are tab-separated; the second field is the SHA256. A
// missing, duplicate or malformed entry fails closed.
func ParseManifest(data []byte, filename string) (string, error) {
	found := ""
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 2 || fields[0] != filename {
			continue
		}

		hash := fields[1]
		if !checksumPattern.MatchString(hash) {
			return "", fmt.Errorf("%w: %s has a malformed checksum", ErrChecksumUnavailable, filename)
		}
		if found != "" {
			return "", fmt.Errorf("%w: %s appears more than once", ErrChecksumUnavailable, filename)
		}
		found = "sha256:" + hash
	}
	if found == "" {
		return "", fmt.Errorf("%w: %s is missing from MANIFEST", ErrChecksumUnavailable, filename)
	}
	return found, nil
}

// FetchChecksum downloads a release MANIFEST and returns the checksum for
// filename.
func FetchChecksum(ctx context.Context, client *http.Client, url, filename string) (string, error) {
	if client == nil {
		client = http.DefaultClient
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrChecksumUnavailable, err)
	}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrChecksumUnavailable, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: status %d", ErrChecksumUnavailable, response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxManifestSize))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrChecksumUnavailable, err)
	}
	return ParseManifest(data, filename)
}

// VerifyFile compares the SHA256 of path with expected. The expected value may
// carry the sha256: prefix or be bare hex.
func VerifyFile(path, expected string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrChecksumUnavailable, err)
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return fmt.Errorf("%w: %v", ErrChecksumUnavailable, err)
	}
	actual := "sha256:" + hex.EncodeToString(hasher.Sum(nil))

	if !strings.Contains(expected, ":") {
		expected = "sha256:" + expected
	}
	if !strings.EqualFold(actual, expected) {
		return fmt.Errorf("%w: %s has %s, want %s", ErrChecksumMismatch, path, actual, expected)
	}
	return nil
}
