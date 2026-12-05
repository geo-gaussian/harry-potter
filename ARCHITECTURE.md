# 🏗️ Architecture

## 🎯 Purpose and Status

harry-potter aims to offer a Docker-like command-line experience for managing
FreeBSD jails and related resources. It is currently a CLI scaffold, not a
working jail manager. The implementation and architecture of future runtime
services are not yet agreed.

## 🧩 Current Structure

- `main.go` calls `command.Execute`.
- `command/` defines the Cobra command tree, flags, argument validation,
  top-level shorthands, configuration initialisation, and version output.
  Jail, image, network, volume, system, and registry operations currently
  return a not-implemented error.
- `internal/config/` defines configuration types and defaults;
  `internal/jail/` defines resource and state types. These types do not by
  themselves implement a runtime or persistence layer.
- `.specify/` contains the Spec Kit templates, scripts, and workflow;
  `.github/skills/` contains the Copilot skills. Feature specifications will
  normally be created under `specs/`.
- The GitHub and Forgejo builder workflows run Go checks and cross-compile
  FreeBSD binaries. Cross-compilation does not exercise jail operations.

The root command asks Viper to read configuration, but the current scaffold
does not apply the example settings to a jail runtime. See
[DEVELOPMENT.md](./DEVELOPMENT.md) for validation and platform limitations.

## 🔭 Future Decisions

Image storage, lifecycle and state management, privilege boundaries, network
and firewall integration, and recovery after partial failure need feature
specifications and reviewed plans. The command names and data types express
intent, not proof that those capabilities exist.
