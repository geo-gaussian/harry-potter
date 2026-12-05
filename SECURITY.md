# 🔐 Security Policy

## 🛡️ Development Practices

Do not commit credentials, private data, or sensitive configuration. Redact
secrets and host-specific information from examples, logs, and reports.
Review dependency changes and use `go mod verify` to check downloaded modules
against the recorded checksums. The spelling tools use a pnpm lockfile and
disabled install scripts; review dependency changes and keep that protection
enabled.

Jail management can require elevated privileges and can affect host files,
networking, firewall rules, and isolation boundaries. Treat inputs and image
contents as untrusted, avoid shell interpolation, and test host-changing
operations in an isolated FreeBSD environment. The current scaffold does not
establish a security boundary or implement jail isolation.

CI checks are not a security audit. Security properties and supported versions
have not yet been established and must be specified and verified as the
runtime is implemented.

## 📣 Reporting a Vulnerability

Do not disclose suspected vulnerabilities in a public issue. Use private
vulnerability reporting in the repository's hosting platform if enabled;
otherwise contact the maintainers through a private channel in the owner's
profile. Do not include real secrets in a report.
