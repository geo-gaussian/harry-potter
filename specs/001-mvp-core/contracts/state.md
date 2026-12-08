# 🗃️ State Contract: Phase 1 — MVP Core

**Feature**: `001-mvp-core` |
**Spec**: [../spec.md](../spec.md) |
**Data model**: [../data-model.md](../data-model.md) |
**Interfaces**: [internals.md](./internals.md)

## 🎯 Scope

This contract fixes how state is read, written, locked and migrated. The
record shapes live in [data-model.md](../data-model.md); this document covers
the guarantees and the error behaviour that callers depend on.

## 📂 Files and Permissions

| Path | Mode | Written |
| :--- | :--- | :--- |
| `<data_dir>` | `0700` | Once, by `host-setup`. |
| `<data_dir>/jails.json` | `0600` | Atomic replacement. |
| `<data_dir>/images.json` | `0600` | Atomic replacement. |
| `<data_dir>/ports.json` | `0600` | Atomic replacement. |
| `<data_dir>/events.jsonl` | `0600` | Append and `fsync`. |
| `<data_dir>/state.lock` | `0600` | `flock` target. |
| `<data_dir>/jails/<id>.conf` | `0600` | Created and removed with the jail. |

Each JSON document has `schema_version: 1` at the root. Each
`events.jsonl` line also carries `schema_version: 1`, because the file is a
log and cannot have a single root.

## 🔒 Locking

- One exclusive, non-blocking `flock(LOCK_EX|LOCK_NB)` on `state.lock`.
- Held only while reading or writing a state file, never across a download,
  extraction or long host wait.
- Contention returns `ErrLocked` naming the lock file; the command exits `1`.
- The lock is released on unlock, on process exit and on crash.

## ✍️ Atomic Replacement

For a rewritten file:

1. write `<file>.tmp` in the same directory with the final mode;
2. `fsync` the temporary file;
3. `rename` over the target;
4. `fsync` the directory;
5. remove a stale `.tmp` on the next write if it exists.

A crash before the rename leaves the old file intact; a crash after the rename
leaves the new file intact. A leftover `.tmp` is ignored by readers and
replaced by the next writer.

For `events.jsonl`, one `write` of a newline-terminated record followed by
`fsync`. A partial trailing line is treated as corruption, not silently
dropped, and the command refuses with the path.

## 📖 Read Rules

- Load the whole file, parse strictly and validate `schema_version` before any
  use.
- Unknown fields are tolerated for forward compatibility; a missing required
  field is corruption.
- A parse failure or an unexpected `schema_version` returns `ErrStateCorrupt`
  or `ErrSchemaTooNew` with the path and the observed version.
- A reader never overwrites a file it failed to parse.
- A reader never mutates records; corrections are written through the lock.

## 🔢 Schema Versioning

| Condition | Behaviour |
| :--- | :--- |
| `schema_version` equals `1` | Load. |
| `schema_version` is greater than `1` | Refuse with an upgrade message; do not write. |
| `schema_version` is missing or not `1` | Treat as corrupt; do not write. |

A later bump ships a migration that reads the old version, writes version `1`
and then the new version, and an event recording each step.

## 🧾 Event Log

```json
{"schema_version":1,"timestamp":"2026-12-08T03:00:02Z","action":"jail.run","subject":"a1b2c3d4e5","outcome":"success","detail":{}}
```

- `action` is a dotted verb, for example `host.setup`, `image.pull`,
  `jail.run`, `jail.stop`, `jail.remove`, `state.reconcile`,
  `encoding.migrate`.
- `subject` is the jail identifier, image identity or affected path.
- `outcome` is `success`, `failure` or `warning`.
- `detail` is optional, never contains environment values, image contents or
  secrets, and is omitted when empty.
- Events are append-only. There is no compaction in Phase 1.

## 🔁 Reconciliation Contract

Reconciliation runs before reporting or acting, inside the same lock as the
write it follows:

1. list running jails with `jls --libxo json`;
2. list datasets with `zfs list -H -p -o name`;
3. classify each record per [data-model.md](../data-model.md);
4. append one event per correction;
5. save the corrected file atomically.

Rules:

- A jail absent from the host is never reported as running.
- A `creating` or partial record stays partial until `rm` cleans it.
- A dataset present with no record is reported as orphaned residue by
  `state.reconcile`, not deleted automatically.
- The dataset path is never an identity key (R-16).

## ⚠️ Error Taxonomy

| Error | Meaning | Command result |
| :--- | :--- | :--- |
| `ErrLocked` | Another process holds the lock. | Exit `1`, names the lock file. |
| `ErrStateCorrupt` | Parse or required-field failure. | Exit `1`, names the path. |
| `ErrSchemaTooNew` | Unknown higher schema version. | Exit `1`, asks to upgrade. |
| `ErrNotRoot` | Non-root mutating invocation. | Exit `1`, names the required privilege. |
| `ErrBudgetExceeded` | Encoded dataset component too long. | Exit `1`, names the limit and length. |
| `ErrEncodingVersion` | Unknown encoding version on a dataset. | Exit `1`, no rename attempted. |

Errors are wrapped with `%w`, carry the path or resource, and are printed
once at the command boundary. Internal packages never print or exit.

## 🧪 Tests

- atomic replacement with a simulated crash before and after rename;
- directory `fsync` observed through an injected file-system seam;
- corrupt file, missing field and newer schema;
- lock contention with two processes;
- event append across a restart and a partial trailing line;
- reconciliation of every row in the state table.
