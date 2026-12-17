---
name: ci-cd-trust-boundaries
description: Inspect CI/CD workflow triggers, token permissions, runners, and artifact trust without triggering jobs.
---

# CI/CD Trust Boundaries

## When to use

Use when source-control and delivery pipelines are in scope, especially where untrusted contributions can influence builds or deployments.

## Low-impact workflow

1. Inventory workflow definitions, trigger events, branch protections, environment approvals, runner types, and deployment credentials using repository and platform read-only access.
2. Trace how untrusted pull-request code, artifacts, caches, and third-party actions reach privileged jobs. Check token permissions, secret availability, and whether actions or reusable workflows are pinned to reviewed revisions.
3. Compare the pipeline's intended trust boundary with actual event contexts and permission inheritance. Inspect existing run logs only after redacting secret-like output.
4. Record the workflow file and revision, trigger, job, principal, permission, and specific crossing path.

## Confirmation and false positives

Confirm a risky path only when untrusted input can influence a privileged job or artifact under current settings. A sensitive trigger name alone is not enough if the workflow never checks out or executes untrusted content. Platform defaults and organization policies may narrow token access.

## Report and stop

Report the exact trust path, affected job, and minimal mitigation such as lower token permissions, approvals, or pinned actions. Do not submit a pull request, dispatch a workflow, execute a runner, or use pipeline secrets as proof.

## Read-only evidence fields

For a GitHub Actions workflow, record the approved file revision and its `on` triggers, top-level and job-level `permissions`, `jobs.*.environment`, `jobs.*.runs-on`, and third-party `uses` revisions. Compare those fields with repository and organization Actions defaults and environment approval rules using read-only settings access. For other CI systems, map equivalent trigger, identity, runner, and artifact fields.

## References

- [OWASP CI/CD Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/CI_CD_Security_Cheat_Sheet.html)
- [GitHub Actions: Secure Use Reference](https://docs.github.com/en/actions/reference/security/secure-use)
