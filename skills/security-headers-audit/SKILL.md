---
name: security-headers-audit
description: "Audit HTTP security headers: HSTS, CSP, framing, MIME sniffing, referrer, and cross-origin isolation."
license: MIT
compatibility: ARTEX agents
---

# HTTP Security Headers Audit

Evaluate response headers across web apps, APIs, static assets, error responses, and reverse proxies to maximize browser-enforced defense in depth.

## Core Headers Checklist

- **`Strict-Transport-Security` (HSTS)**: `max-age=31536000; includeSubDomains` (add `preload` only after verifying all subdomains support HTTPS).
- **`Content-Security-Policy` (CSP)**: Restrict `default-src`, `script-src` (nonces/hashes, no `unsafe-inline`/`unsafe-eval`), `object-src 'none'`, `base-uri 'self'`, and `frame-ancestors 'none'` (or explicit allowlist).
- **`X-Content-Type-Options`**: `nosniff` on all responses (especially APIs and user-uploaded content).
- **`X-Frame-Options`**: `DENY` or `SAMEORIGIN` (legacy complement to CSP `frame-ancestors`).
- **`Referrer-Policy`**: `strict-origin-when-cross-origin` or `no-referrer` to prevent leaking sensitive URL tokens/IDs to third parties.
- **`Permissions-Policy`**: Disable unneeded browser APIs (`camera=(), microphone=(), geolocation=(), payment=()`).
- **Cross-Origin Isolation (where applicable)**: `Cross-Origin-Opener-Policy: same-origin`, `Cross-Origin-Resource-Policy: same-origin` (or `same-site`).
- **Cache Control for Sensitive Data**: `Cache-Control: no-store` on authenticated API responses and pages containing PII/tokens.
- **Information Minimization**: Remove verbose `Server`, `X-Powered-By`, and framework version headers.

## Audit Workflow

1. Check headers on HTML pages, JSON API responses, static assets, redirects (`301`/`302`), and error pages (`404`/`500`)—proxies often drop headers on error responses.
2. Verify no duplicate or conflicting headers exist between CDN, load balancer, and app server.

## Deliverable Format

- **Header Compliance Matrix**: `Header | Current Value | Expected Value | Status | Fix Location (CDN/Proxy/App)`.
