---
name: windows-ad-security-audit
description: "Audit Windows Server and Active Directory posture: tiering, GPO, Kerberos/NTLM, ADCS, and Sysmon."
license: MIT
compatibility: ARTEX agents
---

# Windows & Active Directory Security Posture Audit

Perform a defensive configuration and architecture review of Windows Server and Active Directory environments to reduce privilege escalation, lateral movement, and domain-takeover risk.

## Core Review Areas

- **Identity & Tiering Architecture**:
  - Verify strict Admin Tiering (Tier 0 domain controllers/PKI/IdP isolated from Tier 1 servers and Tier 2 workstations); no Domain Admin logons on lower-tier machines.
  - Audit membership of `Domain Admins`, `Enterprise Admins`, `Schema Admins`, `Account Operators`, `Backup Operators`, and `DnsAdmins`; enforce Protected Users group and gMSA for services.
- **Protocol & Authentication Hygiene**:
  - Require **SMB Signing** across domain controllers and member servers, **LDAP Signing & Channel Binding**, and disable legacy NTLMv1, LM, LLMNR, NBT-NS, and WDigest plaintext credential caching.
  - Review Kerberos delegation (eliminate Unconstrained Delegation on non-DCs; audit Constrained & Resource-Based Constrained Delegation) and KRBTGT periodic rotation.
- **ADCS & Delegation Review**:
  - Audit Active Directory Certificate Services (ADCS) templates for overly permissive enrollment rights, client-supplied SANs combined with client authentication EKUs, and certificate manager approval requirements.
  - Audit ACLs on sensitive OUs, GPOs, AdminSDHolder, and domain root objects for unexpected write/DCSync permissions.
- **Endpoint Hardening & Telemetry**:
  - Verify Credential Guard, LAPS (unique rotated local admin passwords), PowerShell Constrained Language Mode + Script Block Logging, and centralized Windows Event / Sysmon forwarding.

## Deliverable Format

- **AD Posture Findings**: `Tier/Domain Object | Control | Misconfiguration | Impact | GPO / Hardening Remediation`.
