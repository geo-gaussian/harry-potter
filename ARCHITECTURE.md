# 🏗️ Architecture

## 🎯 Purpose and Status

harry-potter aims to offer a Docker-like command-line experience for managing
FreeBSD jails and related resources, backed by OpenZFS. The long-term product
covers jail lifecycle, images, virtual networks, volumes, resource limits and
system inspection. [BRD.md](./BRD.md) is the phased requirements baseline for
that goal.

The repository is currently a CLI scaffold. Jail, image, network, volume,
system and registry commands return a not-implemented error. Command names and
data types express intent, not working behaviour. Phase 1 of the BRD is the
first implementation target.

## 🧩 Current Structure

- `main.go` calls `command.Execute`.
- `command/` defines the Cobra command tree, flags, argument validation,
  top-level shorthands, configuration initialisation, and version output.
  Jail, image, network, volume, system, and registry operations currently
  return a not-implemented error.
- `internal/config/` defines configuration types and defaults;
  `internal/jail/` defines resource and state types. These types do not by
  themselves implement a runtime or persistence layer. They already model the
  long-term shape (image repository, tag and digest; mounts; resource limits;
  network endpoints), so Phase 1 should populate them rather than introduce
  parallel types.
- `.specify/` contains the Spec Kit templates, scripts, and workflow;
  `.github/skills/` contains the Copilot skills. Feature specifications will
  normally be created under `specs/`.
- The GitHub and Forgejo builder workflows run Go checks and cross-compile
  FreeBSD binaries. Phase 1 adds a `vmactions/freebsd-vm` E2E job; until then,
  neither workflow runs jail integration tests.

The root command asks Viper to read configuration, but the current scaffold
does not apply the example settings to a jail runtime. See
[DEVELOPMENT.md](./DEVELOPMENT.md) for validation and platform limitations.

## 🗺️ Planned Architecture

The following describes the intended design for Phase 1 and how later phases
extend it. Requirements and acceptance criteria live in [BRD.md](./BRD.md).

### 🧱 Layering

Commands stay thin. Each capability is implemented in a domain service that
depends on narrow interfaces for host interaction:

- `ZFSManager`: dataset creation, cloning, snapshot management and destruction;
- `JailManager`: jail creation, execution, status polling and teardown;
- `NetworkManager`: address allocation, interface attachment and `pf` anchor
  updates;
- `StateStore`: jail, image and port-allocation metadata plus an
  append-only event log;
- `CommandRunner`: executes a host command with separate arguments and returns
  stdout, stderr and an exit code.

Host adapters call `zfs`, `jail`, `jexec`, `jls` and `pfctl` with separate
arguments, always through `CommandRunner`. Business logic must not invoke host
tools directly, so that it is testable deterministically on any platform.

### 🗂️ ZFS Dataset Layout

The dataset root comes from configuration (`zfs.dataset`, default
`zroot/harry-potter`):

```text
<dataset>/
├── images/
│   ├── freebsd-14.5-release@base      # Base OS snapshot
│   └── <encoded-image>@layer-<hash>   # Cached build layers
└── jails/
    └── <jail_id>/                     # Writable clone of an image layer
```

Image identity is canonical in the state store as `repository:tag` plus a
digest; the dataset path is a derived, escaped representation. Jails are
writable clones of the layer snapshot they were created from.

### 🔁 Layer Lifecycle

A build step takes the parent layer snapshot, clones it to a working dataset,
applies the instruction inside a jail, snapshots the result as the new layer
and destroys the working clone. A failed step destroys the working clone before
returning. Cache lookup hashes the parent identity, the instruction and the
contents of copied files, so a matching layer is reused without executing the
step.

### 🌐 Network Model and Migration Path

Phase 1 assigns each jail an address on a dedicated loopback interface and
configures it to use that address. Jails share the host network stack, so they
are not isolated at layer 3.

Phase 4 replaces this with `epair(4)`/`bridge(4)` and VNET jails. To keep that
migration contained, jail state records a `network_mode` field from
Phase 1, address handling sits behind `NetworkManager`, and `pf` mapping logic
is independent of the addressing mode.

### 🧠 State and Recovery

State lives as JSON files under the configured data directory
(`/var/db/harry-potter` by default), avoiding a database or cgo dependency. On
startup the store reconciles with `jls` and `zfs list`, correcting jails
that were stopped, removed or partially created while the CLI was not running.

Dataset destruction unmounts `devfs` and `nullfs` first and then retries with
bounded backoff to tolerate `dataset is busy`. Teardown also releases the
address and removes the jail's `pf` rules.

### 🖥️ Execution Model

The MVP is a direct, root-privileged CLI with no daemon. Commands query the host
for live state, persist durable state through `StateStore`, and invoke host
tools with separate arguments. A daemon may be considered only if
observability or concurrency requirements later demand it.

### ✅ Testing Strategy

Every package, including adapters, targets 100% statement coverage. Only
`main.go`, generated code and the `osExecRunner` wrapper are excluded; the
wrapper is covered with real harmless commands.

Adapters are tested twice:

- **Unit tests** run against a fake `CommandRunner` and replay golden fixtures
  under `testdata/`. Fixtures are captured from a real FreeBSD host, and each
  set records the FreeBSD version and the command that produced it.
- **E2E tests** run the same behaviour in a real FreeBSD environment — the
  `vmactions` CI VM or a bhyve guest on the test host — using a dedicated
  file-backed pool and a test `pf` anchor. At each phase exit, one run executes
  directly on the pinned 14.5 host to validate the real NIC and LAN path. E2E
  is the source of truth: a unit test that passes while E2E fails is a defect
  in the unit test.

Machine-readable output (`zfs -H -p`, `jls --libxo json`) is preferred to keep
fixtures stable; `pfctl` text output is the most fragile and is reviewed when
the pinned FreeBSD release changes.

## 🔭 Open Decisions

The supported host baseline is pinned to FreeBSD 14.5-RELEASE in
[BRD.md](./BRD.md). These decisions remain and must be settled in phase
specifications rather than assumed:

- the kernel-versus-userland version check mechanism;
- the escaping scheme for `repository:tag` image identities in dataset names.

## 📚 Further Reading

- [BRD.md](./BRD.md) — phased requirements baseline and acceptance criteria.
- [README.md](./README.md) — intended interface and roadmap.
- [DEVELOPMENT.md](./DEVELOPMENT.md) — setup, checks and spec-driven workflow.
- [SECURITY.md](./SECURITY.md) — privilege, isolation and reporting policy.
