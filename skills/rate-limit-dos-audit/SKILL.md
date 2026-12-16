---
name: rate-limit-dos-audit
description: "Audit rate limiting, quota controls, algorithmic complexity (ReDoS), and resource exhaustion limits."
license: MIT
compatibility: ARTEX agents
---

# Rate Limiting & Resource Exhaustion Audit

Assess application and infrastructure resilience against automated abuse, cost exhaustion, and application-layer Denial of Service.

## Core Review Areas

- **Rate-Limiting Coverage**:
  - Verify strict limits on authentication (login, MFA/OTP, password reset), registration, SMS/email/LLM-triggering endpoints, search/export endpoints, and expensive compute operations.
  - Key rate limits appropriately (authenticated user/tenant ID + trusted client IP + target identifier like email/phone)—never trust spoofable `X-Forwarded-For` headers.
  - Check distributed consistency (shared Redis/token bucket rather than per-pod in-memory counters easily diluted across replicas).
- **Request & Payload Bounds**:
  - Enforce max HTTP header size, request body size, JSON/XML nesting depth, array item count, multipart file count, and decompression expansion ratios (gzip/zip bombs).
- **Algorithmic & Parser Complexity**:
  - Audit regular expressions on untrusted input for catastrophic backtracking (ReDoS); prefer linear-time regex engines (RE2) or bounded inputs.
  - Check hash-table, sorting, PDF/image rendering, and recursive GraphQL/tree queries for CPU or memory amplification.
- **Timeouts & Concurrency Caps**:
  - Enforce server read/write/idle timeouts (Slowloris defense), DB query timeouts, upstream HTTP timeouts, and bounded worker/connection pools.

## Deliverable Format

- **Abuse & DoS Surface Matrix**: `Endpoint/Component | Amplification Factor | Current Limit | Bypass/Gap | Hardening Fix`.
