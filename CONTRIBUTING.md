# 🤝 Contributing

## 🚀 Getting Started

Read [DEVELOPMENT.md](./DEVELOPMENT.md) for setup and checks,
[BRD.md](./BRD.md) for the phased requirements baseline, and
[ARCHITECTURE.md](./ARCHITECTURE.md) for the current scaffold and planned
design. Coding agents should also follow [AGENTS.md](./AGENTS.md).

## 🧭 Making Changes

- Check the current phase in [BRD.md](./BRD.md). Implement Phase 1 scope first;
  do not pull later-phase behaviour forward without a reviewed specification.
- Use the Spec Kit workflow for substantial feature work; review the
  specification and plan before implementation.
- Keep changes focused and preserve unrelated work. Update documentation when
  verified behaviour changes.
- Keep shell programs in standalone files, normally under `scripts/`, and
  invoke them by path. Do not embed multi-line scripts in workflows, Makefile
  recipes, CI configuration or Go source.
- Add focused tests for changed executable behaviour and relevant failure
  cases. Adapter changes require golden-fixture refresh with an updated
  FreeBSD version stamp. Run applicable checks and report results and
  omissions.
- Preserve the managed Spec Kit integration unless the change or its update
  requires it. Do not submit secrets or sensitive host details.
- Use the templates in `.github/`: `pull_request_template.md` for pull
  requests and the matching file under `ISSUE_TEMPLATE/` for issues. Keep
  their sections and checklist items instead of replacing them with a
  free-form body.

### 📬 Pull Request Lifecycle

Every pull request starts as a draft and stays there until its documentation
audit passes. The audit is defined in [DEVELOPMENT.md](./DEVELOPMENT.md): links
resolve, commands and versions match the repository, claims are current and
prose follows the style rules.

If review requests changes, convert the pull request back to a draft before
editing, then repeat the audit before marking it ready again. Only the
maintainer merges.

## 📝 Style and Review

Project-authored Markdown uses British English, and every heading at levels 1
to 3 starts with a relevant emoji, for example `## 🗂️ Dataset Layout`. This
covers the repository documents, specifications, issue bodies, pull request
descriptions and release notes. Preserve external names and headings that a
managed tool requires verbatim. Follow EditorConfig and `gofmt`; use `.yaml`
for new project-authored YAML files. Run `make check-spelling` for the British
English spelling check.

Describe the change, impact, and exact validation performed in the pull request,
applying the same heading style there.
For vulnerabilities, follow [SECURITY.md](./SECURITY.md) rather than filing a
public issue.

### 🏷️ Commit and Pull Request Titles

Start the subject with the ticket number and a gerund phrase, for example
`HP-003: Adding the Phase 1 specification`. Capitalise the first word after the
colon, use British spelling, omit the trailing full stop and keep the subject
within 72 characters. Pull request titles use the same form because GitHub
squash-merges with the pull request title.
