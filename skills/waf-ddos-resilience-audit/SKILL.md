---
name: waf-ddos-resilience-audit
description: "Audit edge perimeter defense: WAF tuning, L3/L4/L7 DDoS mitigation, origin hiding, and bot controls."
license: MIT
compatibility: ARTEX agents
---

# WAF, Edge & DDoS Resilience Audit

Evaluate internet-facing CDN, WAF, DNS, and load-balancer defenses to ensure origin servers cannot be bypassed directly and volumetric or application-layer floods degrade gracefully.

## Core Review Areas

- **Origin Isolation (Prevent Direct-to-Origin Bypass)**:
  - Verify origin load balancers/servers reject traffic not originating from the CDN/WAF (strict CIDR allowlist + authenticated origin pull mTLS or rotated shared secret header).
  - Check DNS history, SSL cert SANs, mail records (`MX`/`SPF`), and webhooks/subdomains to ensure origin IPs are not leaked publicly.
- **WAF Policy & Tuning**:
  - Verify managed OWASP rule sets run in blocking mode after staged log-only tuning; review custom exclusions so exceptions are narrowly scoped by path/parameter rather than globally disabled.
  - Check body inspection size limits (large payloads truncating WAF inspection) and content-type coverage (JSON, GraphQL, multipart, XML).
- **L3/L4/L7 DDoS & Bot Protection**:
  - Confirm anycast DNS + edge L3/L4 scrubbing, L7 adaptive rate limiting on expensive routes (login, search, checkout, SSR), and bot/challenge rules with minimal legitimate-user friction.
  - Ensure static/cacheable assets have strong CDN cache-hit ratios so traffic spikes stay at the edge (avoid cache-busting query strings bypassing CDN cache).
- **Failover & Emergency Playbooks**:
  - Verify "Under Attack" emergency rule profiles, geo/ASN throttle readiness, and synthetic monitoring from outside the network.

## Deliverable Format

- **Perimeter Defense Matrix**: `Layer (DNS/CDN/WAF/Origin) | Control | Current State | Bypass/Gap | Hardening Action`.
