---
name: azure-security-audit
description: "Audit Azure security posture: Entra ID, RBAC, Key Vault, Storage, NSGs, and Managed Identities."
license: MIT
compatibility: ARTEX agents
---

# Azure Security Posture Audit

Assess Microsoft Azure subscriptions, Entra ID configurations, RBAC assignments, networking, Key Vault, and workloads against the CIS Azure Foundations Benchmark.

## Core Review Areas

- **Entra ID & RBAC**:
  - Enforce Conditional Access + phishing-resistant MFA, Privileged Identity Management (PIM) for JIT elevation, and minimal Global/Subscription Owner assignments.
  - Prefer **Managed Identities** over static Service Principal client secrets; audit App Registration API permissions and consent policies.
- **Secrets, Storage & Data**:
  - Key Vault configured with RBAC authorization model, purge protection + soft delete, private endpoints, and diagnostic logging.
  - Storage Accounts: disable shared-key access where feasible, disable public blob access, enforce HTTPS-only and TLS 1.2+, enable Private Link.
  - Azure SQL / Postgres: private endpoints, Entra ID authentication, Defender for Databases, and TDE enabled.
- **Networking & Compute**:
  - Review NSGs and Azure Firewall rules (eliminate internet-exposed RDP/SSH; use Azure Bastion), DDoS Protection, and Application Gateway WAF.
- **Monitoring & Governance**:
  - Activity Logs exported to Log Analytics/immutable storage, Azure Policy guardrails enforced, and Microsoft Defender for Cloud posture tracked.

## Deliverable Format

- **Azure Posture Matrix**: `Subscription/Resource | Control Area | Finding | Severity | Bicep/Terraform Fix`.
