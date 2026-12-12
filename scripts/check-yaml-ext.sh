#!/bin/sh

set -eu

# Project-authored YAML uses the .yaml extension. Managed Spec Kit assets,
# tool-required filenames such as Jekyll's docs/_config.yml and GitHub
# discussion forms under .github/DISCUSSION_TEMPLATE/, and archived evidence
# keep the filenames their upstream tools or commit expect.
violations=$(git ls-files --cached --others --exclude-standard '*.yml' |
  grep -v -E '^(\.specify/workflows/[^/]+/workflow\.yml|docs/_config\.yml|\.github/DISCUSSION_TEMPLATE/[^/]+\.yml)$' || true)

if [ -n "$violations" ]; then
  printf 'Project-authored YAML must use the .yaml extension:\n%s\n' "$violations" >&2
  exit 1
fi
