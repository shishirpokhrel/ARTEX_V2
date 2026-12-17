---
name: open-redirect
description: Verify open redirects in authorized web and authentication flows by checking the actual final navigation target.
---

# Verify Open Redirect

## When to use

Use when a redirect target can be influenced by a request parameter, form field, header, or stored value. Prioritize login, logout, invitation, and other trust-sensitive flows, but evaluate the redirect behavior separately from any claimed downstream impact.

## Low-impact workflow

1. Record the normal redirect and the documented allowed destinations. Prepare a benign external URL controlled by the assessment team and containing a unique marker.
2. Replace only the destination value. Inspect the server's Location header, each hop in the chain, and the browser's final address. Use a test account when the flow requires authentication.
3. Where an allowlist exists, compare its decision with the browser's parsed final origin using a small set of controlled URL forms. For OAuth-related flows, use an approved test client and avoid real authorization codes or tokens.

## Confirmation and false positives

Confirm when the application automatically sends a user to an unapproved external origin from a trusted entry point. A reflected URL, a warning page that requires informed user action, or a blocked browser navigation is insufficient. Rule out intended external destinations, explicit allowlist entries, harmless relative paths, and a chain that ultimately returns to the allowed origin. Report OAuth or token impact only when separately demonstrated in a safe test flow.

## Report and stop

Report the trusted starting URL, supplied destination, redirect chain, final origin, expected policy, and any proven trust consequence. Stop after one reproducible external redirect; do not build phishing pages or collect credentials.

## References

- [OWASP Unvalidated Redirects and Forwards Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html)
