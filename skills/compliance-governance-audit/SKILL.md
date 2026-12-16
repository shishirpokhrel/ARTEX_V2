---
name: compliance-governance-audit
description: "Audit compliance readiness (SOC 2, ISO 27001, PCI-DSS, HIPAA, NIST): controls, evidence, and gaps."
license: MIT
compatibility: ARTEX agents
---

# Compliance & Security Governance Audit

Map technical and organizational controls against major security frameworks (SOC 2 Trust Services Criteria, ISO 27001, PCI-DSS, HIPAA, NIST CSF) to identify compliance gaps and streamline audit evidence.

## Core Review Areas

- **Control Mapping & Scope Minimization**:
  - Define exact compliance boundary (e.g., PCI Cardholder Data Environment / HIPAA PHI zone) and isolate in-scope systems via tokenization, network segmentation, or hosted payment/vault services to minimize audit scope.
- **Core Technical Controls**:
  - Access control (SSO/MFA, least privilege, quarterly access reviews, timely offboarding).
  - Change management (PR peer review, branch protection, CI checks, separation between commit and prod deploy, documented emergency changes).
  - Vulnerability & patch management (SCA/SAST/DAST, periodic pentests, tracked SLA remediation).
  - Cryptography, logging/monitoring, incident response plan + tabletop exercises, and tested backups/DR.
- **Evidence Automation & Hygiene**:
  - Replace manual screenshot scrambles with repeatable, timestamped, automated evidence exports (IAM policies, PR approval logs, backup restore logs, vulnerability closure tickets).
- **Policy & Risk Management**:
  - Verify security policies match actual engineering practice, maintain a living Risk Register with owners and acceptance dates, and track security awareness training.

## Deliverable Format

- **Compliance Gap Matrix**: `Framework Control | Requirement | Current State | Evidence Source | Gap & Remediation Owner`.
- **Audit Readiness Roadmap**: Critical blockers before audit window vs. ongoing automation tasks.
