---
name: csrf-cors-audit
description: "Audit CSRF defenses, SameSite cookie attributes, CORS origin policies, and cross-origin trust."
license: MIT
compatibility: ARTEX agents
---

# CSRF & CORS Security Audit

Assess cross-origin request controls to prevent unauthorized cross-site state changes (CSRF) and cross-origin data exposure (CORS misconfigurations).

## Core Review Areas

- **CSRF Protection**:
  - Verify all state-changing endpoints (`POST`, `PUT`, `PATCH`, `DELETE`) use anti-CSRF tokens (synchronizer or double-submit bound to session), `SameSite=Lax`/`Strict` cookies, or non-ambient auth headers (`Authorization: Bearer` not backed by cookies).
  - Check that `GET`/`HEAD` endpoints never mutate server state.
  - Validate `Origin`/`Referer` enforcement on sensitive flows and check for `text/plain` or `application/x-www-form-urlencoded` content-type acceptance on JSON endpoints.
- **CORS Configuration**:
  - Flag reflecting arbitrary `Origin` headers with `Access-Control-Allow-Credentials: true`.
  - Flag `Access-Control-Allow-Origin: null` or weak regex origin matching (missing anchors `^...$`, unescaped dots, prefix/suffix bypasses like `trusted.com.attacker.tld`).
  - Confirm `Vary: Origin` is set whenever `Access-Control-Allow-Origin` varies dynamically (prevents cache poisoning).
  - Verify `Access-Control-Allow-Methods` and `Access-Control-Allow-Headers` follow least privilege.

## Audit Workflow

1. Inspect gateway, reverse proxy, and application CORS middleware configuration across all routes (including WebSocket/callback paths).
2. Identify every cookie-authenticated state-changing endpoint and verify its CSRF defense layer.
3. Check cross-origin `postMessage` handlers for exact `event.origin` verification.

## Deliverable Format

- **CORS Policy Matrix**: `Route Pattern | Allowed Origins | Credentials | Vary Header | Verdict`.
- **CSRF Coverage Table**: `Endpoint | Auth Mechanism | CSRF Control | Gap & Remediation`.
