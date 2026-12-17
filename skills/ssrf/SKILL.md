---
name: ssrf
description: Verify server-side request forgery (SSRF) in authorized URL-fetching workflows using controlled callback evidence.
---

# Verify SSRF

## When to use

Use when an application may fetch a user-influenced URL or host, including a webhook, import, preview, image proxy, or background job. Establish which service is expected to fetch which destinations before treating a callback as a vulnerability.

## Low-impact workflow

1. Record a normal fetch and identify the input that controls the destination. Create a unique, harmless URL on a callback service owned or approved by the assessment team.
2. Submit that URL once and correlate the application request with DNS and HTTP logs, timestamps, the unique token, and the tested workflow. Account for asynchronous jobs and redirects.
3. Test only the approved destination variations needed to determine whether a policy boundary is bypassed. If the authorized environment offers a private-network canary, use that canary to test the boundary; do not probe arbitrary internal hosts or cloud metadata.

## Confirmation and false positives

Confirm server-side fetching when the unique HTTP request originates from the target service or its documented worker and matches the submitted token. A DNS lookup alone proves resolution, not necessarily a completed fetch or internal reachability. Rule out browser requests, link scanners, third-party crawlers, cached results, and retries from prior submissions. An expected fetch to an allowed external URL is not by itself a security finding; demonstrate a violated destination policy or unintended capability.

## Report and stop

Report the input point, expected egress rule, callback correlation, redirect behavior if relevant, and the narrowest proven reachability. Stop after a controlled proof. Do not retrieve credentials, scan internal address ranges, or interact with internal services without explicit authorization.

## References

- [OWASP SSRF Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html)
