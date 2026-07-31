# Research: Local Dev Environment

## R1: PKI Generation with OpenSSL

**Decision**: Use `openssl` CLI to generate a self-signed CA, server cert, and client cert.

**Rationale**: `openssl` is universally available, the upstream OpenShell e2e scripts use the same approach (`e2e/support/gateway-common.sh` generates PKI with `openssl`), and we need exactly 3 cert pairs (CA, server, client). No need for cfssl or mkcert.

**Implementation**:
1. Generate CA key + self-signed CA cert (365 days)
2. Generate server key + CSR with SAN (localhost, 127.0.0.1) + sign with CA
3. Generate client key + CSR + sign with CA (for Podman driver mTLS)
4. Store in `scripts/.pki/{ca.crt, ca.key, server/tls.crt, server/tls.key, client/tls.crt, client/tls.key}`

**Alternatives considered**:
- `mkcert`: Installs CA into system trust store (too invasive for dev scripts)
- `cfssl`: Additional binary dependency, overkill for 3 certs

## R2: Keycloak Client Registration via Admin REST API

**Decision**: Use `curl` to register the `openshell-dashboard` client via the Keycloak Admin REST API after Keycloak starts.

**Rationale**: The upstream realm JSON (`scripts/keycloak-realm.json`) already defines the realm, users, and `openshell-cli` client. Adding the dashboard client at runtime via the admin API avoids forking the upstream realm file. The admin API is well-documented and the dev instance uses `admin/admin` credentials.

**Implementation**:
1. Get admin token: `POST /realms/master/protocol/openid-connect/token` with `admin/admin`
2. Check if client exists: `GET /admin/realms/openshell/clients?clientId=openshell-dashboard`
3. If not found, create: `POST /admin/realms/openshell/clients` with JSON payload
4. Client config: public, redirect URIs `http://localhost:3000/*`, web origins `http://localhost:3000`

**Alternatives considered**:
- Fork realm JSON: Would diverge from upstream, hard to keep in sync
- Keycloak CLI (`kcadm.sh`): Requires exec into container, more complex

## R3: Gateway Build and Process Management

**Decision**: Build with `cargo build -p openshell-server --bin openshell-gateway` and manage as a background process with PID file.

**Rationale**: The upstream e2e scripts use the same cargo build command. PID file management is standard for shell scripts. The gateway writes to a SQLite DB for persistence.

**Implementation**:
1. Build: `cargo build -p openshell-server --bin openshell-gateway` in `$OPENSHELL_DIR`
2. Locate binary: `$OPENSHELL_DIR/target/debug/openshell-gateway`
3. Start as background process, redirect stdout/stderr to `scripts/.state/gateway.log`
4. Write PID to `scripts/.state/gateway.pid`
5. Health check: poll `http://127.0.0.1:17671/healthz` until healthy (timeout 120s)

## R4: Podman Socket Detection on macOS

**Decision**: Detect the Podman socket path dynamically, warn if not available.

**Rationale**: On macOS, Podman runs in a VM (`podman machine`). The socket path varies by installation method (Homebrew vs pkg installer). The gateway's Podman compute driver needs the socket path in its TOML config.

**Implementation**:
1. Check `podman info --format '{{.Host.RemoteSocket.Path}}'` for the actual socket
2. Fallback to common paths: `$HOME/.local/share/containers/podman/machine/podman.sock`, `/run/podman/podman.sock`
3. If no socket found, print error suggesting `podman machine start`

## R5: BFF CA Certificate Trust

**Decision**: Use `GATEWAY_CA_CERT` environment variable to pass the CA cert path to the BFF's gateway client.

**Rationale**: The BFF's `gateway.New()` function already handles TLS vs plaintext based on the URL prefix. Adding CA cert support requires reading the cert file and adding it to the TLS config's RootCAs pool. Using an env var keeps the interface simple and matches the existing env-var-based configuration pattern.

**Implementation**:
1. In `gateway.New()`, check for `GATEWAY_CA_CERT` env var (or accept as parameter)
2. If set, read the PEM file and create a custom `tls.Config` with the CA in `RootCAs`
3. Use this config with `credentials.NewTLS()` instead of the default

## R6: Default Workspace Creation

**Decision**: Create a "default" workspace using the `openshell` CLI after gateway health check passes.

**Rationale**: The gateway starts with no workspaces. The dashboard needs at least one workspace to be useful. Using the CLI avoids reimplementing the gRPC call in bash. The upstream CLI already has `openshell workspace create`.

**Implementation**:
1. After gateway health check passes, obtain an admin token from Keycloak
2. Use `curl` or the `openshell` CLI to create workspace "default"
3. If workspace already exists (idempotent re-run), ignore the error

**Alternatives considered**:
- Direct gRPC call via `grpcurl`: Additional dependency
- Use `openshell` CLI: Requires the CLI to be built and configured, simpler to use `grpcurl` or raw `curl` against the gateway's gRPC-Web or REST endpoint

**Updated decision**: Use `grpcurl` if available, fall back to building and using the `openshell` CLI from the same source tree. The `CreateWorkspace` RPC is straightforward.
