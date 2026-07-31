# Code Review: Local Dev Environment with TLS + OIDC + Podman

**Spec:** specs/001-local-dev-setup/spec.md
**Date:** 2026-07-31
**Reviewer:** Claude (speckit.spex-gates.review-code)

## Compliance Summary

**Overall Score: 100%**

- Functional Requirements: 15/15 (100%)
- Error Handling: 6/6 (100%)
- Edge Cases: 6/6 (100%)
- Non-Functional: N/A (out of scope per spec)

### Detailed Compliance Matrix

| Req | Description | Implementation | Status |
|-----|-------------|----------------|--------|
| FR-001 | Script with 4 subcommands | scripts/dev-env.sh:575-585 | Compliant |
| FR-002 | Keycloak container on 8180 | scripts/dev-env.sh:150-194 | Compliant |
| FR-003 | TLS certs (CA, server+SAN, client), 365 days | scripts/dev-env.sh:105-143 | Compliant |
| FR-004 | Build gateway + OIDC/TLS/Podman + macOS socket | scripts/dev-env.sh:260-407 | Compliant |
| FR-005 | Register OIDC client via admin API | scripts/dev-env.sh:196-258 | Compliant |
| FR-006 | Create default workspace | scripts/dev-env.sh:409-450 | Compliant |
| FR-007 | Print env vars | scripts/dev-env.sh:452-462 | Compliant |
| FR-008 | Idempotent start | scripts/dev-env.sh:464-487 | Compliant |
| FR-009 | Stop Keycloak + gateway | scripts/dev-env.sh:489-512 | Compliant |
| FR-010 | Status reporting with env vars | scripts/dev-env.sh:514-539 | Compliant |
| FR-011 | Rebuild-gateway | scripts/dev-env.sh:542-558 | Compliant |
| FR-012 | BFF accepts GATEWAY_CA_CERT | backend/cmd/server/main.go:32, backend/internal/gateway/client.go:53-96 | Compliant |
| FR-013 | State in .pki/.state, gitignored | .gitignore:15-16 | Compliant |
| FR-014 | Prerequisite validation | scripts/dev-env.sh:28-103 | Compliant |
| FR-015 | Makefile dev-full target | Makefile:35-37 | Compliant |

### Edge Case Coverage

| Edge Case | Implementation | Status |
|-----------|----------------|--------|
| Podman unavailable | scripts/dev-env.sh:32-42, 260-300 | Compliant |
| OpenShell source missing | scripts/dev-env.sh:65-71 | Compliant |
| Port conflict (8180/17670) | scripts/dev-env.sh:80-103 | Compliant |
| Rust toolchain missing | scripts/dev-env.sh:44-48 | Compliant |
| Keycloak health timeout (60s) | scripts/dev-env.sh:177-193 | Compliant |
| Gateway build failure | scripts/dev-env.sh:302-309 | Compliant |

---

## Deep Review Report

**Date:** 2026-07-31
**Branch:** 001-local-dev-setup
**Rounds:** 0 (no fix loop needed)
**Gate Outcome:** PASS
**Invocation:** quality-gate

### Summary

| Severity | Found | Fixed | Remaining |
|----------|-------|-------|-----------|
| Critical | 0 | 0 | 0 |
| Important | 0 | 0 | 0 |
| Minor | 2 | - | 2 |
| Notable | 1 | - | 1 |
| **Total** | **3** | **0** | **3** |

**Agents completed:** 5/5 (+ 1 external tool)
**Agents failed:** Codex (no OpenAI credits)

### Review Agents

| Agent                   | Found | Fixed | Remaining | Status    |
|-------------------------|-------|-------|-----------|-----------|
| Correctness             |     1 |     0 |         1 | completed |
| Architecture & Idioms   |     0 |     0 |         0 | completed |
| Security                |     0 |     0 |         0 | completed |
| Production Readiness    |     1 |     0 |         1 | completed |
| Test Quality            |     1 |     0 |         1 | completed |
| CodeRabbit (external)   |     0 |     0 |         0 | completed (0 in-scope findings; 11 against brainstorm/specs/ excluded) |
| Copilot (external)      |     0 |     0 |         0 | skipped (CLI not installed) |
| Codex (external)        |     0 |     0 |         0 | failed (no OpenAI credits) |
| Test Suite (regression) |     0 |     0 |         0 | skipped (no fix loop needed) |
|-------------------------|-------|-------|-----------|-----------|
| Total                   |     3 |     0 |         3 |           |

Clean review: no Critical or Important findings across 5 agents + 1 external tool.

### Findings

