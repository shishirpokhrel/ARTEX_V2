---
name: kubernetes-workload-security
description: Review live Kubernetes workload isolation and namespace controls from configuration evidence.
---

# Kubernetes Workload Security

## When to use

Use for approved Kubernetes workloads when checking whether container and namespace configuration matches the intended isolation boundary.

## Low-impact workflow

1. Read the live Pod and controller specifications, namespace labels, admission configuration, and relevant NetworkPolicies for the scoped workload.
2. Inspect privileged mode, host namespaces, hostPath mounts, Linux capabilities, run-as identity, seccomp, read-only root filesystem, and service-account token mounting.
3. Compare the live settings with the organization's Pod Security Standard and workload requirements. Trace whether NetworkPolicies actually select the Pods and cover ingress and egress as intended.
4. Record the namespace, workload and container names, exact fields, policy selectors, and deployment version. Use approved manifests as a control for expected behavior.

## Confirmation and false positives

Confirm a gap only when the live workload or namespace has a setting that violates the intended isolation policy. A manifest in a repository may differ from the running Pod; a NetworkPolicy object may select no workload or lack an enforcing network plugin. Do not infer compromise from a permissive setting alone.

## Report and stop

Report the affected workload, policy boundary, evidence, and least disruptive configuration change. Stop at read-only inspection. Do not create a test Pod, mount host paths, access mounted secrets, or change admission and network policies.

## References

- [Kubernetes Security Checklist](https://kubernetes.io/docs/concepts/security/security-checklist/)
- [Kubernetes Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/)
