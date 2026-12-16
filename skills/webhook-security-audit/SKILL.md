---
name: webhook-security-audit
description: "Audit inbound and outbound webhooks: HMAC signing, replay defense, SSRF controls, and retries."
license: MIT
compatibility: ARTEX agents
---

# Webhook Security Audit

Assess both **inbound webhook consumers** and **outbound webhook dispatchers** for cryptographic authenticity, replay protection, SSRF prevention, and operational safety.

## Inbound Webhook Review (Receiving Events)

- **Signature Verification**: Verify every inbound request authenticates the *raw request body* with HMAC-SHA256 (or asymmetric signature) using constant-time comparison before parsing or acting on the payload.
- **Replay Protection**: Require a signed timestamp header with a tight tolerance window (e.g., <= 5 minutes) and deduplicate event IDs (idempotency store) to prevent replay/double-processing.
- **Secret Rotation**: Support verifying against multiple active signing secrets during rotation windows.
- **Input & Error Safety**: Validate payload schema strictly, bound body size, process asynchronously via queue, and return minimal `2xx`/`4xx` responses without leaking internal state.

## Outbound Webhook Review (Sending Events)

- **SSRF & Egress Protection**: Require `https://` destinations, validate resolved IPs at connect time (block loopback, RFC1918, link-local/metadata), block or re-validate redirects, and route deliveries through an isolated egress proxy.
- **Authenticity & Confidentiality**: Sign outbound payloads with per-endpoint high-entropy secrets + timestamp; avoid placing sensitive PII/secrets in webhook payloads unless explicitly required (prefer sending event IDs for authenticated fetch-back).
- **Resilience**: Enforce short connect/read timeouts, bounded retry backoff with jitter, circuit breaking on failing endpoints, and delivery audit logs.

## Deliverable Format

- **Webhook Security Checklist**: `Direction (Inbound/Outbound) | Control | Current State | Risk | Fix`.
