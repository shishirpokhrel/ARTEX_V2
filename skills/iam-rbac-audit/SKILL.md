---
name: iam-rbac-audit
description: "Audit IAM policies, role hierarchies, least privilege, service accounts, and trust boundaries."
license: MIT
compatibility: ARTEX agents
---

# IAM & RBAC Governance Audit

Assess identity, role, group, and service-account permission structures across applications and infrastructure to eliminate over-privileged identities and unintended privilege escalation paths.

## Core Review Areas

- **Least Privilege & Wildcards**: Flag wildcard permissions (`*`, `admin`, `owner`) on human users, CI runners, and workload service accounts.
- **Separation of Duties**: Verify no single non-break-glass identity can unilaterally alter production code, approve changes, modify audit logs, and rotate signing keys.
- **Privilege Escalation Paths**: Review permissions that indirectly grant full control (e.g., `iam:PassRole`, policy editing, role assumption trust policies, service-account impersonation, admin API key issuance, or modifying CI secrets).
- **Non-Human Identities**: Inventory API keys, bots, service accounts, and OAuth apps—check ownership, narrow scoping, expiry/rotation policy, and unused/orphaned credentials.
- **Access Lifecycle**: Verify onboarding defaults (minimal access), periodic access reviews, and immediate offboarding/deprovisioning across all apps (SCIM/SSO).

## Audit Workflow

1. Enumerate identities, roles, trust policies, and effective permissions (not just directly attached policies—include inherited group/role grants).
2. Identify high-blast-radius identities and unused permissions.
3. Propose scoped replacement policies, permission boundaries, and break-glass JIT elevation workflows.

## Deliverable Format

- **Identity Risk Table**: `Principal | Current Scope | Escalation / Blast Radius | Recommended Scoped Policy`.
- **Governance Quick Wins**: Orphan cleanup, MFA enforcement, and JIT admin workflow recommendations.
