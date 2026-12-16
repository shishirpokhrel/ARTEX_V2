---
name: ssrf-egress-audit
description: "Assess SSRF exposure, outbound URL validation, DNS rebinding risks, and cloud metadata isolation."
license: MIT
compatibility: ARTEX agents
---

# SSRF & Egress Security Audit

Audit all server-side outbound HTTP/network request paths to prevent attackers from reaching internal services, localhost ports, or cloud instance metadata endpoints.

## Core Review Areas

- **Outbound Request Inventory**: Locate webhooks, URL previews, image/PDF renderers, RSS/OAuth/OIDC discovery fetchers, file importers, and proxy endpoints.
- **Scheme & Destination Validation**:
  - Allow only `https://` (and `http://` only if strictly needed); block `file://`, `gopher://`, `dict://`, `ftp://`, etc.
  - Prefer explicit host/domain allowlists for known integrations.
- **IP & DNS Rebinding Controls**:
  - Resolve DNS once and validate the resolved IP *at connect time* (custom dialer / socket hook) rather than validating before a separate request library re-resolves DNS.
  - Block loopback (`127.0.0.0/8`, `::1`), RFC1918 private ranges, link-local (`169.254.0.0/16`, `fe80::/10`), CGNAT (`100.64.0.0/10`), multicast, and IPv4-mapped IPv6 addresses (`::ffff:127.0.0.1`).
- **Redirect & Response Handling**:
  - Disable automatic HTTP redirects or re-validate every redirect hop against the same IP/host policy.
  - Limit response size, connection timeouts, and avoid returning raw upstream error bodies to callers.
- **Infrastructure Defense in Depth**:
  - Enforce IMDSv2 (hop limit 1) on AWS / metadata protection on GCP/Azure.
  - Route untrusted outbound fetches through a dedicated egress proxy or isolated network segment with deny-internal firewall rules.

## Deliverable Format

- **SSRF Surface Table**: `Feature/Endpoint | Input Controlled | Protocol/Host Check | Redirect Policy | Egress Isolation | Risk`.
- **Hardening Blueprint**: Safe custom-dialer/allowlist pattern + network egress controls.
