---
name: tls-crypto-audit
description: "Audit TLS protocols, cipher suites, certificate lifecycle, key sizes, and cryptographic primitives."
license: MIT
compatibility: ARTEX agents
---

# TLS & Cryptography Security Audit

Review transport encryption, certificate management, and application-layer cryptography to eliminate weak protocols, insecure modes, and key management flaws.

## Core Review Areas

- **TLS Configuration**:
  - Allow TLS 1.2 and TLS 1.3 only; disable SSLv3, TLS 1.0, and TLS 1.1.
  - Require AEAD cipher suites with Forward Secrecy (ECDHE + AES-GCM / ChaCha20-Poly1305); disable RC4, 3DES, CBC-SHA1, export, and NULL ciphers.
  - Verify full certificate chain validity, hostname verification (`InsecureSkipVerify: false` / `verify=True` always in prod), and automated short-lived cert renewal (ACME/cert-manager).
- **Application Cryptography**:
  - **Symmetric**: AES-256-GCM or ChaCha20-Poly1305 with unique nonces per key (flag ECB mode, unauthenticated CBC without MAC, reused IVs/nonces).
  - **Asymmetric**: Ed25519 / ECDSA P-256+ / RSA >= 2048-bit (OAEP/PSS padding, never PKCS#1 v1.5 encryption).
  - **Hashing & KDF**: SHA-256/SHA-3 for integrity; Argon2id/scrypt/bcrypt for passwords; HKDF for key derivation (flag MD5/SHA1 in security contexts).
  - **Randomness & Comparisons**: CSPRNG (`crypto/rand`, `secrets`, `crypto.randomBytes`) for tokens/keys/nonces; constant-time compare (`subtle.ConstantTimeCompare`, `hmac.compare_digest`) for MACs and secrets.
- **Key Lifecycle**: Separate encryption keys by purpose/environment, enforce KMS envelope encryption, and verify rotation support.

## Deliverable Format

- **Crypto & TLS Audit Table**: `Surface/File | Primitive/Setting | Issue | Standard Recommendation | Fix`.
