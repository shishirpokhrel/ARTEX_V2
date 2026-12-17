---
name: infrastructure-as-code-review
description: Review IaC security configuration and deployed drift without planning or applying changes.
---

# Infrastructure as Code Review

## When to use

Use when approved infrastructure is managed by Terraform, CloudFormation, Kubernetes manifests, or similar configuration-as-code systems.

## Low-impact workflow

1. Identify the approved repository revision, modules, environment variables, state owner, and target environment. Read the configuration and existing policy-scan results without modifying state.
2. Check for overly broad network access, identity grants, public storage, disabled logging, weak encryption settings, and secret material embedded in configuration. Link each candidate to a specific resource and policy requirement.
3. Compare the reviewed source revision with read-only deployed inventory or drift reports. Treat an existing, unapplied plan as a prospective risk; establish current exposure only from the live deployed state.
4. Capture the file, line or resource address, commit, environment, planned or actual setting, and expected control.

## Confirmation and false positives

Confirm current exposure only when the deployed resource violates the intended control. Report a violating but unapplied plan separately as prospective risk. A static warning may be overridden by a module default, organization policy, or environment-specific variable; a committed template does not prove the live state.

## Report and stop

Report the exact resource, evidence, affected environment, whether the issue is current or prospective, and the minimal code or policy correction. Do not run apply, modify state, create cloud resources, or trigger a deployment to prove the issue.

## References

- [OWASP Infrastructure as Code Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Infrastructure_as_Code_Security_Cheat_Sheet.html)
- [NIST SP 800-218: Secure Software Development Framework](https://csrc.nist.gov/pubs/sp/800/218/final)
