---
name: jwt-security-audit
description: "Audit JWT signing, algorithm pinning, JWKS key rotation, claim validation, and token storage."
license: MIT
compatibility: ARTEX agents
---

# JWT Security Audit

Assess JSON Web Token (JWS/JWE) issuance, verification, key lifecycle, revocation strategy, and client storage across services and gateways.

## Core Review Areas

- **Algorithm & Key Verification**:
  - Explicitly pin allowed signing algorithm(s) in verifier configuration (e.g., `RS256` or `EdDSA`); reject `alg: none` and prevent asymmetric-to-symmetric confusion (never pass an RSA public key as an HMAC secret).
  - Never blindly fetch `jku`/`x5u` URLs or trust embedded `jwk` headers; validate `kid` strictly against a known server-side key allowlist (no SQL/path lookup injection via `kid`).
  - For HMAC (`HS256`), verify secret has >= 256 bits of high-entropy randomness, stored in a secret manager.
- **Claim Validation**:
  - Always verify `exp` (short access token TTL: 5–15 min), `nbf`, `iss`, and `aud` (prevents cross-service token replay).
  - Avoid storing sensitive secrets or large PII payloads in unencrypted JWTs (JWS is base64url-encoded, not encrypted).
- **Refresh Tokens & Revocation**:
  - Use opaque or tracked refresh tokens with rotation + reuse detection; store hashes server-side.
  - Verify revocation path for compromised tokens, logouts, and role downgrades (short TTL + denylist / token version counter).
- **Client Storage**:
  - Prefer `HttpOnly`, `Secure`, `SameSite` cookies over `localStorage` for browser apps to limit XSS token theft.

## Deliverable Format

- **JWT Verification Checklist**: `Check | Status | Location | Risk | Recommended Config/Code Fix`.
- **Key Rotation & Revocation Assessment**: Gaps in JWKS rollover or emergency key revocation.
