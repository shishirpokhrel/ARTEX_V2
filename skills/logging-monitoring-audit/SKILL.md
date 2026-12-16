---
name: logging-monitoring-audit
description: "Audit security logging, audit trails, log injection/PII scrubbing, SIEM detections, and alert hygiene."
license: MIT
compatibility: ARTEX agents
---

# Security Logging & Monitoring Audit

Assess whether security-relevant events are logged accurately, protected from tampering and sensitive data leakage, and wired to actionable detection alerts.

## Core Review Areas

- **Security Event Coverage**:
  - Verify structured audit logs record: auth successes/failures, MFA changes, password/key resets, privilege/role changes, access-control denials (`403`), sensitive data exports, admin actions, webhook/config updates, and payment/high-value transactions.
  - Each event should include UTC timestamp, actor ID, tenant ID, source IP (trusted), correlation/trace ID, action, target resource, and outcome.
- **Log Safety & Sanitization**:
  - Confirm secrets (`Authorization`, cookies, API keys, passwords, reset tokens) and raw PII are scrubbed before logging.
  - Prevent log injection / forging by using structured JSON logging (properly escaping newlines and control characters in untrusted inputs).
- **Integrity, Storage & Retention**:
  - Ship logs off-host promptly to centralized, append-only/tamper-evident storage with separate IAM permissions (app runtime can write, never delete/modify).
  - Verify retention meets compliance and forensic investigation windows (e.g., 90–365 days).
- **Detection & Alerting**:
  - Confirm high-signal alerts exist for credential stuffing, impossible/anomalous admin access, IAM/policy changes, bulk data exfiltration, and sudden 401/403/5xx spikes—with runbooks and owners.

## Deliverable Format

- **Telemetry Coverage Matrix**: `Event Type | Logged? | Fields Complete? | Scrubbed? | Alerted? | Fix`.
