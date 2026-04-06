<!--
Sync Impact Report
===================
Version change: 0.0.0 → 1.0.0 (initial ratification)
Modified principles: N/A (first version)
Added sections:
  - Core Principles (5): EdgeX Integration, Device Abstraction,
    Structured Observability, Simplicity & YAGNI, Container Security
  - Operational Constraints
  - Development Workflow
  - Governance
Removed sections: N/A
Templates requiring updates:
  - .specify/templates/plan-template.md — ✅ no update needed
    (Constitution Check section is generic and will reference this file)
  - .specify/templates/spec-template.md — ✅ no update needed
    (requirements template is generic)
  - .specify/templates/tasks-template.md — ✅ no update needed
    (task phases are generic)
Follow-up TODOs: none
-->

# Nue Constitution

## Core Principles

### I. EdgeX Integration First

All device communication MUST flow through EdgeX Foundry APIs
(Core Data, Core Command, Core Metadata). Direct device access from
the `nue` application layer is prohibited.

- Sensor reads MUST use the Core Data readings API.
- Actuator commands MUST use the Core Command SET API.
- Device onboarding and profile management MUST use Core Metadata.
- EdgeX service versions MUST be pinned in `docker-compose.yml`
  and upgraded intentionally, never implicitly.

**Rationale**: EdgeX provides protocol abstraction, event
persistence, and a stable contract boundary. Bypassing it couples
the application to hardware specifics and breaks the edge platform
model.

### II. Device Abstraction via Profiles

Each physical protocol (BACnet, serial, Modbus, etc.) MUST be
encapsulated in its own EdgeX Device Service with a declarative
device profile (YAML).

- New device types MUST be added as profiles under
  `config/device-<protocol>/profiles/`, not as application code.
- The `nue` binary MUST remain protocol-agnostic; it reads
  EdgeX resources by name, never raw protocol frames.
- Custom Device Services (e.g., `device-serial`) MUST implement
  the EdgeX Device SDK `ProtocolDriver` interface and live in
  their own Go module with an independent `go.mod`.

**Rationale**: Profile-driven configuration allows field engineers
to add devices without recompiling. Separate modules prevent
dependency sprawl in the core application.

### III. Structured Observability

All runtime components MUST emit structured JSON logs via
`log/slog` (or the EdgeX SDK logger for Device Services).

- Log entries MUST include `device`, `error` (when applicable),
  and operation-specific fields as key-value pairs.
- Metric-bearing data (sensor readings, command outcomes) MUST
  be logged at `Info` level with parseable fields so downstream
  systems can ingest them.
- Sensitive values (credentials, tokens) MUST NOT appear in logs.

**Rationale**: Edge deployments are often headless; structured
logs are the primary diagnostic channel. Consistent format enables
aggregation and alerting without custom parsers.

### IV. Simplicity & YAGNI

Every addition MUST solve a current, demonstrated need.

- No abstraction layers, interfaces, or generics unless two or
  more concrete consumers exist today.
- Prefer standard library over third-party dependencies. New
  dependencies MUST be justified in the commit message or PR
  description.
- Configuration MUST use environment variables and CLI flags
  (twelve-factor style). No bespoke config file formats in the
  core binary.

**Rationale**: Edge software runs on constrained hardware with
long update cycles. Unnecessary complexity increases the surface
area for failures that are expensive to debug remotely.

### V. Container Security Defaults

All Docker Compose services MUST follow least-privilege defaults.

- Containers MUST run with `read_only: true` where feasible.
- `security_opt: no-new-privileges:true` MUST be set on every
  service.
- Host ports MUST bind to `127.0.0.1` unless external network
  access is explicitly required and documented.
- EdgeX security secret store MUST remain disabled
  (`EDGEX_SECURITY_SECRET_STORE: "false"`) only in development
  profiles; production profiles MUST enable it.

**Rationale**: Edge devices are physically accessible and often
on flat networks. Defence-in-depth at the container layer reduces
blast radius from a compromised service.

## Operational Constraints

- **Language**: Go (minimum 1.22). Device Services use the EdgeX
  Device SDK v4.
- **Orchestration**: Docker Compose for local and single-node
  edge deployments.
- **Message Bus**: MQTT (Eclipse Mosquitto) as configured by
  EdgeX Core Keeper.
- **Database**: PostgreSQL for EdgeX persistence. The `nue`
  binary itself MUST remain stateless.
- **Build**: `make build` produces a single static binary under
  `bin/`. No additional build tooling required for the core
  binary.

## Development Workflow

- Every change MUST compile (`go build ./...`) and pass
  `go vet ./...` before being committed.
- Commit messages MUST follow Conventional Commits
  (`feat:`, `fix:`, `docs:`, `chore:`, etc.).
- Feature work MUST happen on a branch; direct pushes to `main`
  are prohibited.
- Docker Compose changes MUST be validated with
  `docker compose config` before merging.
- New Device Service modules MUST include a `Dockerfile` that
  produces a minimal image (multi-stage build, scratch or
  distroless base).

## Governance

This constitution is the authoritative source for project-wide
rules. It supersedes informal agreements and ad-hoc practices.

- **Amendment procedure**: Propose a change via pull request
  to `.specify/memory/constitution.md`. The PR description MUST
  state the version bump rationale (MAJOR/MINOR/PATCH). At least
  one maintainer approval is required before merge.
- **Versioning**: Semantic versioning (MAJOR.MINOR.PATCH).
  - MAJOR: Removal or incompatible redefinition of a principle.
  - MINOR: New principle or materially expanded guidance.
  - PATCH: Clarification, wording, or typo fix.
- **Compliance review**: All PRs SHOULD be checked against the
  principles listed here. Violations MUST be documented and
  justified (in the Complexity Tracking table of the plan) or
  resolved before merge.

**Version**: 1.0.0 | **Ratified**: 2026-04-05 | **Last Amended**: 2026-04-05
