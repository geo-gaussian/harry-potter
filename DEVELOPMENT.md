# 🛠️ Development Guide

## 🧰 Setup

Install Git, Make, and Go 1.22 or later, as specified by `go.mod`. Build from
the repository root with `make build`. This writes `bin/harry-potter`, which
is currently tracked; building may therefore modify a tracked file.

For spelling checks, install Node.js 24 or later and pnpm 12.21.0, then run
`pnpm install --frozen-lockfile`. Dependency install scripts are disabled in
the repository configuration; do not override that protection.

Spec Kit's bundled scripts use Bash; Python 3 is needed for some template
composition and feature-name operations. The repository includes the Copilot
skills and Spec Kit assets. Node.js and pnpm are not required for the Go
build itself. The Specify CLI is useful for managing the integration and
running its workflow, but is not required for the checks.

## ✅ Checks

| Command | Purpose |
| --- | --- |
| `make check-spelling` | Check project-authored files for British English spelling. |
| `make check-fmt` | Check Go formatting without modifying files. |
| `make vet` | Run `go vet ./...`. |
| `make test` | Run Go tests with the race detector. |
| `make coverage` | Run race-enabled tests and write `coverage.out`. |
| `make build` | Build the binary for the current host. |
| `make lint` | Run `golangci-lint`; requires it to be installed separately. |

Use the smallest relevant checks during development and run the applicable
checks before submitting changes. Race-enabled checks require a supported Go
platform and C toolchain. GitHub CI runs spelling, formatting, vet, coverage,
and FreeBSD cross-builds on Ubuntu; the Forgejo workflow runs analogous jobs on
its configured runner. Neither workflow currently runs FreeBSD jail
integration tests. Test privileged or destructive behaviour only in an
isolated FreeBSD environment, and report any platform coverage not performed.

Coverage is reported and uploaded, but no threshold is enforced yet. The BRD
requires a coverage gate and a FreeBSD E2E job from Phase 1, so both are
outstanding work rather than current guarantees.

## 🪝 Optional Git Hook

To opt in to the repository's pre-commit hook, run:

```sh
git config --local core.hooksPath .githooks
```

This replaces any existing local `core.hooksPath`. The hook checks spelling,
formatting, vet, and race-enabled tests against the working tree, not just
staged files. It can be bypassed with Git's `--no-verify`; CI remains a
separate check.

The spelling configuration checks Go, Markdown, JSON, text, YAML, and other
recognised text files. Managed Spec Kit scripts, templates, workflows, and
skills are excluded; add project-specific terminology to
`.cspell/project-terms.txt` and keep exceptions for external identifiers
narrowly scoped.

## 🧭 Spec-Driven Work

For substantial features, use `/speckit-specify`, review the spec, and proceed
through `/speckit-plan`, `/speckit-tasks`, and `/speckit-implement`. The
bundled workflow has review gates for the spec and plan. Use
`/speckit-constitution` with maintainer review to replace the example
constitution; its placeholders are not approved project policy.

The phased requirements baseline is [BRD.md](./BRD.md). Each phase needs its
own specification under `specs/` before implementation; the BRD records intent
and acceptance criteria, not proof that a capability exists.

The managed task template and task and implementation skills call for focused
tests for changed executable behaviour and relevant failure cases; they do not
require tests for documentation-only changes or test-first development unless
the constitution or user requires it. Preserve this adaptation when updating
Spec Kit. Local feature selection in `.specify/feature.json` is ignored;
feature specifications normally live under `specs/`.

The managed integration was taken from the SDD template; its licence notice is
in [.specify/LICENSE.sdd-template](./.specify/LICENSE.sdd-template). The
integration manifests retain their original upstream hashes, so the three
locally adapted testing assets intentionally differ from their recorded hashes.
