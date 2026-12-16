---
name: osint-exposure-review
description: "Defensive external exposure review: public metadata, cert transparency, leaked docs, and repo hygiene."
license: MIT
compatibility: ARTEX agents
---

# Defensive External Exposure & OSINT Review

Assess what an organization unintentionally exposes publicly—across DNS, certificate transparency logs, public repositories, error responses, client bundles, and public documentation—so teams can close information leaks proactively.

## Core Review Areas

- **Certificate Transparency & Domain Footprint**:
  - Review newly issued or forgotten subdomains visible in CT logs, dev/staging hostnames leaked via SANs, and expired/unmonitored assets.
- **Public Code & Artifact Hygiene**:
  - Check public repositories, gists, container registries, package registries, and CI logs for accidentally committed API keys, internal hostnames, architecture diagrams, or `.env` files.
- **Web & Client Bundle Leakage**:
  - Inspect frontend JS source maps (`.map`), environment configs, commented internal URLs, debug endpoints, `robots.txt` / `sitemap.xml` sensitive paths, and overly verbose error/version headers.
- **Public Cloud & SaaS Misexposure**:
  - Check intentionally vs. unintentionally public storage buckets, documentation portals, issue trackers, status pages, and calendar/metadata leaks in published PDFs/Office docs.

## Operating Boundaries

- Rely strictly on passive, publicly accessible, or organization-provided data within authorized scope.
- Never access private accounts, bypass authentication, or retain personal data of employees/customers beyond minimal redacted remediation pointers.

## Deliverable Format

- **Exposure Register**: `Source | Exposed Artifact | Sensitivity | Impact | Takedown / Prevention Action`.
