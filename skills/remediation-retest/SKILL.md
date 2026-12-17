---
name: remediation-retest
description: Verify that a reported weakness is fixed without broadening the original proof.
---

# Remediation Retest

## When to use

Use after the owner reports a fix, mitigation, configuration change, or compensating control. Reconfirm the current authorization and deployment before retesting.

## Low-impact workflow

1. Read the original finding, baseline, exact affected asset, and success criterion. Record the claimed fix, deployed build or configuration, and change time.
2. Repeat only the minimal, previously approved observation on a test-owned resource or through read-only configuration evidence. Keep the same control case and account roles where applicable.
3. Check the actual serving instance and all relevant replicas or nodes; distinguish a patched package from a still-running old process or stale cache.
4. Record fixed, partially fixed, still exposed, or inconclusive. Note any newly discovered regression as a separate scoped finding.

## Confirmation and false positives

Confirm remediation when the previously demonstrated boundary failure no longer occurs and the control behavior remains correct, or when an authoritative fixed build and required configuration are verified. A changed error page, blocked scanner fingerprint, or one patched replica is insufficient.

## Report and stop

Report the original finding ID, exact retest condition, before/after evidence, covered instances, and remaining uncertainty. Stop after the fix criterion is established; do not extend to new exploit paths without scope approval.

## Retest record

Record: original finding ID and acceptance criterion; authorization and test window; deployed build/configuration and rollout time; tested instances; original minimal proof and control result; new observed result; status (**fixed**, **partially fixed**, **still exposed**, or **inconclusive**); residual scope; and evidence references. State explicitly when replicas, clients, or paths were not retested.

## References

- [NIST SP 800-115: Mitigation and follow-up testing](https://csrc.nist.gov/pubs/sp/800/115/final)
- [OWASP WSTG v4.2: Reporting](https://wstg.owasp.org/v4.2/5-Reporting/)
