package zfs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClassifyFromFixtures(t *testing.T) {
	cases := map[string]error{
		"not-found.txt":       ErrNotFound,
		"no-such-dataset.txt": ErrNotFound,
		"busy.txt":            ErrBusy,
		"exists.txt":          ErrExists,
		"permission.txt":      ErrPermission,
		"unexpected.txt":      nil,
	}

	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("..", "..", "testdata", "zfs", "synthetic", name)
			stderr, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}

			classified := classify(stderr)
			if want == nil {
				if errors.Is(classified, ErrNotFound) || errors.Is(classified, ErrBusy) ||
					errors.Is(classified, ErrExists) || errors.Is(classified, ErrPermission) {
					t.Fatalf("unexpected text was classified as a typed error: %v", classified)
				}
				if !strings.Contains(classified.Error(), "I/O error") {
					t.Errorf("error %q does not include the host message", classified)
				}
				return
			}
			if !errors.Is(classified, want) {
				t.Errorf("classify error = %v, want %v", classified, want)
			}
		})
	}
}

func TestClassifyFromTheCapturedFixture(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "zfs", "14.5-RELEASE", "zfs-error-not-found.txt")
	stderr, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read captured fixture: %v", err)
	}
	if classified := classify(stderr); !errors.Is(classified, ErrNotFound) {
		t.Fatalf("classify error = %v, want ErrNotFound", classified)
	}
}

func TestClassifyEmptyStderr(t *testing.T) {
	err := classify(nil)
	if err == nil || !strings.Contains(err.Error(), "zfs command failed") {
		t.Errorf("classify(nil) = %v, want a generic failure", err)
	}
}
