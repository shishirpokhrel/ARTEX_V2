---
name: auth-architecture-audit
description: "Audit authentication design, MFA, password hashing, account recovery, and brute-force controls."
license: MIT
compatibility: ARTEX agents
---

# Authentication Architecture Audit

Review identity verification, credential storage, multi-factor authentication, account recovery, and login protection controls against OWASP ASVS and NIST SP 800-63B.

## Core Review Areas

- **Password Storage & Policy**:
  - Verify adaptive, salted hashing (Argon2id preferred; scrypt/bcrypt with proper cost acceptable); flag MD5/SHA1/unsalted SHA-256.
  - Check minimum length (12+ chars), breach-list screening, no arbitrary low max-length truncation (e.g., bcrypt 72-byte trap), and constant-time comparison.
- **Brute-Force & Credential Stuffing Controls**:
  - Per-account + per-IP rate limiting/exponential backoff, MFA step-up, safe lockout design (avoid easy DoS lockout of legitimate accounts).
- **Multi-Factor Authentication (MFA)**:
  - Check phishing-resistant MFA support (WebAuthn/Passkeys) for admins and privileged workflows; verify TOTP replay protection (single-use code window), OTP brute-force limits, and short TTL.
  - Ensure MFA cannot be bypassed by calling post-login endpoints directly with a pre-MFA partial session.
- **Account Recovery & Enumeration**:
  - Single-use, cryptographically random reset tokens (128+ bits entropy), stored hashed in DB, short expiry (15–30 min), invalidated upon password change.
  - Uniform error messages and response timing across login, registration, and password reset to limit account enumeration.
  - Validate `Host` header when building reset/verification links (use configured canonical `BASE_URL`, never request `Host`).

## Deliverable Format

- **Auth Control Matrix**: `Flow (Login/MFA/Reset/Signup) | Control | Current State | Risk | Remediation`.
- **Priority Hardening**: Immediate auth fixes and regression test scenarios.
