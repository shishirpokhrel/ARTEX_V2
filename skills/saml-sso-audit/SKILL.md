---
name: saml-sso-audit
description: "Audit SAML 2.0 SSO implementations: XML signature verification, assertion scoping, and IdP trust."
license: MIT
compatibility: ARTEX agents
---

# SAML 2.0 & Enterprise SSO Audit

Review Service Provider (SP) and Identity Provider (IdP) SAML 2.0 integrations for cryptographic validation, XML parser safety, replay protection, and tenant isolation.

## Core Review Areas

- **XML & Signature Validation**:
  - Require valid XML Digital Signatures on the Assertion (and ideally the full Response), verified strictly against pinned IdP metadata certificates—never trust embedded certificates from the assertion.
  - Defend against XML Signature Wrapping (XSW): extract user attributes strictly from the *exact DOM subtree* covered by the verified signature reference.
  - Disable DTDs and external entities in the underlying XML parser (XXE defense).
  - Verify XML comment handling so canonicalization does not split or alter `NameID` / email identifiers.
- **Assertion Conditions & Replay Defense**:
  - Validate `Recipient` (matches SP ACS URL), `AudienceRestriction` (matches SP EntityID), `NotBefore`, and `NotOnOrAfter` with tight clock-skew tolerance.
  - Track processed Assertion `ID`s until expiry to block replay attacks.
  - Enforce `InResponseTo` validation for SP-initiated flows; assess risks if IdP-initiated SSO is enabled.
- **Multi-Tenant SSO Isolation**:
  - Ensure an IdP configured for Tenant A can only authenticate users belonging to Tenant A's verified domains/tenant boundary.
  - Validate `RelayState` to prevent open redirects after login.

## Deliverable Format

- **SAML Security Checklist**: `Control | Status | Library/Config Location | Impact | Remediation`.
