---
name: evidence-handling
description: Capture minimal reproducible security evidence while protecting credentials and sensitive data.
---

# Evidence Handling

## When to use

Use throughout an assessment when collecting requests, responses, screenshots, logs, configurations, or asset records for a finding.

## Low-impact workflow

1. Give each observation an asset ID, test ID, UTC timestamp, environment, and operator. Preserve the baseline and the single changed condition needed to explain the result.
2. Capture the smallest sufficient excerpt. Mask tokens, passwords, session cookies, personal data, and unrelated tenant information before sharing or attaching evidence.
3. Record provenance: tool and version, request or log correlation ID, source system, and whether the evidence is original, redacted, or derived. Keep original material only in the approved restricted store.
4. Review access, retention, and deletion requirements from the engagement rules before moving evidence to a report or ticket.

## Confirmation and false positives

Evidence is adequate when another authorized reviewer can understand the tested boundary and reproduce the conclusion without needing exposed secrets or bulk data. Screenshots without timestamps or request context, uncorrelated callbacks, and scanner summaries alone do not establish causality.

## Report and stop

Report an evidence reference and a redacted minimal excerpt. Stop collecting once the finding is supported. If unexpected credentials or personal data appear, stop that line of testing and follow the agreed incident and handling path.

## References

- [NIST SP 800-115: Handling test data and reporting](https://csrc.nist.gov/pubs/sp/800/115/final)
- [OWASP WSTG v4.2: Reporting](https://wstg.owasp.org/v4.2/5-Reporting/)
