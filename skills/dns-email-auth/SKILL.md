---
name: dns-email-auth
description: Review SPF, DKIM, and current DMARC policy with public DNS and owned mailboxes.
---

# Review DNS Email Authentication

## When to use

Use for organization-owned sending domains and subdomains. Include every legitimate mail source and any domain that is intentionally not used for email; obtain the mail owner's inventory before judging a missing or monitoring-only policy.

## Low-impact workflow

1. Obtain DKIM selectors and signing domains from the mail owner's inventory. For each active approved mail path, receive a legitimate message in an owned test mailbox; use its DKIM-Signature and Authentication-Results headers to identify any additional selector, signing domain, SPF/DKIM result, and DMARC alignment.
2. Query public DNS for SPF and DMARC records of the approved domains, then query each known selector at selector._domainkey.signing-domain for its DKIM record. Record resolver, time, policy tags, SPF include chain and lookup budget, and organizational-domain relationship.
3. Compare the published policy and, for active mail paths, owned test-message results with the organization's stated rollout stage, forwarding paths, and vendor-specific sending domains.
4. Check whether reporting destinations and failure handling are owned and monitored; do not change DNS records during assessment.

## Confirmation and false positives

Confirm a gap when the published policy or actual owned test message fails the organization's required authentication and alignment control. A DNS record alone does not prove all mail paths work. Monitoring policy may be an intentional rollout phase, and forwarding can change SPF behavior while aligned DKIM still succeeds.

## Report and stop

Report the domain, exact DNS records with nonsecret values, sending path, aligned identifiers, test-message results, and policy owner. Do not send spoofed mail, query unrelated domains at scale, or expose message contents. Stop after representative owner-approved evidence.

## References

- [IETF RFC 9989: DMARC](https://www.rfc-editor.org/rfc/rfc9989.html)
- [IETF RFC 7208: SPF](https://www.rfc-editor.org/rfc/rfc7208.html)
- [IETF RFC 6376: DKIM](https://www.rfc-editor.org/rfc/rfc6376.html)
