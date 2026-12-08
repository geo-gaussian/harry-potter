# 🔤 Dataset-Name Encoding Contract: Phase 1 — MVP Core

**Feature**: `001-mvp-core` |
**Spec**: [../spec.md](../spec.md) — OD-3 |
**Plan**: [../plan.md](../plan.md)

## 🎯 Purpose

The image dataset name is derived from the canonical identity and must be a
single, reversible, collision-free ZFS component. This contract fixes the
algorithm, its version and its migration behaviour so a later encoder can
change without data loss.

## 🧾 Canonical Identity

The canonical identity is:

```text
<repository>:<tag>@sha256:<hex>
```

For example `freebsd:14.5-RELEASE@sha256:0000`. It is stored:

- in `images.json` as `identity`,
- as the ZFS user property `harry-potter:identity`,
- and nowhere as a path.

The dataset path is `<zfs.dataset>/potions/<encode(identity)>`.

## ⚙️ Algorithm, Version 1

Process the identity as UTF-8 bytes and emit ASCII:

| Input byte | Output |
| :--- | :--- |
| `A`–`Z`, `a`–`z`, `0`–`9`, `.`, `-` | The byte itself. |
| `_` (`0x5F`) | `_5F` |
| Any other byte `b` | `_` followed by two uppercase hexadecimal digits of `b`. |

The output is canonical: a whitelisted byte is never escaped, so each input has
exactly one encoding.

### 🧪 Examples

| Identity | Encoded component |
| :--- | :--- |
| `freebsd:14.5-RELEASE@sha256:0000` | `freebsd_3A14.5-RELEASE_40sha256_3A0000` |
| `a_b:1.0` | `a_5Fb_3A1.0` |
| `a/b@c#d` | `a_2Fb_40c_23d` |
| `café:1` | `caf_C3_A9_3A1` |

The last example encodes the two UTF-8 bytes `0xC3 0xA9` separately.

## 🔓 Decoding

Decode by scanning left to right:

- a whitelisted byte is copied;
- `_` must be followed by exactly two uppercase hexadecimal digits; the pair
  is one output byte;
- any other `_` use, a truncated pair, or a lowercase hex digit is invalid.

`decode(encode(x)) == x` for every valid identity. Decoding a non-canonical
input such as `_41` yields `A`; re-encoding produces the canonical `A`, so no
migration writes a non-canonical name.

Because the whole identity is one component, `/`, `@` and `#` cannot introduce
hierarchy, snapshot or bookmark semantics.

## 📏 Limits and Rejection

The following are rejected before `zfs create` with `ErrBudgetExceeded` or
`ErrInvalidIdentity`, naming the value and the reason:

| Condition | Rule |
| :--- | :--- |
| Empty identity | Rejected. |
| Encoded output `.` or `..` | Rejected. Impossible from the current algorithm but checked defensively. |
| Encoded output longer than 200 bytes | Rejected; the budget stays below the 255-byte ZFS component limit. |
| Input that is not valid UTF-8 | Rejected rather than encoded byte-wise, so the round-trip is well defined. |
| A tag or repository containing a path separator | Allowed in the identity, encoded into the component; it cannot create nesting. |

## 🏷️ Version Properties

- `encoding_version: 1` is stored on every image record.
- `harry-potter:encoding=1` is set on the dataset.
- `harry-potter:identity=<canonical identity>` is set on the dataset.

The record and the property are deliberately redundant: either one alone can
recover the dataset after a crash during migration.

## 🔁 Migration on a Version Bump

When the binary ships encoder version `N` and a dataset records `M < N`:

1. compute `new = encode_N(identity)`;
2. if `potions/<new>` already exists, verify its
   `harry-potter:identity` matches and treat the dataset as migrated; if it
   differs, fail without touching either dataset;
3. otherwise `zfs rename potions/<old> potions/<new>`;
4. set `harry-potter:encoding=N`;
5. update the image record to the new dataset and version;
6. append an `encoding.migrate` event.

The order makes the operation idempotent and crash-safe:

| Crash point | Recovery on the next run |
| :--- | :--- |
| Before rename | Old name and old version; retry. |
| After rename, before property | New name exists; the identity property matches; set the version. |
| After property, before record | The record points at the old name; the new name's identity matches; update the record. |
| After record | Complete. |

A rename never destroys and recreates a dataset, so the `@base` snapshot and
any clones survive (SC-010).

## 🧪 Tests

- round-trip for ASCII, punctuation, UTF-8 and empty input;
- no two identities share an encoding, over a generated corpus;
- canonical output: no escaped whitelisted byte;
- `.`, `..`, invalid UTF-8, malformed escape and lowercase hex;
- exactly 200 bytes and 201 bytes;
- every crash point above, driven by a fake `ZFSManager`;
- a dataset with an unknown future version refuses and is left untouched.
