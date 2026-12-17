---
name: repository-secrets-review
description: Find and triage exposed credentials in authorized repositories without using or revealing them.
---

# Repository Secrets Review

## When to use

Use for approved source repositories, commit history, CI logs, and configuration bundles when checking for leaked credentials or sensitive tokens.

## Low-impact workflow

1. Define the in-scope repositories, branches, history depth, log sources, and retention rules. Run approved read-only secret scanning against that material.
2. Review candidates by type, file path, commit or log reference, and exposure period. Mask the value before displaying or sharing; do not test the secret against any service.
3. Ask the owner to verify whether the credential was real, active, and reachable, using their inventory and rotation records. Distinguish sample strings, revoked keys, and current production credentials.
4. Record the affected service and privilege class, possible access window, rotation status, and repository cleanup need without copying the full secret into a ticket.

## Confirmation and false positives

Confirm a finding through owner-verified credential status and exposure context, not by logging in. A scanner pattern match can be a placeholder or hash; a revoked key can still require review for the period when it was valid.

## Report and stop

Report only a masked fingerprint, location, exposure window, and recommended revoke/rotate action. Stop scanning and follow the incident path if live high-privilege credentials or unexpected personal data are found. Never use or publish a discovered credential.

## References

- [OWASP Secrets Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html)
- [GitHub Secret Scanning Documentation](https://docs.github.com/en/code-security/concepts/secret-security/secret-scanning)
