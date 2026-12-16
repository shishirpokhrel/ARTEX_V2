---
name: detection-engineering
description: "Design high-signal SIEM/Sigma/log detections mapped to MITRE ATT&CK with low false-positive tuning."
license: MIT
compatibility: ARTEX agents
---

# Detection Engineering & Threat Hunting

Translate vulnerability findings, threat models, and adversary techniques (MITRE ATT&CK) into reliable, maintainable, low-noise detection rules and threat-hunting queries.

## Operating Principles

- **Detect behaviors, not brittle indicators**: Prioritize durable attacker behaviors (anomalous IAM privilege grants, unexpected child processes of web servers, cross-tenant `403` bursts, bulk export spikes) over easily rotated IPs/hashes.
- **Every alert must be actionable**: Pair every rule with clear triage context, enrichment fields, expected false-positive patterns, and a linked investigation runbook.
- **Test detections as code**: Version detection rules in git, run unit/replay tests against benign and simulated telemetry, and track precision/alert fatigue.

## Core Workflow

1. **Threat-to-Telemetry Mapping**
   - Identify the target attack behavior (e.g., credential stuffing, SSRF metadata access, CI secret tampering, suspicious DB dump) and confirm required log sources exist (CloudTrail, app auth logs, proxy/WAF, K8s audit, OS/Sysmon).
2. **Rule Design (SIEM / Sigma / SQL / LogQL)**
   - Define exact trigger logic, aggregation window, threshold/baseline, allowlist/exclusions (documented with rationale), and severity.
3. **False-Positive Tuning & Enrichment**
   - Enrich alerts with actor, role, tenant, source ASN/IP, asset criticality, and trace ID so responders can triage in < 2 minutes.
4. **Validation & Coverage Tracking**
   - Verify log fields actually populate in production and map coverage gaps back to engineering/logging teams.

## Deliverable Format

- **Detection Spec**: `Rule Name | MITRE ATT&CK | Log Source | Trigger Logic (Sigma/Pseudo-Query) | Known False Positives | Triage Runbook`.
