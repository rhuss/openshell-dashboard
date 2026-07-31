# Implementation Plan: Local Dev Environment

**Branch**: `001-local-dev-setup` | **Date**: 2026-07-31 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/001-local-dev-setup/spec.md`

## Summary

Create a `scripts/dev-env.sh` script that orchestrates Keycloak (Podman), self-signed TLS PKI, and the OpenShell gateway for local development with real OIDC authentication. Add a small Go code change to support custom CA certificates in the BFF's gateway client.

## Technical Context

**Language/Version**: Bash (script), Go 1.25 (BFF change)

**Primary Dependencies**: Podman, OpenSSL, Cargo/Rust (for gateway build), curl (for Keycloak API)

**Storage**: SQLite (gateway DB at `scripts/.state/gateway.db`)

**Testing**: Manual integration testing (run script, verify components, log in via browser)

**Target Platform**: macOS (primary, Podman machine), Linux (secondary, native Podman)

**Project Type**: Developer tooling (shell script + minor Go change)

**Performance Goals**: `start` completes within 3 minutes (excluding first gateway build)

**Constraints**: Requires Podman, Rust toolchain, OpenShell source repo

**Scale/Scope**: Single-developer local environment

## Global Constraints

- **Container runtime**: Podman only (no Docker). Use `podman` CLI exclusively.
- **Primary platform**: macOS (Podman machine socket). Secondary: Linux (native Podman socket).
- **Rust toolchain**: Required for gateway build (`cargo build`). No pre-built binaries.
- **TLS certificates**: Self-signed via `openssl`, 365-day validity, stored in `scripts/.pki/` (gitignored).
- **State directory**: `scripts/.state/` for runtime artifacts (gitignored).
- **Keycloak realm source**: `$OPENSHELL_DIR/deploy/keycloak/realm-export.json` (upstream repo).

## Constitution Check

Constitution is not customized (template only). No project-specific gates to check.

## Project Structure

### Documentation (this feature)

```text
specs/001-local-dev-setup/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
└── tasks.md             # Phase 2 output (created by /speckit-tasks)
```

### Source Code (repository root)

```text
scripts/
├── dev-env.sh           # Main dev environment script (NEW)
├── .pki/                # Generated TLS certs (gitignored)
│   ├── ca.crt
│   ├── ca.key
│   ├── server/
│   │   ├── tls.crt
│   │   └── tls.key
│   └── client/
│       ├── tls.crt
│       └── tls.key
└── .state/              # Runtime state (gitignored)
    ├── gateway.db
    ├── gateway.log
    ├── gateway.pid
    └── gateway.toml

backend/
├── cmd/server/main.go   # Add GATEWAY_CA_CERT env var (MODIFIED)
└── internal/gateway/
    └── client.go         # Add CA cert loading to New() (MODIFIED)

Makefile                  # Add dev-full target (MODIFIED)
.gitignore                # Add scripts/.pki/ and scripts/.state/ (MODIFIED)
```

**Structure Decision**: This feature adds a shell script and modifies 4 existing files. No new packages or directories beyond `scripts/`.
