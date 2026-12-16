---
name: disaster-recovery-bcp
description: "Architect disaster recovery and business continuity: RPO/RTO, backups, failover tiers, and DR drills."
license: MIT
compatibility: ARTEX agents
---

# Disaster Recovery & Business Continuity Architecture

Design verifiable backup, failover, and business-continuity architectures that protect against region outages, data corruption, accidental deletion, and ransomware.

## Core Design Areas

- **Business Impact & Tiering (RPO / RTO)**:
  - Classify workloads by business criticality and define realistic **RPO** (max tolerable data loss) and **RTO** (max tolerable downtime) per tier—and align architecture cost to those targets:
    - Backup & Restore (hours)
    - Pilot Light (tens of minutes)
    - Warm Standby (minutes)
    - Multi-Region Active-Active (seconds, highest complexity/cost)
- **Immutable Backup Architecture (3-2-1-1-0)**:
  - Maintain automated encrypted backups + Point-in-Time Recovery (PITR) WAL/binlog archiving, cross-region replication, **immutable/air-gapped backup vaults** (Object Lock / separate isolated AWS/GCP backup account so compromised prod IAM cannot wipe backups), and zero unverified backups.
- **Failover & Dependency Readiness**:
  - Check hidden single-region dependencies: DNS TTLs & health-checked routing, TLS certificates, KMS keys (multi-region or replicated), secret stores, container registries, CI/CD runners, and third-party webhook IP allowlists.
  - Guard against split-brain writes during failover and plan clean **failback** data reconciliation.
- **Game Days & Verification**:
  - Schedule automated periodic restore tests (verify checksums/row counts/app boot, not just "backup job succeeded") and quarterly failover tabletop/game-day drills measuring actual observed RTO/RPO.

## Deliverable Format

1. **Tiered RPO/RTO Matrix** — `System | Tier | Target RPO/RTO | DR Strategy | Current Gap`.
2. **Backup & Ransomware-Isolation Checklist** — Immutability, cross-account separation, and encryption key availability.
3. **Failover & Failback Runbook** — Trigger criteria, decision authority, ordered execution steps, and verification checks.
