package host

import (
	"errors"
	"fmt"
	"os"
	"regexp"
)

// DevfsRulesPath is the file that defines devfs rulesets.
const DevfsRulesPath = "/etc/devfs.rules"

// DevfsRulesetName is the ruleset every jail references.
const DevfsRulesetName = "harry-potter"

// ErrDevfsRulesetMissing reports that the named ruleset is not defined.
var ErrDevfsRulesetMissing = errors.New("devfs ruleset is not defined")

var (
	devfsRulesetPattern       = regexp.MustCompile(`(?m)^\s*\[harry-potter=[0-9]+\]\s*$`)
	devfsRulesetNumberPattern = regexp.MustCompile(`(?m)^\s*\[harry-potter=([0-9]+)\]\s*$`)
)

const devfsRulesetBlock = `[harry-potter=10]
add include $devfsrules_hide_all
add include $devfsrules_unhide_basic
add include $devfsrules_unhide_login`

// CheckDevfsRuleset verifies that /etc/devfs.rules defines the harry-potter
// ruleset. It never edits the file; a missing ruleset returns the exact lines
// to add and the next free set number is the operator's choice.
func CheckDevfsRuleset(path string) error {
	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %s does not exist; add a set such as:\n\n%s",
			ErrDevfsRulesetMissing, path, devfsRulesetBlock)
	}
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	if devfsRulesetPattern.Match(contents) {
		return nil
	}
	return fmt.Errorf("%w: add a set with an unused number, for example:\n\n%s",
		ErrDevfsRulesetMissing, devfsRulesetBlock)
}

// DevfsRulesetNumber returns the numeric ruleset id of the harry-potter set
// defined in path.
func DevfsRulesetNumber(path string) (string, error) {
	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("%w: %s does not exist; add a set such as:\n\n%s",
			ErrDevfsRulesetMissing, path, devfsRulesetBlock)
	}
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	match := devfsRulesetNumberPattern.FindSubmatch(contents)
	if match == nil {
		return "", fmt.Errorf("%w: add a set with an unused number, for example:\n\n%s",
			ErrDevfsRulesetMissing, devfsRulesetBlock)
	}
	return string(match[1]), nil
}
