---
name: owasp-top10-audit
description: "OWASP Top 10 web application security baseline review, risk mapping, and prioritized remediation."
license: MIT
compatibility: ARTEX agents
---

# OWASP Top 10 Security Audit

Perform a structured baseline security assessment aligned with the OWASP Top 10 and OWASP ASVS. Map application surfaces to core web risk categories and deliver concrete, verifiable remediations.

## Assessment Coverage

1. **A01 Broken Access Control**: Verify deny-by-default authorization, object/function-level checks, tenant isolation, and strict CORS.
2. **A02 Cryptographic Failures**: Verify TLS enforcement, strong password hashing (Argon2id/bcrypt), authenticated encryption, and secret hygiene.
3. **A03 Injection**: Review all database, template, OS, LDAP, and expression boundaries for strict parameterization and safe APIs.
4. **A04 Insecure Design**: Check threat models, business invariants, rate limits, and trust boundaries across critical workflows.
5. **A05 Security Misconfiguration**: Inspect default credentials, verbose error pages, debug/actuator endpoints, unnecessary features, and security headers.
6. **A06 Vulnerable & Outdated Components**: Audit direct/transitive dependencies, lockfiles, EOL runtimes, and patching cadence.
7. **A07 Identification & Authentication Failures**: Review MFA, credential stuffing controls, password policies, and session/token lifecycle.
8. **A08 Software & Data Integrity Failures**: Inspect CI/CD integrity, artifact signing, SRI for external scripts, and safe deserialization.
9. **A09 Security Logging & Monitoring Failures**: Verify audit logging for auth/admin/sensitive actions, log integrity, and alerting coverage.
10. **A10 Server-Side Request Forgery (SSRF)**: Review outbound URL fetches for allowlisting, DNS/IP validation, and metadata isolation.

## Audit Workflow

1. Inventory entry points, user roles, sensitive data stores, and third-party integrations.
2. Walk each OWASP category against architecture, configuration, and source code—mark each as `Pass`, `Gap`, `Needs Verification`, or `N/A`.
3. Prioritize gaps by real exploitability and business impact rather than checklist order.
4. Deliver exact configuration/code fixes and verification checks for every gap.

## Deliverable Format

- **OWASP Coverage Matrix**: `Category | Status | Affected Components | Risk | Remediation Priority`.
- **Detailed Gaps**: Root cause, affected surface, defensive fix, and regression test criteria.
