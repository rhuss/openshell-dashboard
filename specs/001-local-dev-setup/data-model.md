# Data Model: Local Dev Environment

This feature is developer tooling (shell script). There are no application-level entities or database schemas. The "data" is file-system state managed by the script.

## File System State

### PKI Artifacts (`scripts/.pki/`)

| Path | Format | Created By | Used By | Lifetime |
|------|--------|------------|---------|----------|
| `ca.crt` | PEM X.509 | `openssl` (script) | Gateway TLS, BFF TLS trust | 365 days |
| `ca.key` | PEM RSA 4096 | `openssl` (script) | Signing server/client certs | 365 days |
| `server/tls.crt` | PEM X.509 | `openssl` (script) | Gateway `--tls-cert` | 365 days |
| `server/tls.key` | PEM RSA 4096 | `openssl` (script) | Gateway `--tls-key` | 365 days |
| `client/tls.crt` | PEM X.509 | `openssl` (script) | Gateway Podman driver mTLS | 365 days |
| `client/tls.key` | PEM RSA 4096 | `openssl` (script) | Gateway Podman driver mTLS | 365 days |

### Runtime State (`scripts/.state/`)

| Path | Format | Created By | Purpose |
|------|--------|------------|---------|
| `gateway.pid` | Plain text (integer) | Script | Track gateway process for stop/status |
| `gateway.log` | Plain text | Gateway stdout/stderr | Debugging gateway issues |
| `gateway.db` | SQLite | Gateway | Persistent gateway state (workspaces, sandboxes) |
| `gateway.toml` | TOML | Script | Gateway configuration file |

### Keycloak State

Keycloak state lives inside the Podman container (`openshell-keycloak`). The realm is imported from the upstream JSON on first start. The `openshell-dashboard` client is registered via the admin API and persists in Keycloak's internal H2 database within the container. Stopping and removing the container loses this state; the script re-registers the client on each `start`.

## Configuration Flow

```
Environment Variables (user)
    │
    ├── OPENSHELL_DIR → OpenShell source directory
    ├── KEYCLOAK_PORT → Override default 8180
    │
    ▼
scripts/dev-env.sh start
    │
    ├── generates → scripts/.pki/* (if missing)
    ├── generates → scripts/.state/gateway.toml
    ├── starts → Podman container (Keycloak)
    ├── builds → gateway binary (cargo)
    ├── starts → gateway process
    ├── registers → Keycloak client (admin API)
    │
    ▼
Prints env vars for make dev:
    OPENSHELL_GATEWAY_URL=grpcs://localhost:17670
    OIDC_ISSUER=http://localhost:8180/realms/openshell
    OIDC_CLIENT_ID=openshell-dashboard
    GATEWAY_CA_CERT=scripts/.pki/ca.crt
```
