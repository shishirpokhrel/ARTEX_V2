---
name: oauth-oidc-audit
description: "Audit OAuth 2.0 and OIDC flows: PKCE, state/nonce, redirect URI matching, and scope checks."
license: MIT
compatibility: ARTEX agents
---

# OAuth 2.0 & OIDC Security Audit

Review OAuth 2.0 authorization servers, OIDC relying parties (clients), and resource servers against RFC 9700 (OAuth 2.0 Security Best Current Practice).

## Core Review Areas

- **Grant Type Hygiene**:
  - Use Authorization Code Flow with **PKCE (`S256`)** for all public and confidential clients.
  - Flag deprecated Implicit (`response_type=token`) and Resource Owner Password Credentials (ROPC) flows.
- **`redirect_uri` Validation**:
  - Require exact byte-for-byte string matching against registered URIs (no wildcards, open path prefixes, regex flaws, or unvalidated query/subdomain matching).
  - Guard against open redirects on trusted client domains that could leak authorization codes via `Referer` or redirect chaining.
- **CSRF & Replay Defenses**:
  - Verify high-entropy, session-bound `state` parameter on OAuth flows and `nonce` verification in OIDC ID tokens.
  - Confirm authorization codes are single-use, short-lived (< 60s), and bound to `client_id`, `redirect_uri`, and PKCE `code_verifier`.
- **OIDC Identity Linking & Scopes**:
  - Verify ID token signature, `iss`, `aud`, `exp`, and `azp`.
  - Never auto-link accounts solely by unverified `email` claim (`email_verified: true` required, plus explicit confirmation for existing password accounts).
  - Enforce least-privilege scopes on resource servers and validate token audience (`aud`) per API.

## Deliverable Format

- **OAuth/OIDC Flow Audit Table**: `Flow Component | RFC 9700 Control | Observed State | Risk | Remediation`.
