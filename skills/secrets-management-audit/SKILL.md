---
name: secrets-management-audit
description: "Audit secret storage, rotation, environment hygiene, git history exposure, and log redaction."
license: MIT
compatibility: ARTEX agents
---

# Secrets Management Audit

Review how API keys, database passwords, signing keys, certificates, and tokens are provisioned, stored, accessed, rotated, and kept out of code, images, and telemetry.

## Core Review Areas

- **Source & Artifact Hygiene**:
  - Check repositories, `.env` files, config templates, Dockerfiles/layers, frontend JS bundles, mobile binaries, and CI logs for hardcoded credentials or private keys.
  - Verify pre-commit and CI secret scanning with clear revocation playbooks when leaks occur.
- **Storage & Access**:
  - Prefer dedicated secret managers (Vault, AWS Secrets Manager, GCP Secret Manager, KMS) and short-lived workload identity (OIDC) over static long-lived secrets in environment variables or config files.
  - Check encryption at rest, KMS access policies, and audit logging on every secret read.
- **Lifecycle & Rotation**:
  - Verify every secret has an owner, scope, expiry, and tested zero-downtime rotation mechanism (dual-key / overlap window).
  - Enforce strict environment separation: dev/staging must never share credentials or signing keys with production.
- **Runtime Redaction**:
  - Confirm structured loggers, error reporters, HTTP proxy recordings, and crash dumps redact `Authorization`, `Cookie`, `Set-Cookie`, API keys, and sensitive body fields.

## Deliverable Format

- **Secret Hygiene Matrix**: `Secret Class | Storage Mechanism | Rotation | Env Isolation | Leak Risk | Remediation`.
- **Remediation Steps**: Immediate rotation order (if exposure found) + structural migration to managed secrets.