#### FINDING-1
- **Severity:** Minor
- **Confidence:** 72
- **File:** scripts/dev-env.sh:114-141
- **Category:** correctness
- **Source:** correctness-agent
- **Round found:** 1
- **Resolution:** remaining (Minor, no fix required for gate)

**What is wrong:**
The `generate_pki()` function redirects stderr to `/dev/null` on all `openssl` commands (e.g., `openssl genrsa ... 2>/dev/null`, `openssl req ... 2>/dev/null`). If certificate generation fails for a non-obvious reason (e.g., unsupported key algorithm, filesystem permission issue), the error message is hidden from the developer. The `set -e` flag will still terminate the script on failure, but with no visible explanation.

**Why this matters:**
A developer hitting an openssl failure would see the script exit with no error message, making debugging difficult. This is mitigated by `set -e` catching the failure and the step header ("Generating TLS certificates") providing context, but the actual openssl error text is lost.

**How to resolve:**
Redirect openssl stderr to a temp file and only suppress on success, or allow stderr through (openssl progress output is minimal). Since this is Minor and the script still fails fast on errors, no gate action needed.

#### FINDING-2
- **Severity:** Minor
- **Confidence:** 75
- **File:** scripts/dev-env.sh:464-487
- **Category:** production-readiness
- **Source:** production-readiness-agent
- **Round found:** 1
- **Resolution:** remaining (Minor, no fix required for gate)

**What is wrong:**
The `cmd_start()` function does not install a `trap` handler for SIGINT/SIGTERM. If a developer presses Ctrl-C during the start sequence (e.g., after Keycloak starts but before gateway starts), the script exits immediately, leaving partial state: Keycloak running but gateway not started, PID files potentially not written.

**Why this matters:**
The `stop` command handles cleanup of both components, so the developer can recover. But an unexpected Ctrl-C during start could leave the developer confused about the stack state. This is a dev tool ergonomic issue, not a correctness bug.

**How to resolve:**
Add `trap 'cmd_stop; exit 1' INT TERM` at the top of `cmd_start()`. Since this is Minor and the `stop` command provides cleanup, no gate action needed.

### Notable Observations

#### NOTABLE-1
- **File:** backend/internal/gateway/client.go:53-96
- **Category:** test-quality
- **Source:** test-quality-agent
- **Description:** The `New()` function's CA cert loading path (lines 69-80) has no unit test coverage. The new `GATEWAY_CA_CERT` parameter is an integration point that could break silently (e.g., wrong PEM format, invalid cert chain).
- **Rationale:** The spec explicitly marks "Automated testing of the dev-env script itself" as out of scope, and this is infrastructure code. However, the CA cert loading in the Go BFF is production-adjacent code that would benefit from a table-driven test with valid/invalid cert files. This is worth revisiting when the BFF test suite is expanded.

### Post-Fix Spec Coverage

No fix loop ran (no Critical/Important findings). All 15 functional requirements verified compliant in Stage 1.

| Requirement | Implementation | Status |
|-------------|---------------|--------|
| FR-001 | scripts/dev-env.sh:575-585 | Compliant |
| FR-002 | scripts/dev-env.sh:150-194 | Compliant |
| FR-003 | scripts/dev-env.sh:105-143 | Compliant |
| FR-004 | scripts/dev-env.sh:260-407 | Compliant |
| FR-005 | scripts/dev-env.sh:196-258 | Compliant |
| FR-006 | scripts/dev-env.sh:409-450 | Compliant |
| FR-007 | scripts/dev-env.sh:452-462 | Compliant |
| FR-008 | scripts/dev-env.sh:464-487 | Compliant |
| FR-009 | scripts/dev-env.sh:489-512 | Compliant |
| FR-010 | scripts/dev-env.sh:514-539 | Compliant |
| FR-011 | scripts/dev-env.sh:542-558 | Compliant |
| FR-012 | backend/cmd/server/main.go:32, client.go:53-96 | Compliant |
| FR-013 | .gitignore:15-16 | Compliant |
| FR-014 | scripts/dev-env.sh:28-103 | Compliant |
| FR-015 | Makefile:35-37 | Compliant |

All spec requirements verified. No requirements dropped.

### Test Suite Results

No test command executed (no fix loop triggered). Test command detected: `make test` (timeout: 300s).

### External Tool Details

**CodeRabbit:** Completed. Produced 11 findings, all against files under `brainstorm/` and `specs/` directories which are excluded from implementation review scope. 0 actionable findings against implementation code.

**Codex:** Failed with error: "You have no credits remaining." Zero findings recorded.

**Copilot:** CLI not installed. Skipped.
