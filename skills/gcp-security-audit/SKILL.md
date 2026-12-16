---
name: gcp-security-audit
description: "Audit GCP security posture: IAM, Workload Identity, VPC Service Controls, GCS, KMS, and audit logs."
license: MIT
compatibility: ARTEX agents
---

# GCP Security Posture Audit

Review Google Cloud Platform projects, folders, IAM bindings, networking, storage, and GKE/Cloud Run workloads against CIS GCP Benchmark best practices.

## Core Review Areas

- **IAM & Workload Identity**:
  - Flag basic roles (`roles/owner`, `roles/editor`), `allUsers`/`allAuthenticatedUsers` bindings, and static JSON service-account keys (enforce `iam.disableServiceAccountKeyCreation` org policy).
  - Verify Workload Identity Federation (GKE / GitHub Actions / external workloads) and narrow `roles/iam.serviceAccountTokenCreator` / `iam.serviceAccountUser` grants.
- **Networking & Perimeter**:
  - Review VPC firewall rules (no `0.0.0.0/0` on SSH/RDP/DB ports; use Identity-Aware Proxy for admin access), Private Google Access, Cloud NAT, and **VPC Service Controls** perimeters around sensitive projects.
  - Check Cloud Armor WAF policies on external load balancers and Cloud Run ingress settings (`internal` vs `all`).
- **Storage, Compute & Data**:
  - GCS Uniform Bucket-Level Access enabled, Public Access Prevention enforced, CMEK where required, and Shielded VMs + OS Login enabled on Compute Engine.
  - Cloud SQL private IP only with SSL enforced and automated backups.
- **Logging & Organization Policies**:
  - Admin Activity + Data Access audit logs enabled and routed to locked log sinks; Security Command Center findings reviewed.

## Deliverable Format

- **GCP Audit Matrix**: `Project/Resource | Domain | Finding | Risk | Terraform/gcloud Remediation`.
