---
name: dns-email-security-audit
description: "Audit DNS hygiene, DNSSEC, CAA, dangling subdomain risks, and SPF/DKIM/DMARC email controls."
license: MIT
compatibility: ARTEX agents
---

# DNS & Email Security Audit

Assess domain configuration, DNS resilience, dangling-record hygiene, and email authentication controls to prevent domain spoofing and subdomain hijacking.

## Core Review Areas

- **Email Authentication (Anti-Spoofing)**:
  - **SPF**: Valid syntax, <= 10 DNS lookups, ends in `-all` (hard fail) or `~all` paired with strict DMARC; flag `+all` or overly broad IP ranges.
  - **DKIM**: Enabled on all legitimate outbound mail senders with >= 2048-bit RSA (or Ed25519) keys and periodic key rotation.
  - **DMARC**: Published at `_dmarc.<domain>` with `p=reject` (or `p=quarantine` during staged rollout), explicit `sp=` subdomain policy, and `rua=` aggregate reporting monitored.
  - **Parked / Non-Sending Domains**: Publish `v=spf1 -all` and `v=DMARC1; p=reject;` so unused domains cannot be spoofed.
- **Subdomain Takeover & DNS Hygiene**:
  - Audit `CNAME`, `A`, and `NS` records pointing to decommissioned cloud resources (S3, GitHub Pages, Azure, Heroku, CloudFront, Fastly, SaaS docs) and remove stale records promptly.
  - Review wildcard DNS records (`*.domain`) and verify internal/private hostnames are not exposed in public DNS zones.
- **Transport & Zone Integrity**:
  - Check **CAA** records restricting which CAs may issue certificates for the domain.
  - Verify **DNSSEC** signing where supported, registrar lock + MFA on DNS control plane, and restricted zone transfers (`AXFR` disabled publicly).

## Deliverable Format

- **DNS & Email Posture Table**: `Domain/Record | Control | Observed State | Risk | Recommended DNS Record`.
