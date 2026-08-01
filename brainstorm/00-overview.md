# Brainstorm Overview

Last updated: 2026-08-01

## Sessions

| # | Date | Topic | Status | Spec | Issue |
|---|------|-------|--------|------|-------|
| 01 | 2026-07-31 | sdk-migration | active | 002 | - |
| 02 | 2026-07-31 | local-dev-setup | active | 001 | - |
| 03 | 2026-08-01 | bidi-streaming-terminal | active | - | - |

## Open Threads
- JSON serialization: verify SDK domain types serialize to same JSON shape the frontend expects (from #01)
- Makefile cleanup: remove proto target after migration (from #01)
- Terminal feature flag: should features.terminal default to true or false? (from #03)
- Terminal idle timeout: should terminal sessions auto-disconnect after idle? (from #03)
- Terminal command: configurable via query param or hardcoded /bin/bash? (from #03)
- WebSocket origin: reuse allowedOrigins from App or separate config? (from #03)

## Parked Ideas
(none)
