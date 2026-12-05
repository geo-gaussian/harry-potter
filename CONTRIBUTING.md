# 🤝 Contributing

## 🚀 Getting Started

Read [DEVELOPMENT.md](./DEVELOPMENT.md) for setup and checks and
[ARCHITECTURE.md](./ARCHITECTURE.md) for the current scaffold. Coding agents
should also follow [AGENTS.md](./AGENTS.md).

## 🧭 Making Changes

- Use the Spec Kit workflow for substantial feature work; review the
  specification and plan before implementation.
- Keep changes focused and preserve unrelated work. Update documentation when
  verified behaviour changes.
- Add focused tests for changed executable behaviour and relevant failure
  cases. Run applicable checks and report results and omissions.
- Preserve the managed Spec Kit integration unless the change or its update
  requires it. Do not submit secrets or sensitive host details.

## 📝 Style and Review

Use British English and relevant emojis in project-authored Markdown headings
at levels 1–3. Preserve external names and required managed headings. Follow
EditorConfig and `gofmt`; use `.yaml` for new project-authored YAML files.
Run `make check-spelling` for the British English spelling check.

Describe the change, impact, and exact validation performed in the pull request.
For vulnerabilities, follow [SECURITY.md](./SECURITY.md) rather than filing a
public issue.
