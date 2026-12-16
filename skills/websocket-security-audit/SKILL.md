---
name: websocket-security-audit
description: "Audit WebSocket security: origin validation, handshake auth, per-message authz, and frame limits."
license: MIT
compatibility: ARTEX agents
---

# WebSocket Security Audit

Evaluate WebSocket (`wss://`) endpoints for Cross-Site WebSocket Hijacking (CSWSH), authorization drift over long-lived connections, message injection, and resource exhaustion.

## Core Review Areas

- **Transport & Handshake**:
  - Require `wss://` (TLS) exclusively; never expose authenticated sockets over plaintext `ws://`.
  - Strictly validate the HTTP `Origin` header during the upgrade handshake against an exact origin allowlist (critical when cookie authentication is used, to prevent CSWSH).
  - Avoid passing long-lived bearer tokens in query strings (`?token=...` leaks into proxy/server logs); prefer short-lived one-time upgrade tickets or secure cookies + Origin validation.
- **Long-Lived Connection Authorization**:
  - Enforce per-channel/room subscription authorization and per-message permission checks—never assume initial handshake auth authorizes every subsequent topic or action.
  - Handle session revocation, role downgrade, and token expiry on already-open sockets (periodic re-validation or active server-side disconnect on revocation events).
- **Input, Output & Resource Bounds**:
  - Validate every incoming message schema/type and apply the same injection/XSS defenses as HTTP APIs when messages are persisted or broadcast to other clients.
  - Enforce max message/frame size, per-connection message rate limits, max concurrent connections per user/IP, and idle heartbeat timeouts.

## Deliverable Format

- **WebSocket Controls Table**: `Endpoint | Origin Check | Auth Method | Per-Message AuthZ | Limits | Gaps & Fix`.
