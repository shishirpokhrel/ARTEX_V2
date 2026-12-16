---
name: privacy-pii-audit
description: "Audit PII data flows, minimization, retention, masking, consent, and GDPR/CCPA privacy controls."
license: MIT
compatibility: ARTEX agents
---

# Privacy & PII Data Protection Audit

Evaluate how personal, financial, and regulated data is collected, classified, stored, shared with third parties, masked, retained, and deleted across systems.

## Core Review Areas

- **Data Classification & Inventory**:
  - Map where PII/SPII (names, emails, phones, government IDs, payment data, location, health data, IP/device identifiers) enters, is persisted (DB, caches, search indexes, data lakes, backups), and leaves (analytics, email/SMS, support tools, AI APIs).
- **Minimization & Access Control**:
  - Flag collection or API return of unnecessary PII fields; enforce field-level projection and strict role/purpose-based access controls for internal admin/support views with audit logging on every PII read.
- **Masking, Encryption & Non-Prod Hygiene**:
  - Verify production PII is never copied unmasked into dev/staging environments or test fixtures.
  - Verify PII is redacted from application logs, analytics events, URLs, error trackers (Sentry), and LLM prompts.
- **Retention, Consent & Subject Rights**:
  - Confirm explicit TTL/retention schedules and automated deletion/anonymization jobs.
  - Verify workflows for Data Subject Access Requests (export), rectification, and erasure (including downstream caches, search indexes, and third-party processors).

## Deliverable Format

- **PII Data-Flow Register**: `Data Element | Classification | Stores/Processors | Protection | Retention | Gaps & Fix`.
