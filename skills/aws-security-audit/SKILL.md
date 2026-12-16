---
name: aws-security-audit
description: "Audit AWS security posture: IAM, S3, VPC, KMS, IMDSv2, CloudTrail, and multi-account guardrails."
license: MIT
compatibility: ARTEX agents
---

# AWS Security Posture Audit

Review AWS accounts, IAM policies, networking, storage, compute, and logging against the CIS AWS Foundations Benchmark and AWS Well-Architected Security Pillar.

## Core Review Areas

- **Account & IAM**:
  - Root account locked (hardware MFA, zero access keys); human access via IAM Identity Center (SSO) + MFA rather than long-lived IAM users.
  - Least-privilege IAM roles, explicit trust policies (`aws:SourceAccount`/`aws:SourceArn` to prevent confused deputy), permission boundaries, and SCP guardrails across AWS Organizations.
  - Flag dangerous privilege paths (`iam:PassRole`, `sts:AssumeRole` wildcards, `iam:Put*Policy`, overly broad Lambda/EC2/ECS roles).
- **Storage & Data Protection**:
  - S3 Block Public Access enabled at account and bucket level, bucket policies enforcing TLS (`aws:SecureTransport`), SSE-KMS encryption, versioning/Object Lock on critical buckets.
  - RDS/EBS/EFS/Secrets Manager encrypted with KMS CMKs, DBs strictly in private subnets (`PubliclyAccessible=false`), IAM DB auth where practical.
- **Compute & Networking**:
  - EC2 **IMDSv2 enforced** (`HttpTokens=required`, hop limit 1), SSM Session Manager instead of open SSH/RDP (`0.0.0.0/0` on ports 22/3389).
  - VPC Flow Logs, private endpoints (PrivateLink) for AWS APIs, strict Security Group egress, and WAF on public ALBs/CloudFront.
- **Detection & Auditability**:
  - Multi-region CloudTrail (with log file validation & S3 immutability in a dedicated log-archive account), GuardDuty, Security Hub, and Config enabled.

## Deliverable Format

- **AWS Posture Table**: `Service | Resource/Account | Finding | CIS/Security Risk | IaC Remediation`.
