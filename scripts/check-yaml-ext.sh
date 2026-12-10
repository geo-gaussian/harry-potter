#!/bin/sh

set -eu

# Project-authored YAML uses the .yaml extension. Managed Spec Kit assets and
# archived evidence keep the filenames their upstream tools or commit expect.
violations=$(git ls-files --cached --others --exclude-standard '*.yml' |
  grep -v -E '^\.specify/workflows/[^/]+/workflow\.yml$' || true)

if [ -n "$violations" ]; then
  printf 'Project-authored YAML must use the .yaml extension:\n%s\n' "$violations" >&2
  exit 1
fi
