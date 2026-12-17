---
name: kubernetes-rbac
description: Review Kubernetes role bindings and service-account permissions without exercising privileged actions.
---

# Kubernetes RBAC

## When to use

Use when an in-scope cluster grants API access to users, groups, controllers, or service accounts. Work from approved read-only cluster credentials.

## Low-impact workflow

1. Inventory namespaces, Roles, ClusterRoles, RoleBindings, ClusterRoleBindings, and service accounts relevant to the approved workload.
2. Trace each subject through bindings and aggregated roles. Note wildcard verbs/resources, secret access, pod creation, privilege escalation verbs, and cluster-wide grants.
3. Compare the effective permission set with the workload's documented need. If permitted, use a nonpersistent authorization review for a narrowly named subject and action; do not perform the privileged action itself.
4. Record the subject, binding chain, namespace, resource/verb, conditions, and observed policy version.

## Confirmation and false positives

Confirm excess access when an effective binding grants an action outside the intended role. A broad ClusterRole definition is not a finding if no in-scope subject can reach it. Admission controls or webhook policy may impose additional restrictions; report those separately rather than assuming RBAC alone predicts every outcome.

## Report and stop

Report the smallest binding change that restores least privilege and the affected workloads. Stop at policy or authorization-review evidence. Do not read secret values, create pods, impersonate unrelated identities, or modify bindings.

## Read-only evidence fields

For an approved namespace, inspect the named Role/RoleBinding and their `rules`, `subjects`, and `roleRef`; inspect any referenced ClusterRole or ClusterRoleBinding separately. With approved read-only cluster credentials, `kubectl describe rolebinding <name> -n <namespace>` and `kubectl describe clusterrolebinding <name>` show the binding chain without performing the granted action. Keep secret values out of captured output.

## References

- [Kubernetes RBAC Good Practices](https://kubernetes.io/docs/concepts/security/rbac-good-practices/)
- [Kubernetes Authorization Overview](https://kubernetes.io/docs/reference/access-authn-authz/authorization/)
