---
name: cloud-iam-effective-access
description: Review effective AWS IAM permissions through read-only policy and Access Analyzer evidence.
---

# AWS IAM Effective Access

## When to use

Use when an assessment includes AWS IAM users, roles, or cross-account trust. Focus on effective permissions for named, in-scope principals and AWS resources.

## Low-impact workflow

1. Identify the approved AWS account, IAM principal, role-assumption path, resource, and action set. Collect identity, resource, and trust policies, group grants, permissions boundaries, session policies, and AWS Organizations controls through read-only APIs.
2. Use IAM Access Analyzer and approved policy analysis to inspect external and privileged access. Trace conditions, explicit denies, service control policies, and session boundaries before concluding an action is allowed.
3. Compare effective access with the intended privilege model and recent changes. Review unused grants and public or cross-account trust as candidates, without assuming that a wildcard statement is reachable.
4. Capture principal/resource identifiers, policy versions, analyzer finding IDs, conditions, and time checked. Redact tokens and credentials.

## Confirmation and false positives

Confirm an excessive grant only when the effective AWS policy path permits an out-of-policy action under the relevant conditions. A policy snippet may be narrowed by an explicit deny, permissions boundary, session policy, or service control policy; an analyzer finding may reflect intended sharing. Do not authenticate as another identity or use discovered credentials.

## Report and stop

Report the minimal permission path, intended boundary, effective grant, owner, and least-privilege recommendation. Stop at policy evidence; do not create roles, keys, or resources to demonstrate impact.

## Read-only evidence fields

For an approved IAM role, capture the role's **Permissions** and **Trust relationships** views, attached and inline policy versions, permissions boundary, relevant organization policy, and Access Analyzer finding ID/status. Record the principal, action, resource, and condition that form the effective permission path; do not retain credentials or invoke the action being assessed.

## References

- [AWS IAM Access Analyzer](https://docs.aws.amazon.com/IAM/latest/UserGuide/what-is-access-analyzer.html)
- [AWS IAM policy evaluation logic](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html)
