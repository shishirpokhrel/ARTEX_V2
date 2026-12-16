---
name: cicd-pipeline-audit
description: "Audit CI/CD workflows: script injection, runner isolation, OIDC auth, token scope, and provenance."
license: MIT
compatibility: ARTEX agents
---

# CI/CD Pipeline Security Audit

Review build, test, and deployment pipelines (GitHub Actions, GitLab CI, Jenkins, CircleCI) against the OWASP Top 10 CI/CD Security Risks.

## Core Review Areas

- **Workflow & Script Injection**:
  - Flag direct interpolation of untrusted event fields (`github.event.issue.title`, `pull_request.head.ref`, commit messages, branch names) inside `run:` shell commands; pass them safely via environment variables (`env:`).
  - Audit `pull_request_target` / `workflow_run` workflows to ensure untrusted fork code is never checked out and executed with repository write tokens or secrets.
- **Permissions & Credentials**:
  - Enforce minimal `permissions:` (default `contents: read`) on `GITHUB_TOKEN` / CI job tokens.
  - Replace static cloud deploy keys with short-lived OIDC federation scoped strictly to protected branches/environments.
  - Require environment protection rules (manual reviewers, branch restrictions) before production secret access.
- **Action & Runner Integrity**:
  - Pin third-party GitHub Actions / orb / Docker task images by full 40-char commit SHA or digest (not mutable tags like `@v3`).
  - Isolate self-hosted runners: use ephemeral single-use runners, never run untrusted public fork PRs on persistent internal runners with VPC access.
- **Artifact Integrity**:
  - Sign release binaries/containers, publish checksums/SBOMs, and verify branch protection (required reviews, signed commits, no force-push to `main`).

## Deliverable Format

- **Pipeline Risk Table**: `Workflow/Job | Risk Class | Vulnerable Pattern | Severity | Hardened YAML Fix`.
