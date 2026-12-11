# 🧾 Mirror Fixture Provenance

**Release:** 14.5-RELEASE
**Architecture:** amd64 and arm64
**Captured:** 2026-12-11T06:40:04Z
**Source:** download.freebsd.org, the official FreeBSD release mirror

## 📄 Files

| File | Records |
| :--- | :--- |
| `amd64/MANIFEST` | `curl -fsSL https://download.freebsd.org/releases/amd64/amd64/14.5-RELEASE/MANIFEST` |
| `arm64/MANIFEST` | `curl -fsSL https://download.freebsd.org/releases/arm64/aarch64/14.5-RELEASE/MANIFEST` |

The release directory publishes `MANIFEST` rather than `CHECKSUM.SHA256`. Each
line is tab-separated: file name, SHA256, a numeric field, component,
description and flag. The `base.txz` line is the checksum source for pull.
