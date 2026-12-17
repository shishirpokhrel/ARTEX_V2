---
name: host-header-trust
description: "Verify Host-derived links and routing with controlled, low-impact requests."
---

# Verify Host Header Trust

## When to use

Use when an application constructs absolute links, password-reset messages, tenant routing, or redirects from `Host` or forwarded-host headers. Use only an approved test host and test account; avoid shared-cache routes.

## Low-impact workflow

1. Record the expected canonical host and trusted-proxy configuration. Save one ordinary request and its generated link or routing result.
2. In staging or an explicitly approved test path, submit one syntactically valid alternate host controlled by the assessment team. Check `Host` and forwarded-host handling separately only if those headers are in scope.
3. Observe a harmless generated link, redirect, or test-account notification. Compare with the canonical-host control and correlate any proxy normalization in server logs.
4. Inspect whether the application enforces a host allowlist at the edge and at the application before treating a discrepancy as exploitable.

## Confirmation and false positives

Confirm when an untrusted host value determines a security-relevant link or tenant decision that should be pinned to an approved host. A reflected header, generic 400 response, or ordinary virtual-host routing is insufficient. A proxy may rewrite the value before application code sees it; verify the actual trust boundary.

## Report and stop

Report the accepted header, generated test-only artifact, expected canonical value, and proxy context. Stop after one proof. Do not poison public caches, send recovery messages to other users, or point links to an uncontrolled domain.

## References

- [OWASP WSTG: Testing for Host Header Injection](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/07-Input_Validation_Testing/17-Testing_for_Host_Header_Injection/)
