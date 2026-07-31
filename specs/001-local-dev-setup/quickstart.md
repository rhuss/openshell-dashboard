# Quickstart: Local Dev Environment

## Prerequisites

- Podman installed and running (`podman machine start` on macOS)
- Rust toolchain installed (`cargo` on PATH)
- OpenShell repo cloned at `~/Work/projects/openshell` (or set `OPENSHELL_DIR`)
- `openssl` and `curl` available

## Start the dev stack

```bash
./scripts/dev-env.sh start
```

Expected output:
```
Checking prerequisites...
  ✓ podman available
  ✓ cargo available
  ✓ openssl available
  ✓ OpenShell source at /Users/you/Work/projects/openshell

Generating TLS certificates...
  ✓ CA certificate created (scripts/.pki/ca.crt)
  ✓ Server certificate created (scripts/.pki/server/tls.crt)
  ✓ Client certificate created (scripts/.pki/client/tls.crt)

Starting Keycloak...
  ✓ Container openshell-keycloak started on port 8180
  ✓ Keycloak healthy
  ✓ Dashboard OIDC client registered

Building gateway...
  ✓ openshell-gateway built
  ✓ Gateway started (PID 12345) on port 17670
  ✓ Gateway healthy
  ✓ Default workspace created

Ready! Run the dashboard with:

  export OPENSHELL_GATEWAY_URL=grpcs://localhost:17670
  export OIDC_ISSUER=http://localhost:8180/realms/openshell
  export OIDC_CLIENT_ID=openshell-dashboard
  export GATEWAY_CA_CERT=scripts/.pki/ca.crt
  make dev
```

## Validate the setup

### 1. Check component status

```bash
./scripts/dev-env.sh status
```

Expected: Both Keycloak and gateway reported as running.

### 2. Start the dashboard

```bash
export OPENSHELL_GATEWAY_URL=grpcs://localhost:17670
export OIDC_ISSUER=http://localhost:8180/realms/openshell
export OIDC_CLIENT_ID=openshell-dashboard
export GATEWAY_CA_CERT=scripts/.pki/ca.crt
make dev
```

Expected: BFF starts on port 8080, frontend on port 3000.

### 3. Log in via OIDC

1. Open `http://localhost:3000` in a browser
2. Should redirect to Keycloak login (`http://localhost:8180/...`)
3. Log in with `admin@test` / `admin`
4. Should redirect back to the dashboard with authenticated session

### 4. Verify gateway connectivity

```bash
# Get an admin token from Keycloak
TOKEN=$(curl -s -X POST http://localhost:8180/realms/openshell/protocol/openid-connect/token \
  -d 'grant_type=password&client_id=openshell-cli&username=admin@test&password=admin' \
  | jq -r .access_token)

# Call the BFF health endpoint
curl -s http://localhost:8080/api/v1/healthz | jq

# Call an authenticated endpoint
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/gateway | jq
```

## Stop the dev stack

```bash
./scripts/dev-env.sh stop
```

Expected: Keycloak container stopped, gateway process terminated.

## Rebuild gateway after upstream changes

```bash
cd ~/Work/projects/openshell && git pull
./scripts/dev-env.sh rebuild-gateway
```

Expected: Gateway stopped, rebuilt from source, restarted with same config.

## Convenience target

```bash
make dev-full
```

Equivalent to `./scripts/dev-env.sh start && make dev`.

## Test users

| Username | Password | Role | Capabilities |
|----------|----------|------|-------------|
| `admin@test` | `admin` | openshell-admin | Full access, workspace CRUD, platform admin |
| `user@test` | `user` | openshell-user | Workspace member, sandbox CRUD |
| `user-b@test` | `user-b` | openshell-user | Workspace member, sandbox CRUD |
