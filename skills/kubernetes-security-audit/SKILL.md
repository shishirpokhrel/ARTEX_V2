---
name: kubernetes-security-audit
description: "Audit Kubernetes security: RBAC, Pod Security Standards, NetworkPolicies, secrets, and admission."
license: MIT
compatibility: ARTEX agents
---

# Kubernetes Security Audit

Review Kubernetes cluster configuration, workloads, RBAC, networking, secrets, and supply-chain admission controls against CIS Kubernetes and NSA/CISA hardening guidelines.

## Core Review Areas

- **Workload & Pod Security**:
  - Enforce Pod Security Standards (`restricted` profile where possible): `runAsNonRoot: true`, `allowPrivilegeEscalation: false`, `readOnlyRootFilesystem: true`, `capabilities.drop: ["ALL"]`, `seccompProfile: RuntimeDefault`.
  - Flag `privileged: true`, `hostPID`, `hostIPC`, `hostNetwork`, dangerous `hostPath` mounts (especially Docker/containerd sockets), and missing CPU/memory limits.
- **RBAC & Service Accounts**:
  - Audit ClusterRoleBindings for `cluster-admin`, wildcard `*` verbs/resources, `secrets` read access, `pods/exec`, `pods/attach`, `impersonate`, and `create pods` in privileged namespaces.
  - Set `automountServiceAccountToken: false` on pods that do not call the Kubernetes API; never use the `default` ServiceAccount for application workloads.
- **Network Segmentation**:
  - Verify default-deny ingress and egress `NetworkPolicy` per namespace, explicit allowlists between tiers, private API server endpoint, and mTLS service mesh where warranted.
- **Secrets, etcd & Admission**:
  - Encrypt etcd secrets at rest with KMS, prefer External Secrets Operator / CSI secret store over plaintext manifests in git, and enforce Kyverno/OPA Gatekeeper policies + image signature verification.

## Deliverable Format

- **K8s Audit Findings**: `Namespace/Resource | Category | Misconfiguration | Risk | Hardened YAML Patch`.
