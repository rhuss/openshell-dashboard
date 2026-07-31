# Feature Specification: Local Dev Environment with TLS + OIDC + Podman

**Feature Branch**: `001-local-dev-setup`

**Created**: 2026-07-31

**Status**: Draft

**Input**: User description: "Local Dev Environment with TLS + OIDC + Podman setup for the OpenShell Dashboard"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Start the full dev stack with one command (Priority: P1)

A developer clones the dashboard repo and wants to run the full stack locally (Keycloak, gateway, dashboard) with real OIDC authentication and TLS. They run `./scripts/dev-env.sh start` and the script sets up everything needed, then they run `make dev` with the printed environment variables.

**Why this priority**: Without a working local stack, no OIDC or gateway integration testing is possible. This is the foundation for all other development work.

**Independent Test**: Run `./scripts/dev-env.sh start`, verify Keycloak is healthy on port 8180, gateway is healthy on port 17671, and the BFF can connect via gRPCs to the gateway.

**Acceptance Scenarios**:

1. **Given** a fresh clone with Podman available and the OpenShell repo at `~/Work/projects/openshell`, **When** the developer runs `./scripts/dev-env.sh start`, **Then** Keycloak starts in a Podman container on port 8180, self-signed TLS certificates are generated, the gateway binary is built and started with OIDC mode, and the script prints the environment variables needed for `make dev`.
2. **Given** the dev stack is already running, **When** the developer runs `./scripts/dev-env.sh start` again, **Then** the script detects the existing components and reports their status without restarting them (idempotent).
3. **Given** Podman is not available or the Podman machine is not started (macOS), **When** the developer runs `./scripts/dev-env.sh start`, **Then** the script prints a clear error message explaining what is needed.

---

### User Story 2 - Log in to the dashboard with OIDC (Priority: P1)

A developer starts the dev stack and opens the dashboard frontend at `http://localhost:3000`. The frontend redirects to Keycloak for login. The developer logs in with a test user (`admin@test/admin`), is redirected back, and sees the dashboard with their authenticated identity.

**Why this priority**: OIDC login is the primary auth flow the dashboard must support. Testing it locally catches integration bugs that `AUTH_DISABLED=true` misses.

**Independent Test**: Start the full stack, open the frontend, log in with `admin@test`, verify the dashboard shows the user identity and can fetch data from the gateway.

**Acceptance Scenarios**:

1. **Given** the dev stack is running, **When** the developer opens `http://localhost:3000` and logs in via Keycloak with `admin@test/admin`, **Then** the dashboard displays the authenticated user's identity and workspace data from the gateway.
2. **Given** the dev stack is running, **When** the developer logs in with `user@test/user`, **Then** the dashboard shows only the workspaces and sandboxes that user has access to (workspace-scoped RBAC).

---

### User Story 3 - Check status and stop the dev stack (Priority: P2)

A developer wants to check whether all components are running, or wants to shut everything down cleanly.

**Why this priority**: Lifecycle management is essential for daily development but secondary to the initial setup.

**Independent Test**: Run `./scripts/dev-env.sh status` and verify it reports the state of each component. Run `./scripts/dev-env.sh stop` and verify all components are shut down.

**Acceptance Scenarios**:

1. **Given** the dev stack is running, **When** the developer runs `./scripts/dev-env.sh status`, **Then** the script reports the status of Keycloak (container running/stopped), gateway (process running/stopped with PID), and prints the environment variables for `make dev`.
2. **Given** the dev stack is running, **When** the developer runs `./scripts/dev-env.sh stop`, **Then** Keycloak container is stopped and removed, gateway process is terminated, and state files are cleaned up (PID file removed, DB and PKI preserved).

---

### User Story 4 - Rebuild gateway after upstream changes (Priority: P3)

A developer pulls new changes in the upstream OpenShell repo and wants to rebuild the gateway binary without restarting Keycloak or regenerating TLS certificates.

**Why this priority**: Convenience feature for iterating on gateway changes, but not needed for initial setup.

**Independent Test**: Run `./scripts/dev-env.sh rebuild-gateway`, verify the gateway binary is rebuilt and the process is restarted with the same configuration.

**Acceptance Scenarios**:

1. **Given** the dev stack is running, **When** the developer runs `./scripts/dev-env.sh rebuild-gateway`, **Then** the gateway process is stopped, the binary is rebuilt from source, and the gateway is restarted with the same OIDC and TLS configuration.

---

### Edge Cases

