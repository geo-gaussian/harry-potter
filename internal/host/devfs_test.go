package host

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckDevfsRulesetAcceptsTheNamedSet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devfs.rules")
	contents := "[harry-potter=10]\nadd include $devfsrules_hide_all\n"
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write rules: %v", err)
	}

	if err := CheckDevfsRuleset(path); err != nil {
		t.Fatalf("CheckDevfsRuleset error: %v", err)
	}
}

func TestCheckDevfsRulesetNamesTheMissingSet(t *testing.T) {
	cases := map[string]string{
		"empty":         "",
		"unrelated":     "[other=10]\n",
		"malformed set": "[harry-potter=x]\n",
		"no set header": "add include $devfsrules_hide_all\n",
	}
	for name, contents := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "devfs.rules")
			if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
				t.Fatalf("write rules: %v", err)
			}

			err := CheckDevfsRuleset(path)
			if !errors.Is(err, ErrDevfsRulesetMissing) {
				t.Fatalf("CheckDevfsRuleset error = %v, want ErrDevfsRulesetMissing", err)
			}
			if !strings.Contains(err.Error(), "[harry-potter=10]") {
				t.Errorf("error %q does not name a set to add", err)
			}
		})
	}
}

func TestCheckDevfsRulesetReportsAMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devfs.rules")

	err := CheckDevfsRuleset(path)
	if !errors.Is(err, ErrDevfsRulesetMissing) {
		t.Fatalf("CheckDevfsRuleset error = %v, want ErrDevfsRulesetMissing", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("error %q does not name the path", err)
	}
}

func TestCheckDevfsRulesetReportsAReadError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devfs.rules")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatalf("create directory: %v", err)
	}

	if err := CheckDevfsRuleset(path); err == nil {
		t.Fatal("CheckDevfsRuleset returned no error for a directory")
	} else if errors.Is(err, ErrDevfsRulesetMissing) {
		t.Fatalf("read error was misclassified: %v", err)
	}
}
