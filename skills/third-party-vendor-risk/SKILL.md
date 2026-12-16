---
name: third-party-vendor-risk
description: "Assess third-party SaaS, SDK, and API integrations: data boundaries, OAuth scopes, and vendor risk."
license: MIT
compatibility: ARTEX agents
---

# Third-Party & Vendor Security Risk Assessment

Evaluate external SaaS tools, payment/identity providers, analytics SDKs, and partner API integrations before onboarding—or during periodic reviews—to contain supply-chain and data-sharing exposure.

## Core Review Areas

- **Data Classification & Minimization**:
  - Map exact data sent to and received from the vendor (PII, payment data, credentials, source code, customer telemetry); verify only the minimum necessary fields are shared.
- **Integration Trust Boundaries**:
  - Audit OAuth/API scopes granted to the third party (least privilege, no tenant-wide admin tokens when read-only suffices), separate sandbox vs. production credentials, and webhook HMAC verification.
  - For client-side third-party scripts/SDKs: assess DOM/cookie access risk, CSP restrictions, SRI pinning, and isolation via iframes/server-side forwarding.
- **Vendor Security Posture**:
  - Review SOC 2 Type II / ISO 27001 reports (including exceptions and complementary user entity controls), pentest summaries, encryption/data-residency commitments, AI training opt-out, and sub-processor list.
- **Contractual & Operational Resilience**:
  - Verify breach notification SLA (e.g., 24–72h), DPA/GDPR compliance, data deletion upon termination, and graceful degradation/exit plan if the vendor suffers an outage or compromise.

## Deliverable Format

- **Vendor Risk Scorecard**: `Domain | Data/Access Scope | Findings | Risk Tier (Critical/High/Med/Low) | Required Conditions`.
- **Integration Guardrails**: Concrete technical restrictions (scopes, egress, secrets, kill-switch) before approval.
