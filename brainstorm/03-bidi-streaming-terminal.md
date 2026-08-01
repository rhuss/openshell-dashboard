# Brainstorm: Bidi Streaming Terminal Support via SDK

**Date:** 2026-08-01
**Status:** active

## Problem Framing

The SDK migration (PR #2) removed `terminal_handler.go` because bidi streaming RPCs were marked as deferred per the architecture rule ("No WebSockets"). However, the upstream dashboard already had a working WebSocket-based terminal (`SandboxTerminalTab.tsx` + `terminal_handler.go`) that bridged browser WebSocket connections to `ExecSandboxInteractive`. The frontend component still exists and is feature-flagged (`features.terminal`), but the backend handler is gone.

The SDK provides `Exec().Interactive()` which returns an `InteractiveSession` implementing `io.Reader`/`io.Writer` with `Resize()` and `ExitCode()`. This is actually simpler to bridge than the raw gRPC stream the original handler used.

## Approaches Considered

### A: SDK InteractiveSession WebSocket bridge (Recommended)

Add a new `terminal_handler.go` that uses the SDK's `Exec().Interactive()`:

1. WebSocket upgrade (gorilla/websocket, same as upstream)
2. Call `app.client.Exec().Interactive(ctx, workspace, name, cmd, cols, rows)`
3. Bridge with two goroutines:
   - `session.Read()` → WS binary write (stdout/stderr)
   - WS read → `session.Write()` (stdin) + JSON resize → `session.Resize()`
4. `session.ExitCode()` → WS close message

- Pros: simpler than the raw gRPC version (io.Reader/Writer vs manual proto message handling), SDK handles name-to-ID resolution, start message, and stream lifecycle internally. Frontend already exists and works.
- Cons: still uses WebSockets (the architecture rule says no), but upstream already broke this rule

### B: HTTP long-polling terminal

Replace WebSocket with HTTP long-polling: `/exec` endpoint that accepts stdin POST and returns stdout via chunked response.

- Pros: no WebSocket, works through any proxy
- Cons: terrible terminal UX (latency, no true bidirectional), needs significant frontend rewrite, xterm.js expects a stream

### C: Keep terminal disabled

Leave the terminal tab disabled until the federated proxy constraint is resolved.

- Pros: zero effort, respects architecture rule
- Cons: loses a working feature that upstream already ships

## Decision

**Approach A: SDK InteractiveSession WebSocket bridge.** The upstream repo already ships this feature with WebSockets. The SDK makes the handler simpler than before. The architecture rule exception is pragmatic: terminal is unusable without bidirectional streaming.

Security improvements over the upstream version:
- Validate WebSocket origin against `ALLOWED_ORIGINS` (upstream uses `CheckOrigin: return true`)
- Use the SDK's context-based auth (upstream passes token as query param)

## Key Requirements

1. New `backend/internal/api/terminal_handler.go` using SDK `Exec().Interactive()`
2. WebSocket upgrade with proper CORS origin validation
3. Two-goroutine bridge: session.Read→WS and WS→session.Write/Resize
4. ExitCode delivery via WS close message
5. Frontend `SandboxTerminalTab.tsx` already exists, no frontend changes needed
6. Route: `GET /api/v1/workspaces/{workspace}/sandboxes/{name}/terminal`
7. Auth: extract JWT from query param `token` (browser WebSocket limitation)

## Open Questions

- Should the `features.terminal` flag default to true or false? Upstream has it true.
- Should we add a connection timeout or idle disconnect for terminal sessions?
- The upstream handler uses `/bin/bash` as default command. Should this be configurable via query param?
- Should the WebSocket origin check use the same `allowedOrigins` from the App struct, or a separate config?
