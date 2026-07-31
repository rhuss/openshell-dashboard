# Brainstorm: Migrate BFF from gRPC to Go SDK

**Date:** 2026-07-31
**Status:** active

## Problem Framing

The dashboard BFF (`backend/internal/gateway/`) wraps ~40 protoc-generated gRPC stubs directly. The [openshell-sdk-go](https://github.com/rhuss/openshell-sdk-go) provides a higher-level, typed Go client with clean domain types, error handling, a fake client for testing, and converters that hide proto details. Switching to the SDK removes the proto/gen dependency from the dashboard, gives us a testable fake client, and aligns the dashboard with the official SDK surface.

### Prerequisites (SDK-side, tracked in openshell-sdk-go brainstorms)

The SDK needs 4 features before the dashboard can use it:

1. **Proto sync** (brainstorm #025) - sync from upstream post-PR [#2445](https://github.com/NVIDIA/OpenShell/pull/2445)
2. **Workspace scoping** (brainstorm #026, issue [#33](https://github.com/rhuss/openshell-sdk-go/issues/33)) - add workspace param to all sub-clients
3. **Workspace CRUD + GatewayInfo + GetCurrentUser** (brainstorm #027, issues [#32](https://github.com/rhuss/openshell-sdk-go/issues/32), [#34](https://github.com/rhuss/openshell-sdk-go/issues/34))
4. **Inference client** (brainstorm #028) - 3 user-facing RPCs

### Current BFF Gateway Surface (~40 methods across 7 files)

| File | Methods |
|------|---------|
| `client.go` | New, Close, Health, GetGatewayInfo, GetCurrentUser, ExecSandboxInteractive |
| `sandboxes.go` | CreateSandbox, GetSandbox, ListSandboxes, ExecSandbox, DeleteSandbox |
| `workspaces.go` | CreateWorkspace, GetWorkspace, ListWorkspaces, DeleteWorkspace, AddWorkspaceMember, RemoveWorkspaceMember, ListWorkspaceMembers |
| `providers.go` | CreateProvider, GetProvider, ListProviders, DeleteProvider, UpdateProvider, GetProviderRefreshStatus, ConfigureProviderRefresh, RotateProviderCredential, DeleteProviderRefresh, ListProviderProfiles |
| `policies.go` | UpdateSandboxPolicy, SetGlobalPolicy, DeleteGlobalPolicy, GetSandboxPolicyStatus, ListSandboxPolicies, GetDraftPolicy, ApproveDraftChunk, RejectDraftChunk, ApproveAllDraftChunks, GetGatewaySettings, SetSetting, DeleteSetting, EditDraftChunk, UndoDraftChunk, ClearDraftChunks, GetDraftHistory |
| `inference.go` | SetInferenceRoute, GetInferenceRoute, DeleteInferenceRoute |
| `logs.go` | GetSandboxLogs, ListSandboxProviders, AttachSandboxProvider, DetachSandboxProvider |
| `services.go` | ExposeService, ListServices, GetService, DeleteService |

## Approaches Considered

### A: Full swap (replace gateway package entirely)

Delete `internal/gateway/`, add SDK as a Go module dependency. Create a thin adapter that wraps `openshell.ClientInterface` with per-request auth via a context-based `AuthProvider`. Update all handlers to use SDK types.

- Pros: clean cut, no hybrid state, removes proto/gen from dashboard
- Cons: big bang change, all handlers change at once

### B: Incremental migration (handler by handler)

Keep both `internal/gateway/` and the SDK client. Migrate one handler file at a time (e.g., sandboxes first, then providers). Remove the gateway package when the last handler is migrated.

- Pros: smaller PRs, can test each resource type independently
- Cons: two client instances in memory, temporarily more complex

### C: Adapter pattern (wrap SDK behind current gateway interface)

Create a new `internal/gateway/` implementation that delegates to the SDK client but keeps the same method signatures. Handlers don't change.

- Pros: zero handler changes, purely internal swap
- Cons: maintains two type systems (SDK types converted back to proto-shaped types), defeats the purpose of using cleaner SDK types

## Decision

**Approach A: Full swap.** The dashboard is a fresh codebase (single initial commit). There's no legacy burden or risk of regressions across a large test suite. A clean swap is straightforward and avoids the complexity of maintaining two client layers.

### Auth Integration

The SDK's `AuthProvider` interface (`grpc.PerRPCCredentials`) receives `context.Context`, so per-request JWT forwarding works without SDK changes:

```go
type contextAuth struct{}

func (c *contextAuth) GetRequestMetadata(ctx context.Context, _ ...string) (map[string]string, error) {
    token := auth.TokenFromContext(ctx)
    if token == "" {
        return nil, nil
    }
    return map[string]string{"authorization": "Bearer " + token}, nil
}

func (c *contextAuth) RequireTransportSecurity() bool { return false }
```

### Handler Changes

Each handler switches from proto types to SDK domain types. Example:

```go
// Before (direct gRPC):
sandboxes, err := app.gateway.ListSandboxes(ctx, workspace, limit, offset, labelSelector)
// sandboxes is []*openshellv1.Sandbox (proto type)

// After (SDK):
sandboxes, err := app.client.Sandboxes().List(ctx, workspace, openshell.WithLimit(limit))
// sandboxes is []*openshell.Sandbox (SDK domain type)
```

### What Gets Deleted

- `backend/proto/` - all proto files (no longer needed)
- `backend/gen/` - all generated Go stubs
- `backend/internal/gateway/` - entire package
- Proto-related deps from `go.mod` (protobuf, gRPC may stay as transitive deps of the SDK)

### What Gets Added

- SDK dependency in `go.mod`: `github.com/rhuss/openshell-sdk-go`
- `backend/internal/sdkclient/` (or similar) - thin adapter with context-based auth
- Updated handler imports/types throughout `backend/internal/api/`

### Testing Improvements

The SDK's fake client (`openshell/v1/fake/`) enables handler unit tests without a real gateway. Currently the handlers can only be tested against a live gateway or with manually mocked gRPC stubs.

## Key Requirements

1. SDK prerequisites must be complete (brainstorms #025-#028 in openshell-sdk-go)
2. Create context-based `AuthProvider` for per-request JWT forwarding
3. Replace all handler code to use SDK client + domain types
4. Remove `backend/proto/`, `backend/gen/`, `internal/gateway/`
5. Update `Makefile` to remove `proto` target (no longer needed in dashboard)
6. Verify all REST endpoints return the same JSON shape (SDK types may serialize differently)
7. Test with a real gateway to confirm end-to-end compatibility

## Open Questions

- JSON serialization: the SDK uses its own Go struct types with `json` tags. Need to verify the JSON output matches what the frontend expects (field names, casing, nested structure). If not, response DTOs in `internal/models/` may need updating.
- `ExecSandboxInteractive` (bidi streaming): the dashboard has a WebSocket terminal handler that uses this. The SDK has `Exec().Interactive()`. Need to check compatibility with the terminal handler's WebSocket bridging.
- Should `Makefile` targets change? `make proto` becomes unnecessary. `make dev` and `make build` should work without proto generation.

---

## Revisit: 2026-07-31

### Updated Problem Framing

All 4 SDK prerequisites are now complete:

1. **Proto sync** (brainstorm #025): done, protos synced from upstream post-PR #2445
2. **Workspace scoping** (brainstorm #026): done, all sub-clients accept workspace parameter
3. **Workspace CRUD + GatewayInfo + GetCurrentUser** (brainstorm #027): done, new sub-clients added
4. **Inference client** (brainstorm #028): done, 3 user-facing RPCs wrapped

The local dev environment (`scripts/dev-env.sh`) with Keycloak + TLS + gateway is also working, providing a real test environment for the migration.

### Updated Decision

Original decision (Approach A: full swap) confirmed. No changes to the approach. Ready for implementation via `/speckit-spex-ship`.

### Open Threads

- The `GATEWAY_CA_CERT` env var added in the dev-env feature needs to be preserved through the migration (the SDK client must also support custom CA certs)
- The `scripts/dev-env.sh` script references the gateway binary path; after SDK migration it should still work since we only change the BFF, not the gateway
- Frontend TypeScript types may need updating if SDK domain types serialize differently from proto types
