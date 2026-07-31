# Implementation Tasks: Local Dev Environment

**Feature**: Local Dev Environment with TLS + OIDC + Podman
**Branch**: `001-local-dev-setup`
**Generated**: 2026-07-31
**Total Tasks**: 14

## Phase 1: Setup

- [ ] T001 Add `scripts/.pki/` and `scripts/.state/` to `.gitignore`
- [ ] T002 Create `scripts/dev-env.sh` skeleton with `start`, `stop`, `status`, `rebuild-gateway` subcommand routing and prerequisite checks (podman, cargo, openssl, OPENSHELL_DIR, port availability for 8180/17670 via `lsof`) in `scripts/dev-env.sh`

## Phase 2: Foundational (PKI + Keycloak)

- [ ] T003 Implement PKI generation function in `scripts/dev-env.sh`: generate CA (ca.crt/ca.key), server cert (server/tls.crt with SAN localhost,127.0.0.1), and client cert (client/tls.crt) into `scripts/.pki/` using openssl. Skip if certs already exist. 365-day validity.
- [ ] T004 Implement Keycloak start function in `scripts/dev-env.sh`: start `openshell-keycloak` container on port 8180 using upstream realm JSON from `$OPENSHELL_DIR/deploy/keycloak/realm-export.json`, health-check with 60s timeout, idempotent (skip if already running)
- [ ] T005 Implement Keycloak dashboard client registration function in `scripts/dev-env.sh`: obtain admin token from Keycloak, check if `openshell-dashboard` client exists, create if not (public SPA client, redirect `http://localhost:3000/*`, post-logout `http://localhost:3000`)

## Phase 3: User Story 1 - Start the full dev stack (P1)

- [ ] T006 [US1] Implement gateway build function in `scripts/dev-env.sh`: run `cargo build -p openshell-server --bin openshell-gateway` in `$OPENSHELL_DIR`, detect Podman socket path (macOS vs Linux), generate `scripts/.state/gateway.toml` config
- [ ] T007 [US1] Implement gateway start function in `scripts/dev-env.sh`: launch gateway as background process with OIDC mode (`--oidc-issuer`, `--oidc-audience`), TLS certs, Podman driver, SQLite DB at `scripts/.state/gateway.db`, write PID to `scripts/.state/gateway.pid`, health-check on port 17671 with 120s timeout
- [ ] T008 [US1] Implement default workspace creation in `scripts/dev-env.sh`: after gateway health check, obtain admin token from Keycloak, create "default" workspace via the gateway (using grpcurl or openshell CLI), idempotent
- [ ] T009 [US1] Implement env var printing in `scripts/dev-env.sh`: after all components are healthy, print export statements for OPENSHELL_GATEWAY_URL, OIDC_ISSUER, OIDC_CLIENT_ID, GATEWAY_CA_CERT
- [ ] T010 [US1] Add CA cert trust support to BFF gateway client: (1) in `backend/cmd/server/main.go` add `-gateway-ca-cert` flag with `GATEWAY_CA_CERT` env fallback, pass to `gateway.New()`; (2) in `backend/internal/gateway/client.go` change `New(gatewayURL string)` to `New(gatewayURL, caCertPath string)`, if `caCertPath` is non-empty load PEM file into `tls.Config.RootCAs` pool and use with `credentials.NewTLS()`

  **Interfaces**: `gateway.New(gatewayURL, caCertPath string) (*Client, error)` — callers pass empty string when no custom CA is needed

## Phase 4: User Story 3 - Status and Stop (P2)

- [ ] T011 [P] [US3] Implement `status` subcommand in `scripts/dev-env.sh`: check Keycloak container state via `podman inspect`, check gateway PID file and process liveness, print component status table and env vars if running
- [ ] T012 [P] [US3] Implement `stop` subcommand in `scripts/dev-env.sh`: stop and remove Keycloak container, kill gateway process via PID file, remove PID file (preserve DB, PKI, logs)

## Phase 5: User Story 4 - Rebuild Gateway (P3)

- [ ] T013 [US4] Implement `rebuild-gateway` subcommand in `scripts/dev-env.sh`: stop gateway process, rebuild binary with cargo, restart with same config from `scripts/.state/gateway.toml`

## Phase 6: Polish

- [ ] T014 Add `dev-full` target to `Makefile` that runs `./scripts/dev-env.sh start` then `$(MAKE) dev`

## Dependencies

```
T001 ─┐
T002 ─┤
      ├─► T003 ─► T004 ─► T005 ─► T006 ─► T007 ─► T008 ─► T009
      │                                     │
      │                                     └─► T010 (parallel, Go code)
      │
      ├─► T011 (after T009, needs running stack to test)
      ├─► T012 (after T009, needs running stack to test)
      └─► T013 (after T009, needs running stack to test)
            │
            └─► T014 (after all subcommands work)
```

## Parallel Execution Opportunities

- **T010** (Go code change) can run in parallel with T006-T009 (script development)
- **T011** and **T012** (status/stop) can run in parallel with each other
- **T003**, **T004**, **T005** are sequential (each depends on the prior)

## Implementation Strategy

**MVP (User Story 1 only)**: T001-T010. Delivers a working `start` command with full TLS + OIDC + gateway. Developer can start the stack and run `make dev`.

**Increment 2**: T011-T012. Adds `status` and `stop` for lifecycle management.

**Increment 3**: T013-T014. Adds `rebuild-gateway` convenience and Makefile integration.
