---
name: terraform-iac-audit
description: "Audit Terraform/OpenTofu IaC: state security, module pinning, secrets, IAM, and policy-as-code."
license: MIT
compatibility: ARTEX agents
---

# Terraform & IaC Security Audit

Review Infrastructure-as-Code templates (Terraform, OpenTofu, CloudFormation, Helm) before deployment to prevent misconfigurations, state leaks, and supply-chain risks.

## Core Review Areas

- **State File Security**:
  - Confirm remote state backend with encryption at rest (KMS), TLS in transit, state locking, versioning, and strict IAM access (state files often contain DB passwords, keys, and tokens).
  - Verify `.tfstate` and `*.tfvars` containing secrets are gitignored and never committed.
- **Secrets & Variables**:
  - Flag hardcoded credentials, default secret values, and missing `sensitive = true` attributes on secret variables/outputs.
  - Prefer generating/storing secrets via managed secret stores or ephemeral resources rather than plaintext state where supported.
- **Supply Chain & Module Integrity**:
  - Pin provider versions and commit `.terraform.lock.hcl`; pin external modules to immutable commit SHAs or verified internal registries rather than floating `main` branches.
- **Resource Security Defaults**:
  - Audit IAM policies, public ingress/security groups, unencrypted storage/DBs, disabled audit logs, and permissive CORS/bucket policies across modules.
- **CI/CD Plan & Apply Separation**:
  - Verify `plan` runs read-only on PRs and `apply` runs only from protected branches with approvals and policy checks (OPA/Conftest/Checkov/Trivy).

## Deliverable Format

- **IaC Findings Table**: `File:Line | Resource | Misconfiguration | Severity | Safe HCL Diff`.
