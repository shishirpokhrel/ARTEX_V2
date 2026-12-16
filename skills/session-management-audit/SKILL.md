---
name: session-management-audit
description: "Audit session lifecycle, cookie security flags, token entropy, fixation defense, and revocation."
license: MIT
compatibility: ARTEX agents
---

# Session Management Audit

Evaluate how authenticated sessions are issued, transported, rotated, validated, and invalidated across web and API surfaces.

## Core Review Areas

- **Session Identifier Generation**: Minimum 128 bits of CSPRNG entropy (`crypto/rand`, `secrets`), opaque random value (no predictable sequences or unencrypted user metadata).
- **Cookie Security Attributes**:
  - `HttpOnly` (prevents script access), `Secure` (HTTPS only), `SameSite=Lax` or `Strict`.
  - Strict `Domain` (prefer host-only cookies without `Domain` attribute) and `Path=/`; consider `__Host-` cookie prefix.
- **Lifecycle & Rotation**:
  - Regenerate session ID on login, MFA elevation, and privilege change to prevent session fixation.
  - Enforce both idle timeout and absolute maximum lifetime aligned to application sensitivity.
- **Revocation & Logout**:
  - Server-side session invalidation on logout (not merely clearing the browser cookie).
  - Invalidate all active sessions on password reset, MFA reset, account suspension, or privilege downgrade.
- **Transport Hygiene**:
  - Never transmit session IDs in URL query strings, referrers, or application logs.

## Audit Workflow

1. Trace session issuance, middleware validation, renewal, and logout handlers.
2. Inspect `Set-Cookie` headers across login, refresh, and SSO callback endpoints.
3. Verify concurrent session limits and session revocation propagation across distributed stores (Redis/DB).

## Deliverable Format

- **Session Controls Table**: `Property | Expected Standard | Observed Behavior | Status | Fix`.
