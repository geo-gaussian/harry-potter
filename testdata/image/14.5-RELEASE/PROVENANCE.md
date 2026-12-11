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
| `amd64/base-subset.tar` | Decompressed subset of the amd64 `base.txz`, captured 2026-12-11T07:30:17Z |

The release directory publishes `MANIFEST` rather than `CHECKSUM.SHA256`. Each
line is tab-separated: file name, SHA256, a numeric field, component,
description and flag. The `base.txz` line is the checksum source for pull.

## 🧱 Extraction Subset

`base-subset.tar` is an uncompressed, byte-for-byte subset of entries copied
from the official amd64 `base.txz` whose SHA256 is
`d16b68fe0e9e136ce67ab1084042c848bbffecd1eb295f206bd1c6785deb45a4`. The subset
itself has SHA256
`3402941f7658403d6df2e156f3d3409412d9eea071d4482fdc2e5b096302a348`. It keeps
the original headers, PAX records and hard-link relationships, so the extractor
tests replay real FreeBSD metadata without committing a 155 MB archive.

The subset was produced with this recorded derivation after downloading
`base.txz`:

<!-- cspell:ignore isreg -->
```python
import tarfile

wanted = {
    '.', './bin', './bin/sh', './dev', './etc', './etc/master.passwd',
    './root', './root/.profile', './.profile', './usr', './usr/bin',
    './usr/bin/passwd', './usr/bin/tar', './var', './var/empty',
}
with tarfile.open('base.txz', 'r|xz') as source, \
        tarfile.open('base-subset.tar', 'w', format=tarfile.PAX_FORMAT) as target:
    for member in source:
        if member.name in wanted:
            data = source.extractfile(member) if member.isreg() else None
            target.addfile(member, data)
```

The selected entries cover a regular file, a symlink, a hard link, directories,
different modes, a setuid binary and two `schg`-flagged entries. Device nodes
and unsafe names are exercised with synthetic archives in the unit tests.