- **Podman socket unavailable** (macOS without `podman machine start`): Script prints an error naming the missing socket, suggests `podman machine start`, and exits with code 1 before starting any component.
- **OpenShell source directory missing** (`OPENSHELL_DIR` does not exist or has no `Cargo.toml`): Script prints the expected path and exits with code 1. Does not attempt partial startup.
- **Port conflict** (8180 or 17670 already in use): Script detects the conflict with `lsof`/`ss`, prints which port is occupied and by which process, and exits with code 1.
- **Rust toolchain not installed** (`cargo` not on PATH): Script prints an error with a link to rustup.rs and exits with code 1.
- **Keycloak health check timeout** (container started but health endpoint not responding within 60 seconds): Script prints the last container logs (tail 20), stops the container, and exits with code 1.
- **Gateway build failure** (compilation error from `cargo build`): Script prints the compiler output, does not start the gateway process, and exits with code 1. Keycloak is left running so the developer can fix and re-run.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST provide a `scripts/dev-env.sh` script with `start`, `stop`, `status`, and `rebuild-gateway` subcommands
- **FR-002**: The `start` subcommand MUST start Keycloak as a Podman container named `openshell-keycloak` on port 8180, using the upstream realm configuration at `deploy/keycloak/realm-export.json` in the OpenShell repo
- **FR-003**: The `start` subcommand MUST generate self-signed TLS certificates (CA, server cert with SAN localhost/127.0.0.1, client cert) into `scripts/.pki/` if they do not already exist. Certificates are valid for 365 days.
- **FR-004**: The `start` subcommand MUST build the OpenShell gateway binary from source using `cargo build` and start it as a background process with OIDC mode, TLS, and Podman compute driver. On macOS the script MUST pass the Podman machine socket path (typically `$HOME/.local/share/containers/podman/machine/podman.sock`) to the gateway's compute driver configuration.
- **FR-005**: The `start` subcommand MUST register an `openshell-dashboard` OIDC client in Keycloak (public SPA client with redirect URIs `http://localhost:3000/*` and post-logout redirect `http://localhost:3000`) via the Keycloak admin API
- **FR-006**: The `start` subcommand MUST create a "default" workspace in the gateway (via the `CreateWorkspace` RPC) after it becomes healthy
- **FR-007**: The `start` subcommand MUST print the environment variables needed for `make dev` (OPENSHELL_GATEWAY_URL, OIDC_ISSUER, OIDC_CLIENT_ID, GATEWAY_CA_CERT)
- **FR-008**: The `start` subcommand MUST be idempotent (running it when components are already running reports status without restarting)
- **FR-009**: The `stop` subcommand MUST stop the Keycloak container and terminate the gateway process
- **FR-010**: The `status` subcommand MUST report whether each component (Keycloak, gateway) is running and print the environment variables if the stack is up
- **FR-011**: The `rebuild-gateway` subcommand MUST stop the gateway, rebuild the binary, and restart it with the same configuration
- **FR-012**: The BFF's gateway client (`gateway.New()`) MUST accept a CA certificate path via the `GATEWAY_CA_CERT` environment variable for trusting self-signed certificates
- **FR-013**: All generated state (PKI certs, gateway DB, PID files, logs) MUST be stored under `scripts/.pki/` and `scripts/.state/`, and these directories MUST be gitignored
- **FR-014**: The script MUST validate prerequisites (Podman available, OpenShell source directory exists, Rust toolchain installed) and print clear error messages for missing dependencies
- **FR-015**: The Makefile MUST include a `dev-full` target that runs `./scripts/dev-env.sh start` followed by `make dev`

### Key Entities

- **Dev Environment**: The collection of running components (Keycloak, gateway, dashboard) needed for local development
- **PKI**: Self-signed certificate authority and certificates for TLS communication between BFF and gateway
- **Keycloak Realm**: Pre-configured OIDC realm with test users and the dashboard client registration

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A developer can go from a fresh clone to a running authenticated dashboard in under 10 minutes (excluding initial Rust compilation time)
- **SC-002**: The `start` command completes successfully within 3 minutes (excluding first-time gateway build)
- **SC-003**: All three test users (admin, user, user-b) can log in through the dashboard frontend and see appropriate workspace-scoped data
- **SC-004**: The `stop` command cleanly shuts down all components within 30 seconds
- **SC-005**: Running `start` twice in a row does not produce errors or duplicate containers/processes

## Clarifications

### Session 2026-07-31

- Q: How long should the self-signed TLS certificates be valid? → A: 365 days for CA, server, and client certificates. Standard for dev environments; regenerate by deleting `scripts/.pki/` and re-running `start`.
- Q: How should the Keycloak dashboard client be registered? → A: Via the Keycloak Admin REST API (`POST /admin/realms/openshell/clients`) using the dev instance admin credentials (`admin/admin`). The script obtains an admin token first, then creates the client if it does not already exist (idempotent check via `GET /admin/realms/openshell/clients?clientId=openshell-dashboard`).

## Out of Scope

- CI/CD pipeline integration (this spec covers local development only)
- Production-grade TLS certificate management
- Multi-gateway or multi-Keycloak setups
- Frontend OIDC auth code (assumed already functional)
- Automated testing of the dev-env script itself (manual verification via acceptance scenarios)
- Docker support (Podman only, per project conventions)

## Assumptions

- Developer has Podman installed and running (on macOS, `podman machine` is started)
- Developer has the Rust toolchain installed (for building the gateway from source)
- Developer has the upstream OpenShell repo cloned at `~/Work/projects/openshell` (configurable via `OPENSHELL_DIR` env var)
- The upstream OpenShell repo includes PR #2445 (workspace RBAC) merged. The `start` script MUST verify that the `CreateWorkspace` RPC is available (gateway returns a valid response) as a prerequisite check; if not, it prints a warning that workspace RBAC support may be missing.
- Ports 8180, 17670, and 17671 are available on the developer's machine
- The developer has `openssl` available for PKI generation
- The dashboard frontend's OIDC integration is already functional (this spec covers the infrastructure, not the frontend auth code)
