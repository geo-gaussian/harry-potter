# 🧾 Synthetic Fixture Provenance

**Condition:** crafted zfs(8) error messages for the classification table
**Architecture:** not applicable
**Source:** crafted by hand from the messages documented in `zfs(8)` and the
FreeBSD base system
**Captured:** 2026-12-11

## 📄 Files

| File | Records |
| :--- | :--- |
| `not-found.txt` | `zfs list` on a missing dataset: `dataset does not exist` |
| `no-such-dataset.txt` | `zfs list` on a missing dataset: `no such dataset` |
| `busy.txt` | `zfs destroy` on a busy dataset |
| `exists.txt` | `zfs create` on an existing dataset |
| `permission.txt` | `zfs list` without permission |
| `unexpected.txt` | an error outside the classification table |

These fixtures are synthetic. They are replaced with captured output from the
pinned release when the adapter is exercised on a real host; the pinned-release
set is produced by `scripts/capture-fixtures.sh`.
