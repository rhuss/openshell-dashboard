# Brainstorm: Local Dev Environment with TLS + OIDC + Podman

**Date:** 2026-07-31
**Status:** active

## Problem Framing

The dashboard needs a local development environment that exercises the full auth stack: Keycloak for OIDC, self-signed TLS to the OpenShell gateway, and the gateway with the latest RBAC workspace model (PR [#2445](https://github.com/NVIDIA/OpenShell/pull/2445)). Without this, development happens with `AUTH_DISABLED=true` and no real gateway, which misses auth integration bugs and RBAC behavior.

### Current State

- `make dev` starts the BFF (`AUTH_DISABLED=true`) and frontend dev server
- No local gateway setup exists in this repo
- Upstream OpenShell provides `scripts/keycloak-dev.sh` and `e2e/with-podman-gateway.sh` for test infrastructure, but these are designed for ephemeral e2e runs, not persistent dev environments
- The upstream Keycloak realm has `openshell-cli` (public, PKCE) and `openshell-ci` (confidential) clients but no dashboard-specific client

## Approaches Considered

### A: Script-per-component with setup script

Add `scripts/dev-env.sh` to the dashboard repo with `start`, `stop`, `status` subcommands. The script:
1. Starts Keycloak in Podman (container `openshell-keycloak`, port 8180)
2. Generates self-signed TLS PKI if not already present (CA + gateway server cert)
3. Builds the gateway binary from a configurable OpenShell source directory
4. Starts the gateway as a background process with OIDC mode pointed at Keycloak
5. Registers a `openshell-dashboard` OIDC client in Keycloak for the frontend
6. Prints env vars for `make dev`

Each component runs independently. Developer uses `make dev` as usual with the printed env vars.

- Pros: transparent, each component independently restartable, reuses upstream Keycloak config, works with hot reload
- Cons: multiple processes to manage, developer needs Rust toolchain for gateway build

### B: Makefile targets

Add `make dev-stack` (start infra) and `make dev-full` (infra + app).

- Pros: single command entry point
- Cons: infrastructure management in Makefile is unusual, harder to debug lifecycle

### C: Podman Compose

Full `compose.yml` with Keycloak, gateway, and dashboard containers.

- Pros: reproducible, single command
- Cons: gateway needs Rust build step before containerizing, hot reload doesn't work well in containers, heavy for development

## Decision

**Approach A: Script-per-component.** Best fit for active development where you need hot reload on the dashboard code and transparent access to each component. The script handles the infrastructure (Keycloak + PKI + gateway), and `make dev` handles the dashboard with the right env vars.

## Key Requirements

### Components and Ports

| Component | Type | Port | Container/Process |
|-----------|------|------|-------------------|
| Keycloak | Podman container | 8180 | `openshell-keycloak` |
| Gateway | Local process | 17670 (gRPCs), 17671 (health HTTP) | Background process |
| Dashboard BFF | Local process | 8080 | `make dev-backend` |
| Dashboard frontend | Local process | 3000 | `make dev-frontend` |

### PKI (Self-Signed TLS)

Generate into `scripts/.pki/` (gitignored):
- `ca.crt` + `ca.key`: Root CA
- `server/tls.crt` + `server/tls.key`: Gateway server cert (SAN: localhost, 127.0.0.1)
- `client/tls.crt` + `client/tls.key`: Client cert for Podman driver ↔ supervisor mTLS

### Keycloak Configuration

Reuse upstream's `scripts/keycloak-realm.json` from `~/Work/projects/openshell`. The realm provides:
- Realm: `openshell`
- Test users: `admin@test/admin` (openshell-admin), `user@test/user` (openshell-user), `user-b@test/user-b` (openshell-user)
- Existing clients: `openshell-cli` (public, PKCE), `openshell-ci` (confidential)

Add a `openshell-dashboard` client via Keycloak admin API after startup:
- Public client (SPA, no client secret)
- Redirect URIs: `http://localhost:3000/*`
- Web origins: `http://localhost:3000`
- Direct access grants enabled (for token testing)

### Gateway Configuration

Build from `~/Work/projects/openshell` (configurable via `OPENSHELL_DIR` env var):
```
cargo build -p openshell-server --bin openshell-gateway
```

Launch with:
- `--oidc-issuer http://localhost:8180/realms/openshell`
- `--oidc-audience openshell-cli` (or `openshell-dashboard` once client is created)
- `--tls-cert` / `--tls-key` pointing to generated PKI
- `--compute-drivers podman`
- `--db-url sqlite:scripts/.state/gateway.db?mode=rwc`

### Dashboard BFF Configuration

After `scripts/dev-env.sh start`, run:
```bash
export OPENSHELL_GATEWAY_URL=grpcs://localhost:17670
export OIDC_ISSUER=http://localhost:8180/realms/openshell
export OIDC_CLIENT_ID=openshell-dashboard
make dev
```

The BFF's gateway client already supports `grpcs://` prefix for TLS connections. The `tokenCredentials.RequireTransportSecurity()` returns `true` when TLS is detected.

### Script Interface

```bash
# Start everything (idempotent)
./scripts/dev-env.sh start

# Check status
./scripts/dev-env.sh status

# Stop and clean up
./scripts/dev-env.sh stop

# Rebuild gateway only (after upstream changes)
./scripts/dev-env.sh rebuild-gateway
```

### State Management

- PKI certs: `scripts/.pki/` (persistent, gitignored, regenerated on `start` if missing)
- Gateway DB: `scripts/.state/gateway.db` (persistent, gitignored)
- Gateway PID: `scripts/.state/gateway.pid`
- Gateway logs: `scripts/.state/gateway.log`

### TLS Trust

The BFF needs to trust the self-signed CA when connecting to the gateway via gRPCs. Options:
1. Set `GRPC_DEFAULT_SSL_ROOTS_FILE_PATH` env var pointing to the CA cert
2. Add TLS config to the gateway client constructor to load the CA cert
3. Use `grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{RootCAs: pool}))` with the CA pool

Option 2/3 requires a small code change to the dashboard's `gateway.New()` to accept a CA cert path. This is a reasonable change since production deployments may also use custom CAs.

## Open Questions

- Should the script also create a default workspace and provider in the gateway for immediate testing?
- Should we add a Makefile target (`make dev-full`) that wraps `scripts/dev-env.sh start && make dev` for convenience?
- The gateway's Podman driver needs a Podman socket. On macOS this requires `podman machine start`. Should the script check/handle this?
- How should the BFF load the self-signed CA cert? New CLI flag (`-tls-ca`), env var (`GATEWAY_CA_CERT`), or auto-detect from the PKI directory?
